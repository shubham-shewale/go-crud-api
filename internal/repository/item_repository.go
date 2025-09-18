package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/google/uuid"

	"go-crud-api/internal/domain"
)

type ItemRepository interface {
	Create(ctx context.Context, item *domain.Item) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Item, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Item, int, error)
	Update(ctx context.Context, item *domain.Item) error
	Delete(ctx context.Context, id uuid.UUID) error
	Ping(ctx context.Context) error
}

type itemRepository struct {
	filePath string
	mutex    sync.RWMutex
}

func NewItemRepository(filePath string) ItemRepository {
	// Ensure directory exists
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		panic(fmt.Sprintf("Failed to create data directory: %v", err))
	}
	return &itemRepository{
		filePath: filePath,
	}
}

func (r *itemRepository) Create(ctx context.Context, item *domain.Item) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	items, err := r.loadItems()
	if err != nil {
		return err
	}

	// Check if item already exists
	for _, existing := range items {
		if existing.ID == item.ID {
			return domain.ErrConflict
		}
	}

	items = append(items, item)
	return r.saveItems(items)
}

func (r *itemRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Item, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	items, err := r.loadItems()
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		if item.ID == id {
			return item, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *itemRepository) List(ctx context.Context, limit, offset int) ([]*domain.Item, int, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	items, err := r.loadItems()
	if err != nil {
		return nil, 0, err
	}

	total := len(items)

	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	// Sort by created_at desc (assuming items are already in order)
	start := offset
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}

	result := make([]*domain.Item, 0, end-start)
	for i := start; i < end; i++ {
		result = append(result, items[i])
	}

	return result, total, nil
}

func (r *itemRepository) Update(ctx context.Context, item *domain.Item) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	items, err := r.loadItems()
	if err != nil {
		return err
	}

	for i, existing := range items {
		if existing.ID == item.ID {
			items[i] = item
			return r.saveItems(items)
		}
	}
	return domain.ErrNotFound
}

func (r *itemRepository) Delete(ctx context.Context, id uuid.UUID) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	items, err := r.loadItems()
	if err != nil {
		return err
	}

	for i, item := range items {
		if item.ID == id {
			// Remove item from slice
			items = append(items[:i], items[i+1:]...)
			return r.saveItems(items)
		}
	}
	return domain.ErrNotFound
}

func (r *itemRepository) Ping(ctx context.Context) error {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	_, err := r.loadItems()
	return err
}

func (r *itemRepository) loadItems() ([]*domain.Item, error) {
	if _, err := os.Stat(r.filePath); os.IsNotExist(err) {
		return []*domain.Item{}, nil
	}

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read data file: %w", err)
	}

	if len(data) == 0 {
		return []*domain.Item{}, nil
	}

	var items []*domain.Item
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}

	return items, nil
}

func (r *itemRepository) saveItems(items []*domain.Item) error {
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	// Write to temporary file first, then rename for atomicity
	tempFile := r.filePath + ".tmp"
	if err := os.WriteFile(tempFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	if err := os.Rename(tempFile, r.filePath); err != nil {
		os.Remove(tempFile) // cleanup on failure
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	return nil
}
