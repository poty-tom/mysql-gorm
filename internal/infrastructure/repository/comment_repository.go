package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/poty-tom/mysql-gorm/internal/domain"
	repoiface "github.com/poty-tom/mysql-gorm/internal/repository"
)

type commentRepository struct {
	db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) repoiface.CommentRepository {
	return &commentRepository{db: db}
}

func (r *commentRepository) Create(ctx context.Context, comment *domain.Comment) error {
	if err := dbFromCtx(ctx, r.db).Create(comment).Error; err != nil {
		return fmt.Errorf("コメント作成に失敗しました: %w", err)
	}
	return nil
}

func (r *commentRepository) FindByPostID(ctx context.Context, postID uint) ([]domain.Comment, error) {
	var comments []domain.Comment
	if err := dbFromCtx(ctx, r.db).Where("post_id = ?", postID).Find(&comments).Error; err != nil {
		return nil, fmt.Errorf("コメント一覧取得に失敗しました (postID=%d): %w", postID, err)
	}
	return comments, nil
}

func (r *commentRepository) FindAllWithAuthor(ctx context.Context) ([]domain.Comment, error) {
	var comments []domain.Comment
	if err := dbFromCtx(ctx, r.db).Preload("Author").Find(&comments).Error; err != nil {
		return nil, fmt.Errorf("コメント(Author付き)取得に失敗しました: %w", err)
	}
	return comments, nil
}

func (r *commentRepository) Update(ctx context.Context, comment *domain.Comment) error {
	if err := dbFromCtx(ctx, r.db).Save(comment).Error; err != nil {
		return fmt.Errorf("コメント更新に失敗しました: %w", err)
	}
	return nil
}

func (r *commentRepository) Delete(ctx context.Context, id uint) error {
	if err := dbFromCtx(ctx, r.db).Delete(&domain.Comment{}, id).Error; err != nil {
		return fmt.Errorf("コメント削除に失敗しました (id=%d): %w", id, err)
	}
	return nil
}
