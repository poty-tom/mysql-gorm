package usecase

import (
	"context"
	"fmt"

	"github.com/poty-tom/mysql-gorm/internal/domain"
	"github.com/poty-tom/mysql-gorm/internal/repository"
)

type CommentUsecase interface {
	CreateComment(ctx context.Context, postID, authorID uint, body string) (*domain.Comment, error)
	ListCommentsByPost(ctx context.Context, postID uint) ([]domain.Comment, error)
	DeleteComment(ctx context.Context, id uint) error
}

type commentUsecase struct {
	commentRepo repository.CommentRepository
}

func NewCommentUsecase(commentRepo repository.CommentRepository) CommentUsecase {
	return &commentUsecase{commentRepo: commentRepo}
}

func (u *commentUsecase) CreateComment(ctx context.Context, postID, authorID uint, body string) (*domain.Comment, error) {
	comment := &domain.Comment{PostID: postID, AuthorID: authorID, Body: body}
	if err := u.commentRepo.Create(ctx, comment); err != nil {
		return nil, fmt.Errorf("コメント作成失敗: %w", err)
	}
	return comment, nil
}

func (u *commentUsecase) ListCommentsByPost(ctx context.Context, postID uint) ([]domain.Comment, error) {
	return u.commentRepo.FindByPostID(ctx, postID)
}

func (u *commentUsecase) DeleteComment(ctx context.Context, id uint) error {
	return u.commentRepo.Delete(ctx, id)
}
