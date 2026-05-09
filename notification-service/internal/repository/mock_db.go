package repository

import (
	"context"
	"time"
)

// MockDBAdapter implements DBAdapter for testing purposes.
type MockDBAdapter struct {
	UpsertFunc             func(ctx context.Context, id string, doc interface{}, ttl time.Duration) error
	GetFunc                func(ctx context.Context, id string, docOut interface{}) (uint64, error)
	ReplaceFunc            func(ctx context.Context, id string, doc interface{}, cas uint64) error
	QueryNotificationsFunc func(ctx context.Context, statement string, params map[string]interface{}) ([]*couchbaseDoc, error)
	QueryCountFunc         func(ctx context.Context, statement string, params map[string]interface{}) (int64, error)
}

func (m *MockDBAdapter) Upsert(ctx context.Context, id string, doc interface{}, ttl time.Duration) error {
	if m.UpsertFunc != nil {
		return m.UpsertFunc(ctx, id, doc, ttl)
	}
	return nil
}

func (m *MockDBAdapter) Get(ctx context.Context, id string, docOut interface{}) (uint64, error) {
	if m.GetFunc != nil {
		return m.GetFunc(ctx, id, docOut)
	}
	return 0, nil
}

func (m *MockDBAdapter) Replace(ctx context.Context, id string, doc interface{}, cas uint64) error {
	if m.ReplaceFunc != nil {
		return m.ReplaceFunc(ctx, id, doc, cas)
	}
	return nil
}

func (m *MockDBAdapter) QueryNotifications(ctx context.Context, statement string, params map[string]interface{}) ([]*couchbaseDoc, error) {
	if m.QueryNotificationsFunc != nil {
		return m.QueryNotificationsFunc(ctx, statement, params)
	}
	return nil, nil
}

func (m *MockDBAdapter) QueryCount(ctx context.Context, statement string, params map[string]interface{}) (int64, error) {
	if m.QueryCountFunc != nil {
		return m.QueryCountFunc(ctx, statement, params)
	}
	return 0, nil
}
