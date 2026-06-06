package usecase

import (
	"context"
	"fmt"

	"github.com/poty-tom/mysql-gorm/internal/domain"
	"github.com/poty-tom/mysql-gorm/internal/repository"
)

type PostUsecase interface {
	CreatePost(ctx context.Context, userID uint, title, body string) (*domain.Post, error)
	GetPost(ctx context.Context, id uint) (*domain.Post, error)
	ListPostsByUser(ctx context.Context, userID uint) ([]domain.Post, error)
	UpdatePostTitle(ctx context.Context, id uint, title string) error
	DeletePost(ctx context.Context, id uint) error
}

type postUsecase struct {
	postRepo repository.PostRepository
}

func NewPostUsecase(postRepo repository.PostRepository) PostUsecase {
	return &postUsecase{postRepo: postRepo}
}

func (u *postUsecase) CreatePost(ctx context.Context, userID uint, title, body string) (*domain.Post, error) {
	post := &domain.Post{UserID: userID, Title: title, Body: body}
	if err := u.postRepo.Create(ctx, post); err != nil {
		return nil, fmt.Errorf("投稿作成失敗: %w", err)
	}
	return post, nil
}

func (u *postUsecase) GetPost(ctx context.Context, id uint) (*domain.Post, error) {
	return u.postRepo.FindByID(ctx, id)
}

func (u *postUsecase) ListPostsByUser(ctx context.Context, userID uint) ([]domain.Post, error) {
	return u.postRepo.FindByUserID(ctx, userID)
}

func (u *postUsecase) UpdatePostTitle(ctx context.Context, id uint, title string) error {
	post, err := u.postRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	post.Title = title
	return u.postRepo.Update(ctx, post)
}

func (u *postUsecase) DeletePost(ctx context.Context, id uint) error {
	return u.postRepo.Delete(ctx, id)
}
