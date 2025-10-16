package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/legenda-hortici/subs-service/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/zap"
)

func setupTestDB(t *testing.T) (*pgxpool.Pool, func()) {
	ctx := context.Background()

	req := tc.ContainerRequest{
		Image:        "postgres:15-alpine",
		Env:          map[string]string{"POSTGRES_PASSWORD": "test", "POSTGRES_DB": "subs_db"},
		ExposedPorts: []string{"5432/tcp"},
		WaitingFor:   wait.ForListeningPort("5432/tcp"),
	}
	container, err := tc.GenericContainer(ctx, tc.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	require.NoError(t, err)

	host, err := container.Host(ctx)
	require.NoError(t, err)
	port, err := container.MappedPort(ctx, "5432")
	require.NoError(t, err)

	dsn := "postgres://postgres:test@" + host + ":" + port.Port() + "/subs_db?sslmode=disable"
	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)

	schema := `
	CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
	CREATE TABLE IF NOT EXISTS subscriptions (
		 id SERIAL PRIMARY KEY NOT NULL,
		 user_id UUID NOT NULL,
		 name TEXT NOT NULL,
		 amount NUMERIC(10,2) NOT NULL,
		 date_start DATE NOT NULL,
		 date_end DATE,
		 created_at TIMESTAMP DEFAULT now(),
		 updated_at TIMESTAMP DEFAULT now()
	);
	`
	_, err = pool.Exec(ctx, schema)
	require.NoError(t, err)

	cleanup := func() {
		pool.Close()
		container.Terminate(ctx)
	}
	return pool, cleanup
}

func TestRepository_CRUD(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	log := zap.NewExample().Sugar()

	repo := &repository{
		pool: pool,
		log:  log,
	}

	ctx := context.Background()
	userID := uuid.New()

	sub := models.Subscription{
		ServiceName: "Netflix",
		Price:       100,
		UserID:      userID,
		DateStart:   time.Now().AddDate(0, -1, 0),
		DateEnd:     nil,
	}

	id, err := repo.AddSubscription(ctx, sub)
	require.NoError(t, err)
	assert.NotZero(t, id)

	got, err := repo.GetSubscription(ctx, int(id))
	require.NoError(t, err)
	assert.Equal(t, sub.ServiceName, got.ServiceName)
	assert.Equal(t, sub.Price, got.Price)

	sub.Price = 200
	err = repo.UpdateSubscription(ctx, sub, int(id))
	require.NoError(t, err)

	updated, err := repo.GetSubscription(ctx, int(id))
	require.NoError(t, err)
	assert.Equal(t, 200, updated.Price)

	list, err := repo.GetSubscriptions(ctx, 0, 10)
	require.NoError(t, err)
	assert.Len(t, list, 1)

	total, err := repo.GetTotalAmount(ctx, &userID, nil, nil, nil)
	require.NoError(t, err)
	assert.True(t, total > 0)

	err = repo.DeleteSubscription(ctx, int(id))
	require.NoError(t, err)

	_, err = repo.GetSubscription(ctx, int(id))
	assert.Error(t, err)
}
