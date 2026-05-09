package repository

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/nsosyal/notification-service/internal/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// MockRepository is an in-memory implementation used in unit tests.
type MockRepository struct {
	mu          sync.RWMutex
	store       map[string]*domain.Notification
	subscribers map[string][]chan *domain.Notification
}

func NewMockRepository() *MockRepository {
	return &MockRepository{
		store:       make(map[string]*domain.Notification),
		subscribers: make(map[string][]chan *domain.Notification),
	}
}

func (m *MockRepository) Create(ctx context.Context, n *domain.Notification) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	n.ID = uuid.New().String()
	n.CreatedAt = time.Now().UTC()
	n.IsRead = false
	cp := *n
	m.store[n.ID] = &cp
	return nil
}

func (m *MockRepository) GetByUserID(_ context.Context, userID string, page, perPage int) ([]*domain.Notification, int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var all []*domain.Notification
	for _, n := range m.store {
		if n.UserID == userID {
			cp := *n
			all = append(all, &cp)
		}
	}
	total := int64(len(all))
	start := (page - 1) * perPage
	if start >= len(all) {
		return nil, total, nil
	}
	end := start + perPage
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], total, nil
}

func (m *MockRepository) MarkAsRead(_ context.Context, notificationID, userID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	n, ok := m.store[notificationID]
	if !ok {
		return status.Errorf(codes.NotFound, "notification %s not found", notificationID)
	}
	if n.UserID != userID {
		return status.Errorf(codes.PermissionDenied, "notification does not belong to user")
	}
	n.IsRead = true
	return nil
}

func (m *MockRepository) GetUnreadCount(_ context.Context, userID string) (int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var count int64
	for _, n := range m.store {
		if n.UserID == userID && !n.IsRead {
			count++
		}
	}
	return count, nil
}

func (m *MockRepository) StreamChan(ctx context.Context, userID string) (<-chan *domain.Notification, error) {
	ch := make(chan *domain.Notification, 16)
	m.mu.Lock()
	m.subscribers[userID] = append(m.subscribers[userID], ch)
	m.mu.Unlock()

	go func() {
		<-ctx.Done()
		m.mu.Lock()
		subs := m.subscribers[userID]
		for i, s := range subs {
			if s == ch {
				m.subscribers[userID] = append(subs[:i], subs[i+1:]...)
				break
			}
		}
		m.mu.Unlock()
		close(ch)
	}()
	return ch, nil
}
