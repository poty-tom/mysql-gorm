package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/poty-tom/mysql-gorm/internal/domain"
	repoiface "github.com/poty-tom/mysql-gorm/internal/repository"
)

type postRepository struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) repoiface.PostRepository {
	return &postRepository{db: db}
}

func (r *postRepository) Create(ctx context.Context, post *domain.Post) error {
	if err := dbFromCtx(ctx, r.db).Create(post).Error; err != nil {
		return fmt.Errorf("投稿作成に失敗しました: %w", err)
	}
	return nil
}

func (r *postRepository) FindByID(ctx context.Context, id uint) (*domain.Post, error) {
	var post domain.Post
	if err := dbFromCtx(ctx, r.db).First(&post, id).Error; err != nil {
		return nil, fmt.Errorf("投稿取得に失敗しました (id=%d): %w", id, err)
	}
	return &post, nil
}

func (r *postRepository) FindByUserID(ctx context.Context, userID uint) ([]domain.Post, error) {
	var posts []domain.Post
	if err := dbFromCtx(ctx, r.db).Where("user_id = ?", userID).Find(&posts).Error; err != nil {
		return nil, fmt.Errorf("投稿一覧取得に失敗しました (userID=%d): %w", userID, err)
	}
	return posts, nil
}

func (r *postRepository) FindAllWithComments(ctx context.Context) ([]domain.Post, error) {
	var posts []domain.Post
	if err := dbFromCtx(ctx, r.db).Preload("Comments").Find(&posts).Error; err != nil {
		return nil, fmt.Errorf("投稿(Comments付き)取得に失敗しました: %w", err)
	}
	return posts, nil
}

func (r *postRepository) FindAllWithCommentsAndAuthor(ctx context.Context) ([]domain.Post, error) {
	var posts []domain.Post
	err := dbFromCtx(ctx, r.db).
		Preload("Comments").
		Preload("Comments.Author").
		Find(&posts).Error
	if err != nil {
		return nil, fmt.Errorf("投稿(Comments.Author付き)取得に失敗しました: %w", err)
	}
	return posts, nil
}

func (r *postRepository) Update(ctx context.Context, post *domain.Post) error {
	if err := dbFromCtx(ctx, r.db).Save(post).Error; err != nil {
		return fmt.Errorf("投稿更新に失敗しました: %w", err)
	}
	return nil
}

func (r *postRepository) Delete(ctx context.Context, id uint) error {
	if err := dbFromCtx(ctx, r.db).Delete(&domain.Post{}, id).Error; err != nil {
		return fmt.Errorf("投稿削除に失敗しました (id=%d): %w", id, err)
	}
	return nil
}
