package repository

import (
	"context"
	"errors"
	"time"

	"github.com/couchbase/gocb/v2"
	"github.com/nsosyal/notification-service/internal/domain"
)

// DBAdapter provides an abstraction over Couchbase to allow mocking in repository unit tests.
type DBAdapter interface {
	Upsert(ctx context.Context, id string, doc interface{}, ttl time.Duration) error
	Get(ctx context.Context, id string, docOut interface{}) (cas uint64, err error)
	Replace(ctx context.Context, id string, doc interface{}, cas uint64) error
	QueryNotifications(ctx context.Context, statement string, params map[string]interface{}) ([]*couchbaseDoc, error)
	QueryCount(ctx context.Context, statement string, params map[string]interface{}) (int64, error)
}

type gocbAdapter struct {
	cluster    *gocb.Cluster
	collection *gocb.Collection
}

func NewGocbAdapter(cluster *gocb.Cluster, bucket, scope, col string) DBAdapter {
	return &gocbAdapter{
		cluster:    cluster,
		collection: cluster.Bucket(bucket).Scope(scope).Collection(col),
	}
}

func (a *gocbAdapter) Upsert(ctx context.Context, id string, doc interface{}, ttl time.Duration) error {
	_, err := a.collection.Upsert(id, doc, &gocb.UpsertOptions{
		Expiry:  ttl,
		Context: ctx,
	})
	return err
}

func (a *gocbAdapter) Get(ctx context.Context, id string, docOut interface{}) (uint64, error) {
	res, err := a.collection.Get(id, &gocb.GetOptions{Context: ctx})
	if err != nil {
		if errors.Is(err, gocb.ErrDocumentNotFound) {
			return 0, domain.ErrNotFound
		}
		return 0, err
	}
	err = res.Content(docOut)
	return uint64(res.Cas()), err
}

func (a *gocbAdapter) Replace(ctx context.Context, id string, doc interface{}, cas uint64) error {
	_, err := a.collection.Replace(id, doc, &gocb.ReplaceOptions{
		Cas:     gocb.Cas(cas),
		Context: ctx,
	})
	return err
}

func (a *gocbAdapter) QueryNotifications(ctx context.Context, statement string, params map[string]interface{}) ([]*couchbaseDoc, error) {
	rows, err := a.cluster.Query(statement, &gocb.QueryOptions{
		NamedParameters: params,
		Context:         ctx,
	})
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*couchbaseDoc
	for rows.Next() {
		var doc couchbaseDoc
		if err := rows.Row(&doc); err != nil {
			return nil, err
		}
		result = append(result, &doc)
	}
	return result, nil
}

func (a *gocbAdapter) QueryCount(ctx context.Context, statement string, params map[string]interface{}) (int64, error) {
	rows, err := a.cluster.Query(statement, &gocb.QueryOptions{
		NamedParameters: params,
		Context:         ctx,
	})
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	var row struct {
		Cnt int64 `json:"cnt"`
	}
	if rows.Next() {
		_ = rows.Row(&row)
	}
	return row.Cnt, nil
}
