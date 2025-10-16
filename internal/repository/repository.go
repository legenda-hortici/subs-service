package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/legenda-hortici/subs-service/internal/config"
	"github.com/legenda-hortici/subs-service/internal/models"
	"github.com/legenda-hortici/subs-service/internal/repository/postgres"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

const (
	insertSubscriptionQuery = `INSERT INTO subscriptions (name, amount, user_id, date_start, date_end) VALUES ($1, $2, $3, $4, $5) RETURNING id`
	getSubscriptionsQuery   = `SELECT id, name, amount, user_id, date_start, date_end FROM subscriptions ORDER BY created_at OFFSET $1 LIMIT $2`
	getSubscriptionQuery    = `SELECT id, name, amount, user_id, date_start, date_end FROM subscriptions WHERE id = $1`
	deleteSubscriptionQuery = `DELETE FROM subscriptions WHERE id = $1`
	updateSubscriptionQuery = `UPDATE subscriptions SET name = $1, amount = $2, date_start = $3, date_end = $4 WHERE id = $5`
	getSumOfSubscriptions   = `SELECT COALESCE(SUM(amount), 0) AS total_amount
								FROM subscriptions
								WHERE
									($1::uuid IS NULL OR user_id = $1)
									AND ($2::text IS NULL OR name ILIKE $2)
									AND ($3::date IS NULL OR date_start >= $3)
									AND ($4::date IS NULL OR date_start <= $4);`
)

type Repository interface {
	AddSubscription(ctx context.Context, subscription models.Subscription) (int64, error)
	GetSubscription(ctx context.Context, id int) (models.Subscription, error)
	GetSubscriptions(ctx context.Context, offset, limit int) ([]models.Subscription, error)
	UpdateSubscription(ctx context.Context, subscription models.Subscription, id int) error
	DeleteSubscription(ctx context.Context, id int) error
	GetTotalAmount(ctx context.Context, user_id *uuid.UUID, serviceName *string, dateFrom, dateTo *time.Time) (int, error)
	Close()
}

type repository struct {
	pool *pgxpool.Pool
	log  *zap.SugaredLogger
}

func NewRepository(ctx context.Context, cfg *config.Database, log *zap.SugaredLogger) (Repository, error) {
	pool, err := postgres.InitDatabase(cfg, ctx)
	if err != nil {
		return nil, errors.Wrap(err, "init database connection")
	}
	return &repository{pool: pool, log: log}, nil
}

func (r *repository) AddSubscription(ctx context.Context, subscription models.Subscription) (int64, error) {
	const op = "repository.AddSubscription"

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var id int64
	err := r.pool.QueryRow(ctx, insertSubscriptionQuery,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.DateStart,
		subscription.DateEnd,
	).Scan(&id)
	if err != nil {
		r.log.Errorw(op, "err", err)
		return -1, errors.Wrapf(err, "failed insert subscription: %s", op)
	}
	r.log.Infow(op, "added_id", id)
	return id, nil
}

func (r *repository) GetSubscription(ctx context.Context, id int) (models.Subscription, error) {
	const op = "repository.GetSubscription"

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var subscription models.Subscription
	err := r.pool.QueryRow(ctx, getSubscriptionQuery, id).Scan(
		&subscription.ID,
		&subscription.ServiceName,
		&subscription.Price,
		&subscription.UserID,
		&subscription.DateStart,
		&subscription.DateEnd,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			r.log.Infow(op, "not_found", id)
			return models.Subscription{}, errors.Wrapf(err, "subscription not found: %s", op)
		}
		r.log.Errorw(op, "err", err)
		return models.Subscription{}, errors.Wrapf(err, "failed get subscription: %s", op)
	}

	return subscription, nil
}

func (r *repository) GetSubscriptions(ctx context.Context, offset, limit int) ([]models.Subscription, error) {
	const op = "repository.GetSubscriptions"

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := r.pool.Query(ctx, getSubscriptionsQuery, offset, limit)
	if err != nil {
		r.log.Errorw(op, "err", err)
		return nil, errors.Wrapf(err, "failed get subscriptions: %s", op)
	}
	defer rows.Close()

	subscriptions := make([]models.Subscription, 0)
	for rows.Next() {
		var subscription models.Subscription
		if err = rows.Scan(
			&subscription.ID,
			&subscription.ServiceName,
			&subscription.Price,
			&subscription.UserID,
			&subscription.DateStart,
			&subscription.DateEnd,
		); err != nil {
			r.log.Errorw(op, "scan_err", err)
			return nil, errors.Wrapf(err, "failed scan subscription: %s", op)
		}
		subscriptions = append(subscriptions, subscription)
	}
	if rows.Err() != nil {
		r.log.Errorw(op, "rows_err", rows.Err())
		return nil, errors.Wrapf(rows.Err(), "rows iteration error: %s", op)
	}
	return subscriptions, nil
}

func (r *repository) UpdateSubscription(ctx context.Context, subscription models.Subscription, id int) error {
	const op = "repository.UpdateSubscription"

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmdTag, err := r.pool.Exec(ctx, updateSubscriptionQuery,
		subscription.ServiceName,
		subscription.Price,
		subscription.DateStart,
		subscription.DateEnd,
		id,
	)
	if err != nil {
		r.log.Errorw(op, "err", err, "id", id)
		return errors.Wrapf(err, "failed update subscription: %s", op)
	}
	if cmdTag.RowsAffected() == 0 {
		r.log.Infow(op, "no_rows_affected", "id", id)
		return errors.Errorf("subscription not found: %s", op)
	}
	r.log.Infow(op, "updated_id", id)
	return nil
}

func (r *repository) DeleteSubscription(ctx context.Context, id int) error {
	const op = "repository.DeleteSubscription"

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmdTag, err := r.pool.Exec(ctx, deleteSubscriptionQuery, id)
	if err != nil {
		r.log.Errorw(op, "err", err, "id", id)
		return errors.Wrapf(err, "failed delete subscription: %s", op)
	}
	if cmdTag.RowsAffected() == 0 {
		r.log.Infow(op, "no_rows_affected", "id", id)
		return errors.Errorf("subscription not found: %s", op)
	}
	r.log.Infow(op, "deleted_id", id)
	return nil
}

func (r *repository) GetTotalAmount(ctx context.Context, user_id *uuid.UUID, serviceName *string, dateFrom, dateTo *time.Time) (int, error) {
	const op = "repository.SumSubscription"

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var sum int
	err := r.pool.QueryRow(ctx, getSumOfSubscriptions, user_id, serviceName, dateFrom, dateTo).Scan(&sum)
	if err != nil {
		r.log.Errorw(op, "err", err)
		return 0, errors.Wrapf(err, "failed get sum of subscriptions: %s", op)
	}
	r.log.Infow(op, "sum", sum)
	return sum, nil
}

func (r *repository) Close() {
	r.pool.Close()
}
