package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nsosyal/notification-service/internal/domain"
)

func TestCouchbaseRepository_Create(t *testing.T) {
	mockDB := &MockDBAdapter{
		UpsertFunc: func(ctx context.Context, id string, doc interface{}, ttl time.Duration) error {
			return nil // Simulate successful insert
		},
	}

	repo := NewCouchbaseRepositoryWithAdapter(mockDB, "test_bucket", "test_scope")

	n := &domain.Notification{
		UserID: "user1",
		Title:  "Test",
		Body:   "Hello World",
	}

	err := repo.Create(context.Background(), n)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if n.ID == "" {
		t.Error("expected notification ID to be generated")
	}
}

func TestCouchbaseRepository_GetUnreadCount(t *testing.T) {
	mockDB := &MockDBAdapter{
		QueryCountFunc: func(ctx context.Context, statement string, params map[string]interface{}) (int64, error) {
			if params["uid"] == "user1" {
				return 5, nil
			}
			return 0, errors.New("db error")
		},
	}

	repo := NewCouchbaseRepositoryWithAdapter(mockDB, "test_bucket", "test_scope")

	// Test success
	count, err := repo.GetUnreadCount(context.Background(), "user1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if count != 5 {
		t.Errorf("expected 5 unread notifications, got %d", count)
	}

	// Test DB error
	_, err = repo.GetUnreadCount(context.Background(), "user2")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCouchbaseRepository_MarkAsRead(t *testing.T) {
	mockDB := &MockDBAdapter{
		GetFunc: func(ctx context.Context, id string, docOut interface{}) (uint64, error) {
			doc := docOut.(*couchbaseDoc)
			if id == "notification::notif1" {
				doc.UserID = "user1"
				doc.IsRead = false
				return 12345, nil // cas
			}
			return 0, errors.New("not found")
		},
		ReplaceFunc: func(ctx context.Context, id string, doc interface{}, cas uint64) error {
			if cas != 12345 {
				return errors.New("cas mismatch")
			}
			return nil
		},
	}

	repo := NewCouchbaseRepositoryWithAdapter(mockDB, "test_bucket", "test_scope")

	// Valid user marks as read
	err := repo.MarkAsRead(context.Background(), "notif1", "user1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Wrong user marks as read
	err = repo.MarkAsRead(context.Background(), "notif1", "user2")
	if err == nil {
		t.Fatal("expected permission denied error, got nil")
	}
}
