package service

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"go-crud-api/internal/domain"
	"go-crud-api/internal/repository"
)

type ItemService interface {
	Create(ctx context.Context, name, description, priceStr string) (*domain.Item, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Item, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Item, int, error)
	Update(ctx context.Context, id uuid.UUID, name, description, priceStr string) (*domain.Item, error)
	Delete(ctx context.Context, id uuid.UUID) error
	CheckDB(ctx context.Context) error
}

type itemService struct {
	repo repository.ItemRepository
}

func NewItemService(repo repository.ItemRepository) ItemService {
	return &itemService{repo: repo}
}

func (s *itemService) Create(ctx context.Context, name, description, priceStr string) (*domain.Item, error) {
	if err := s.validateItem(name, description, priceStr); err != nil {
		return nil, err
	}

	item := &domain.Item{
		ID:          uuid.New(),
		Name:        strings.TrimSpace(name),
		Description: strings.TrimSpace(description),
		Price:       priceStr,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := s.repo.Create(ctx, item)
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (s *itemService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Item, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *itemService) List(ctx context.Context, limit, offset int) ([]*domain.Item, int, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *itemService) Update(ctx context.Context, id uuid.UUID, name, description, priceStr string) (*domain.Item, error) {
	if err := s.validateItem(name, description, priceStr); err != nil {
		return nil, err
	}

	item := &domain.Item{
		ID:          id,
		Name:        strings.TrimSpace(name),
		Description: strings.TrimSpace(description),
		Price:       priceStr,
		UpdatedAt:   time.Now(),
	}

	err := s.repo.Update(ctx, item)
	if err != nil {
		return nil, err
	}

	// Return updated item
	return s.repo.GetByID(ctx, id)
}

func (s *itemService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *itemService) CheckDB(ctx context.Context) error {
	return s.repo.Ping(ctx)
}

func (s *itemService) validateItem(name, description, priceStr string) error {
	name = strings.TrimSpace(name)
	if len(name) < 3 || len(name) > 80 {
		return domain.ErrValidation
	}

	description = strings.TrimSpace(description)
	if len(description) > 512 {
		return domain.ErrValidation
	}

	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil || price <= 0 {
		return domain.ErrValidation
	}

	return nil
}
