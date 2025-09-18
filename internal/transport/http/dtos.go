package http

import (
	"time"

	"github.com/google/uuid"
)

type CreateItemRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=80"`
	Description string `json:"description" binding:"max=512"`
	Price       string `json:"price" binding:"required"`
}

type UpdateItemRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=80"`
	Description string `json:"description" binding:"max=512"`
	Price       string `json:"price" binding:"required"`
}

type ItemResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       string    `json:"price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ListItemsResponse struct {
	Items  []ItemResponse `json:"items"`
	Total  int            `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}
