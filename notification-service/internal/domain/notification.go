package domain

import (
	"context"
	"time"
)

// NotificationType represents the type of notification event.
type NotificationType int32

const (
	NotificationTypeUnspecified NotificationType = 0
	NotificationTypeLike        NotificationType = 1
	NotificationTypeComment     NotificationType = 2
	NotificationTypeFollow      NotificationType = 3
	NotificationTypeMention     NotificationType = 4
	NotificationTypeSystem      NotificationType = 5
)

func (t NotificationType) String() string {
	switch t {
	case NotificationTypeLike:
		return "LIKE"
	case NotificationTypeComment:
		return "COMMENT"
	case NotificationTypeFollow:
		return "FOLLOW"
	case NotificationTypeMention:
		return "MENTION"
	case NotificationTypeSystem:
		return "SYSTEM"
	default:
		return "UNSPECIFIED"
	}
}

// Notification is the core domain entity.
type Notification struct {
	ID          string
	UserID      string
	SenderID    string
	Type        NotificationType
	Title       string
	Body        string
	ReferenceID string
	IsRead      bool
	CreatedAt   time.Time
}

// SendInput holds parameters for creating a new notification.
type SendInput struct {
	UserID      string
	SenderID    string
	Type        NotificationType
	Title       string
	Body        string
	ReferenceID string
}

// NotificationRepository defines the persistence interface.
type NotificationRepository interface {
	Create(ctx context.Context, n *Notification) error
	GetByUserID(ctx context.Context, userID string, page, perPage int) ([]*Notification, int64, error)
	MarkAsRead(ctx context.Context, notificationID, userID string) error
	GetUnreadCount(ctx context.Context, userID string) (int64, error)
	// StreamChan returns a channel that emits new notifications for a given userID.
	// Close the context to stop streaming.
	StreamChan(ctx context.Context, userID string) (<-chan *Notification, error)
}

// NotificationUseCase defines the business-logic interface.
type NotificationUseCase interface {
	Send(ctx context.Context, input SendInput) (*Notification, error)
	List(ctx context.Context, userID string, page, perPage int) ([]*Notification, int64, error)
	MarkAsRead(ctx context.Context, notificationID, userID string) error
	GetUnreadCount(ctx context.Context, userID string) (int64, error)
	Stream(ctx context.Context, userID string) (<-chan *Notification, error)
}
