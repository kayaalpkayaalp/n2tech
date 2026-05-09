package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/couchbase/gocb/v2"
	"github.com/google/uuid"
	"github.com/nsosyal/notification-service/internal/domain"
)

const (
	// Document key pattern: notification::{uuid}
	keyPrefix = "notification::"
	// TTL: 90 days — old notifications are auto-expired by Couchbase.
	defaultTTL = 90 * 24 * time.Hour
)

// couchbaseDoc mirrors the JSON structure stored in Couchbase.
type couchbaseDoc struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	SenderID    string `json:"sender_id"`
	Type        int32  `json:"type"`
	Title       string `json:"title"`
	Body        string `json:"body"`
	ReferenceID string `json:"reference_id"`
	IsRead      bool   `json:"is_read"`
	CreatedAt   int64  `json:"created_at"` // Unix timestamp (seconds)
}

// CouchbaseRepository implements domain.NotificationRepository using Couchbase.
type CouchbaseRepository struct {
	db     DBAdapter
	bucket string
	scope  string
	// in-memory fan-out for streaming (production: replace with Kafka/PubSub)
	subscribers map[string][]chan *domain.Notification
}

// NewCouchbaseRepository constructs a ready-to-use repository.
func NewCouchbaseRepository(cluster *gocb.Cluster, bucket, scope, col string) *CouchbaseRepository {
	return &CouchbaseRepository{
		db:          NewGocbAdapter(cluster, bucket, scope, col),
		bucket:      bucket,
		scope:       scope,
		subscribers: make(map[string][]chan *domain.Notification),
	}
}

// NewCouchbaseRepositoryWithAdapter constructs a repository with a custom DBAdapter (for testing).
func NewCouchbaseRepositoryWithAdapter(db DBAdapter, bucket, scope string) *CouchbaseRepository {
	return &CouchbaseRepository{
		db:          db,
		bucket:      bucket,
		scope:       scope,
		subscribers: make(map[string][]chan *domain.Notification),
	}
}

func docKey(id string) string { return keyPrefix + id }

// Create persists a new Notification and sets its TTL.
func (r *CouchbaseRepository) Create(ctx context.Context, n *domain.Notification) error {
	n.ID = uuid.New().String()
	n.CreatedAt = time.Now().UTC()

	doc := couchbaseDoc{
		ID:          n.ID,
		UserID:      n.UserID,
		SenderID:    n.SenderID,
		Type:        int32(n.Type),
		Title:       n.Title,
		Body:        n.Body,
		ReferenceID: n.ReferenceID,
		IsRead:      false,
		CreatedAt:   n.CreatedAt.Unix(),
	}

	err := r.db.Upsert(ctx, docKey(n.ID), doc, defaultTTL)
	if err != nil {
		return fmt.Errorf("%w: create notification: %v", domain.ErrInternal, err)
	}

	// Fan-out to live subscribers
	r.fanOut(n)
	return nil
}

// GetByUserID returns paginated notifications for a user, newest first.
func (r *CouchbaseRepository) GetByUserID(ctx context.Context, userID string, page, perPage int) ([]*domain.Notification, int64, error) {
	offset := (page - 1) * perPage

	// --- count ---
	cq := fmt.Sprintf(
		"SELECT COUNT(*) AS cnt FROM `%s`.`%s`.notifications WHERE user_id = $uid",
		r.bucket, r.scope,
	)
	cnt, err := r.db.QueryCount(ctx, cq, map[string]interface{}{"uid": userID})
	if err != nil {
		return nil, 0, fmt.Errorf("%w: count query: %v", domain.ErrInternal, err)
	}

	// --- list ---
	lq := fmt.Sprintf(
		`SELECT id, user_id, sender_id, type, title, body, reference_id, is_read, created_at
		 FROM `+"`%s`.`%s`.notifications`"+`
		 WHERE user_id = $uid
		 ORDER BY created_at DESC
		 LIMIT $lim OFFSET $off`,
		r.bucket, r.scope,
	)
	docs, err := r.db.QueryNotifications(ctx, lq, map[string]interface{}{
		"uid": userID,
		"lim": perPage,
		"off": offset,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("%w: list query: %v", domain.ErrInternal, err)
	}

	var result []*domain.Notification
	for _, doc := range docs {
		result = append(result, toDomain(doc))
	}
	return result, cnt, nil
}

// MarkAsRead sets is_read=true on a single notification, validating ownership.
func (r *CouchbaseRepository) MarkAsRead(ctx context.Context, notificationID, userID string) error {
	var doc couchbaseDoc
	cas, err := r.db.Get(ctx, docKey(notificationID), &doc)
	if err != nil {
		return fmt.Errorf("%w: get notification: %v", domain.ErrInternal, err)
	}
	if doc.UserID != userID {
		return fmt.Errorf("%w: notification does not belong to user", domain.ErrPermissionDenied)
	}

	doc.IsRead = true
	err = r.db.Replace(ctx, docKey(notificationID), doc, cas)
	if err != nil {
		return fmt.Errorf("%w: update notification: %v", domain.ErrInternal, err)
	}
	return nil
}

// GetUnreadCount returns the number of unread notifications for a user.
func (r *CouchbaseRepository) GetUnreadCount(ctx context.Context, userID string) (int64, error) {
	q := fmt.Sprintf(
		"SELECT COUNT(*) AS cnt FROM `%s`.`%s`.notifications WHERE user_id = $uid AND is_read = false",
		r.bucket, r.scope,
	)
	cnt, err := r.db.QueryCount(ctx, q, map[string]interface{}{"uid": userID})
	if err != nil {
		return 0, fmt.Errorf("%w: unread count: %v", domain.ErrInternal, err)
	}
	return cnt, nil
}

// StreamChan returns a channel that receives newly created notifications for a user.
// The channel is closed when ctx is cancelled.
func (r *CouchbaseRepository) StreamChan(ctx context.Context, userID string) (<-chan *domain.Notification, error) {
	ch := make(chan *domain.Notification, 16)
	r.subscribers[userID] = append(r.subscribers[userID], ch)

	go func() {
		<-ctx.Done()
		// Remove subscriber
		subs := r.subscribers[userID]
		for i, s := range subs {
			if s == ch {
				r.subscribers[userID] = append(subs[:i], subs[i+1:]...)
				break
			}
		}
		close(ch)
	}()
	return ch, nil
}

// fanOut broadcasts a notification to all live subscribers for that user.
func (r *CouchbaseRepository) fanOut(n *domain.Notification) {
	for _, ch := range r.subscribers[n.UserID] {
		select {
		case ch <- n:
		default: // drop if subscriber is slow
		}
	}
}

// toDomain converts a Couchbase document to a domain entity.
func toDomain(doc *couchbaseDoc) *domain.Notification {
	return &domain.Notification{
		ID:          doc.ID,
		UserID:      doc.UserID,
		SenderID:    doc.SenderID,
		Type:        domain.NotificationType(doc.Type),
		Title:       doc.Title,
		Body:        doc.Body,
		ReferenceID: doc.ReferenceID,
		IsRead:      doc.IsRead,
		CreatedAt:   time.Unix(doc.CreatedAt, 0).UTC(),
	}
}
