package usecase

import (
	"context"
	"testing"

	"github.com/nsosyal/notification-service/internal/domain"
	"github.com/nsosyal/notification-service/internal/repository"
)

func setup() (domain.NotificationUseCase, *repository.MockRepository) {
	repo := repository.NewMockRepository()
	uc := New(repo)
	return uc, repo
}

func TestSend_Success(t *testing.T) {
	uc, _ := setup()
	n, err := uc.Send(context.Background(), domain.SendInput{
		UserID:   "user-1",
		SenderID: "sender-1",
		Type:     domain.NotificationTypeLike,
		Title:    "New Like",
		Body:     "Someone liked your post",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if n.ID == "" {
		t.Error("expected ID to be set")
	}
	if n.UserID != "user-1" {
		t.Errorf("expected UserID=user-1, got %s", n.UserID)
	}
}

func TestSend_MissingUserID(t *testing.T) {
	uc, _ := setup()
	_, err := uc.Send(context.Background(), domain.SendInput{
		Type:  domain.NotificationTypeLike,
		Title: "Test",
		Body:  "Test",
	})
	if err == nil {
		t.Fatal("expected error for missing user_id")
	}
}

func TestSend_MissingTitle(t *testing.T) {
	uc, _ := setup()
	_, err := uc.Send(context.Background(), domain.SendInput{
		UserID: "user-1",
		Type:   domain.NotificationTypeLike,
		Body:   "Test",
	})
	if err == nil {
		t.Fatal("expected error for missing title")
	}
}

func TestSend_UnspecifiedType(t *testing.T) {
	uc, _ := setup()
	_, err := uc.Send(context.Background(), domain.SendInput{
		UserID: "user-1",
		Title:  "Test",
		Body:   "Test",
	})
	if err == nil {
		t.Fatal("expected error for unspecified type")
	}
}

func TestList_Pagination(t *testing.T) {
	uc, _ := setup()
	ctx := context.Background()

	// Create 5 notifications
	for i := 0; i < 5; i++ {
		_, err := uc.Send(ctx, domain.SendInput{
			UserID: "user-2",
			Type:   domain.NotificationTypeSystem,
			Title:  "Notif",
			Body:   "Body",
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	items, total, err := uc.List(ctx, "user-2", 1, 3)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if total != 5 {
		t.Errorf("expected total=5, got %d", total)
	}
	if len(items) != 3 {
		t.Errorf("expected 3 items on page 1, got %d", len(items))
	}
}

func TestMarkAsRead_Success(t *testing.T) {
	uc, _ := setup()
	ctx := context.Background()

	n, _ := uc.Send(ctx, domain.SendInput{
		UserID: "user-3",
		Type:   domain.NotificationTypeFollow,
		Title:  "Follow",
		Body:   "Someone followed you",
	})

	if err := uc.MarkAsRead(ctx, n.ID, "user-3"); err != nil {
		t.Fatalf("MarkAsRead failed: %v", err)
	}

	count, _ := uc.GetUnreadCount(ctx, "user-3")
	if count != 0 {
		t.Errorf("expected 0 unread, got %d", count)
	}
}

func TestMarkAsRead_WrongUser(t *testing.T) {
	uc, _ := setup()
	ctx := context.Background()

	n, _ := uc.Send(ctx, domain.SendInput{
		UserID: "user-4",
		Type:   domain.NotificationTypeMention,
		Title:  "Mention",
		Body:   "You were mentioned",
	})

	err := uc.MarkAsRead(ctx, n.ID, "wrong-user")
	if err == nil {
		t.Fatal("expected permission denied error")
	}
}

func TestGetUnreadCount(t *testing.T) {
	uc, _ := setup()
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		uc.Send(ctx, domain.SendInput{ //nolint:errcheck
			UserID: "user-5",
			Type:   domain.NotificationTypeComment,
			Title:  "Comment",
			Body:   "New comment",
		})
	}

	count, err := uc.GetUnreadCount(ctx, "user-5")
	if err != nil {
		t.Fatalf("GetUnreadCount failed: %v", err)
	}
	if count != 3 {
		t.Errorf("expected 3 unread, got %d", count)
	}
}

func TestMarkAsRead_NotFound(t *testing.T) {
	uc, _ := setup()
	err := uc.MarkAsRead(context.Background(), "non-existent-id", "user-1")
	if err == nil {
		t.Fatal("expected not found error")
	}
}
