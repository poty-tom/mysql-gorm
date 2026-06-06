package usecase

import (
	"context"
	"fmt"

	"github.com/poty-tom/mysql-gorm/internal/domain"
	"github.com/poty-tom/mysql-gorm/internal/repository"
)

type UserUsecase interface {
	CreateUser(ctx context.Context, name, email string) (*domain.User, error)
	GetUser(ctx context.Context, id uint) (*domain.User, error)
	ListUsers(ctx context.Context) ([]domain.User, error)
	UpdateUserName(ctx context.Context, id uint, name string) error
	DeleteUser(ctx context.Context, id uint) error
}

type userUsecase struct {
	userRepo repository.UserRepository
}

func NewUserUsecase(userRepo repository.UserRepository) UserUsecase {
	return &userUsecase{userRepo: userRepo}
}

func (u *userUsecase) CreateUser(ctx context.Context, name, email string) (*domain.User, error) {
	user := &domain.User{Name: name, Email: email}
	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("ユーザー作成失敗: %w", err)
	}
	return user, nil
}

func (u *userUsecase) GetUser(ctx context.Context, id uint) (*domain.User, error) {
	return u.userRepo.FindByID(ctx, id)
}

func (u *userUsecase) ListUsers(ctx context.Context) ([]domain.User, error) {
	return u.userRepo.FindAll(ctx)
}

func (u *userUsecase) UpdateUserName(ctx context.Context, id uint, name string) error {
	user, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	user.Name = name
	return u.userRepo.Update(ctx, user)
}

func (u *userUsecase) DeleteUser(ctx context.Context, id uint) error {
	return u.userRepo.Delete(ctx, id)
}
