package repository

import (
	"context"

	"github.com/poty-tom/mysql-gorm/internal/domain"
)

type PostRepository interface {
	Create(ctx context.Context, post *domain.Post) error
	FindByID(ctx context.Context, id uint) (*domain.Post, error)
	FindByUserID(ctx context.Context, userID uint) ([]domain.Post, error)
	FindAllWithComments(ctx context.Context) ([]domain.Post, error)
	FindAllWithCommentsAndAuthor(ctx context.Context) ([]domain.Post, error)
	Update(ctx context.Context, post *domain.Post) error
	Delete(ctx context.Context, id uint) error
}
