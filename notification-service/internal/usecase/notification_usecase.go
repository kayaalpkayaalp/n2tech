package usecase

import (
	"context"
	"fmt"

	"github.com/nsosyal/notification-service/internal/domain"
)

// notificationUseCase implements domain.NotificationUseCase.
type notificationUseCase struct {
	repo domain.NotificationRepository
}

// New creates a new NotificationUseCase.
func New(repo domain.NotificationRepository) domain.NotificationUseCase {
	return &notificationUseCase{repo: repo}
}

// Send validates input and creates a new notification.
func (uc *notificationUseCase) Send(ctx context.Context, input domain.SendInput) (*domain.Notification, error) {
	if input.UserID == "" {
		return nil, fmt.Errorf("%w: user_id is required", domain.ErrInvalidArgument)
	}
	if input.Title == "" {
		return nil, fmt.Errorf("%w: title is required", domain.ErrInvalidArgument)
	}
	if input.Body == "" {
		return nil, fmt.Errorf("%w: body is required", domain.ErrInvalidArgument)
	}
	if input.Type == domain.NotificationTypeUnspecified {
		return nil, fmt.Errorf("%w: notification type must be specified", domain.ErrInvalidArgument)
	}

	n := &domain.Notification{
		UserID:      input.UserID,
		SenderID:    input.SenderID,
		Type:        input.Type,
		Title:       input.Title,
		Body:        input.Body,
		ReferenceID: input.ReferenceID,
	}

	if err := uc.repo.Create(ctx, n); err != nil {
		return nil, fmt.Errorf("send notification: %w", err)
	}
	return n, nil
}

// List returns paginated notifications for a user.
func (uc *notificationUseCase) List(ctx context.Context, userID string, page, perPage int) ([]*domain.Notification, int64, error) {
	if userID == "" {
		return nil, 0, fmt.Errorf("%w: user_id is required", domain.ErrInvalidArgument)
	}
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	return uc.repo.GetByUserID(ctx, userID, page, perPage)
}

// MarkAsRead marks a notification as read after validating ownership.
func (uc *notificationUseCase) MarkAsRead(ctx context.Context, notificationID, userID string) error {
	if notificationID == "" {
		return fmt.Errorf("%w: notification_id is required", domain.ErrInvalidArgument)
	}
	if userID == "" {
		return fmt.Errorf("%w: user_id is required", domain.ErrInvalidArgument)
	}
	return uc.repo.MarkAsRead(ctx, notificationID, userID)
}

// GetUnreadCount returns the number of unread notifications for a user.
func (uc *notificationUseCase) GetUnreadCount(ctx context.Context, userID string) (int64, error) {
	if userID == "" {
		return 0, fmt.Errorf("%w: user_id is required", domain.ErrInvalidArgument)
	}
	return uc.repo.GetUnreadCount(ctx, userID)
}

// Stream subscribes to live notifications for a user.
func (uc *notificationUseCase) Stream(ctx context.Context, userID string) (<-chan *domain.Notification, error) {
	if userID == "" {
		return nil, fmt.Errorf("%w: user_id is required", domain.ErrInvalidArgument)
	}
	return uc.repo.StreamChan(ctx, userID)
}
