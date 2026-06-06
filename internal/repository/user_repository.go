package repository

import (
	"context"

	"github.com/poty-tom/mysql-gorm/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id uint) (*domain.User, error)
	FindAll(ctx context.Context) ([]domain.User, error)
	FindAllWithPosts(ctx context.Context) ([]domain.User, error)
	FindAllWithPostsAndComments(ctx context.Context) ([]domain.User, error)
	FindAllWithFull(ctx context.Context) ([]domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id uint) error
}
