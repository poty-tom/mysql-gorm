package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/poty-tom/mysql-gorm/internal/domain"
	repoiface "github.com/poty-tom/mysql-gorm/internal/repository"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repoiface.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	if err := dbFromCtx(ctx, r.db).Create(user).Error; err != nil {
		return fmt.Errorf("ユーザー作成に失敗しました: %w", err)
	}
	return nil
}

func (r *userRepository) FindByID(ctx context.Context, id uint) (*domain.User, error) {
	var user domain.User
	if err := dbFromCtx(ctx, r.db).First(&user, id).Error; err != nil {
		return nil, fmt.Errorf("ユーザー取得に失敗しました (id=%d): %w", id, err)
	}
	return &user, nil
}

func (r *userRepository) FindAll(ctx context.Context) ([]domain.User, error) {
	var users []domain.User
	if err := dbFromCtx(ctx, r.db).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("ユーザー一覧取得に失敗しました: %w", err)
	}
	return users, nil
}

func (r *userRepository) FindAllWithPosts(ctx context.Context) ([]domain.User, error) {
	var users []domain.User
	if err := dbFromCtx(ctx, r.db).Preload("Posts").Find(&users).Error; err != nil {
		return nil, fmt.Errorf("ユーザー(Posts付き)取得に失敗しました: %w", err)
	}
	return users, nil
}

func (r *userRepository) FindAllWithPostsAndComments(ctx context.Context) ([]domain.User, error) {
	var users []domain.User
	err := dbFromCtx(ctx, r.db).
		Preload("Posts").
		Preload("Posts.Comments").
		Find(&users).Error
	if err != nil {
		return nil, fmt.Errorf("ユーザー(Posts.Comments付き)取得に失敗しました: %w", err)
	}
	return users, nil
}

// FindAllWithFull は Posts → Posts.Comments → Posts.Comments.Author の3段階 Preload を行う。
func (r *userRepository) FindAllWithFull(ctx context.Context) ([]domain.User, error) {
	var users []domain.User
	err := dbFromCtx(ctx, r.db).
		Preload("Posts").
		Preload("Posts.Comments").
		Preload("Posts.Comments.Author").
		Find(&users).Error
	if err != nil {
		return nil, fmt.Errorf("ユーザー(フルPreload)取得に失敗しました: %w", err)
	}
	return users, nil
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
	if err := dbFromCtx(ctx, r.db).Save(user).Error; err != nil {
		return fmt.Errorf("ユーザー更新に失敗しました: %w", err)
	}
	return nil
}

func (r *userRepository) Delete(ctx context.Context, id uint) error {
	if err := dbFromCtx(ctx, r.db).Delete(&domain.User{}, id).Error; err != nil {
		return fmt.Errorf("ユーザー削除に失敗しました (id=%d): %w", id, err)
	}
	return nil
}
