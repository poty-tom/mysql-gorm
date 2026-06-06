package repository

import (
	"context"

	"github.com/poty-tom/mysql-gorm/internal/domain"
)

type CommentRepository interface {
	Create(ctx context.Context, comment *domain.Comment) error
	FindByPostID(ctx context.Context, postID uint) ([]domain.Comment, error)
	FindAllWithAuthor(ctx context.Context) ([]domain.Comment, error)
	Update(ctx context.Context, comment *domain.Comment) error
	Delete(ctx context.Context, id uint) error
}
