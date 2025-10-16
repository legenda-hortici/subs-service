package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/legenda-hortici/subs-service/internal/models"
	"github.com/legenda-hortici/subs-service/internal/repository"
)

type Service interface {
	Subscription(context.Context, models.Subscription) (int64, error)
	GetSubscription(context.Context, int) (models.Subscription, error)
	GetSubscriptions(context.Context, int, int) ([]models.Subscription, error)
	UpdateSubscription(context.Context, models.Subscription, int) error
	DeleteSubscription(context.Context, int) error
	GetTotalAmount(context.Context, *uuid.UUID, *string, *time.Time, *time.Time) (int, error)
}

type service struct {
	repo repository.Repository
}

func NewService(repo repository.Repository) Service {
	return &service{
		repo: repo,
	}
}

func (s *service) Subscription(ctx context.Context, subscription models.Subscription) (int64, error) {
	if subscription.DateEnd != nil {
		if !subscription.DateStart.Before(*subscription.DateEnd) {
			return -1, fmt.Errorf("subscription start date must be before end date")
		}
	}

	if subscription.Price < 0 {
		return -1, fmt.Errorf("subscription price must be non-negative")
	}

	id, err := s.repo.AddSubscription(ctx, subscription)
	if err != nil {
		return -1, err
	}
	return id, nil
}

func (s *service) GetSubscription(ctx context.Context, subscriptionID int) (models.Subscription, error) {
	if subscriptionID <= 0 {
		return models.Subscription{}, fmt.Errorf("invalid id")
	}
	return s.repo.GetSubscription(ctx, subscriptionID)
}

func (s *service) GetSubscriptions(ctx context.Context, offset, limit int) ([]models.Subscription, error) {
	if offset < 0 || limit < 0 {
		return nil, fmt.Errorf("offset and limit must be non-negative integers")
	}
	return s.repo.GetSubscriptions(ctx, offset, limit)
}

func (s *service) UpdateSubscription(ctx context.Context, subscription models.Subscription, subscriptionID int) error {
	if subscription.DateEnd != nil {
		if !subscription.DateStart.Before(*subscription.DateEnd) {
			return fmt.Errorf("subscription start date must be before end date")
		}
	}
	if subscriptionID <= 0 {
		return fmt.Errorf("invalid id")
	}

	if subscription.Price < 0 {
		return fmt.Errorf("subscription price must be non-negative")
	}

	err := s.repo.UpdateSubscription(ctx, subscription, subscriptionID)
	if err != nil {
		return err
	}
	return nil
}

func (s *service) DeleteSubscription(ctx context.Context, subscriptionID int) error {
	if subscriptionID <= 0 {
		return fmt.Errorf("invalid id")
	}

	err := s.repo.DeleteSubscription(ctx, subscriptionID)
	if err != nil {
		return err
	}
	return nil
}

func (s *service) GetTotalAmount(ctx context.Context, userID *uuid.UUID, serviceName *string, dateFrom, dateTo *time.Time) (int, error) {
	if dateFrom != nil && dateTo != nil && dateFrom.After(*dateTo) {
		return 0, fmt.Errorf("invalid period: date_from is after date_to")
	}

	return s.repo.GetTotalAmount(ctx, userID, serviceName, dateFrom, dateTo)
}
