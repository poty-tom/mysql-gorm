package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/poty-tom/mysql-gorm/internal/domain"
	"github.com/poty-tom/mysql-gorm/internal/repository"
)

type DemoUsecase interface {
	RunEagerLoadDemo(ctx context.Context) error
	RunTransactionCallbackDemo(ctx context.Context) error
	RunTransactionManualDemo(ctx context.Context) error
}

type demoUsecase struct {
	userRepo    repository.UserRepository
	postRepo    repository.PostRepository
	commentRepo repository.CommentRepository
	txRunner    repository.TransactionManager
}

func NewDemoUsecase(
	userRepo repository.UserRepository,
	postRepo repository.PostRepository,
	commentRepo repository.CommentRepository,
	txRunner repository.TransactionManager,
) DemoUsecase {
	return &demoUsecase{
		userRepo:    userRepo,
		postRepo:    postRepo,
		commentRepo: commentRepo,
		txRunner:    txRunner,
	}
}

// RunEagerLoadDemo はテストデータを作成し、段階的な Preload パターンをデモする。
func (u *demoUsecase) RunEagerLoadDemo(ctx context.Context) error {
	slog.Info("=== Eager Load デモ開始 ===")

	// テストデータ作成
	user := &domain.User{Name: "Eager User", Email: "eager@example.com"}
	if err := u.userRepo.Create(ctx, user); err != nil {
		return fmt.Errorf("テストユーザー作成失敗: %w", err)
	}
	post1 := &domain.Post{UserID: user.ID, Title: "Eager Post 1", Body: "1つ目の投稿"}
	post2 := &domain.Post{UserID: user.ID, Title: "Eager Post 2", Body: "2つ目の投稿"}
	if err := u.postRepo.Create(ctx, post1); err != nil {
		return err
	}
	if err := u.postRepo.Create(ctx, post2); err != nil {
		return err
	}
	comment := &domain.Comment{PostID: post1.ID, AuthorID: user.ID, Body: "Eager loadのテストコメント"}
	if err := u.commentRepo.Create(ctx, comment); err != nil {
		return err
	}

	// ① Preload("Posts") のみ
	users, err := u.userRepo.FindAllWithPosts(ctx)
	if err != nil {
		return fmt.Errorf("FindAllWithPosts: %w", err)
	}
	logJSON("① User with Posts (1段階Preload)", filterByID(users, user.ID))

	// ② Preload("Posts") + Preload("Posts.Comments")
	users, err = u.userRepo.FindAllWithPostsAndComments(ctx)
	if err != nil {
		return fmt.Errorf("FindAllWithPostsAndComments: %w", err)
	}
	logJSON("② User with Posts.Comments (2段階Preload)", filterByID(users, user.ID))

	// ③ 3段階: Posts + Posts.Comments + Posts.Comments.Author
	users, err = u.userRepo.FindAllWithFull(ctx)
	if err != nil {
		return fmt.Errorf("FindAllWithFull: %w", err)
	}
	logJSON("③ User with Posts.Comments.Author (3段階Preload)", filterByID(users, user.ID))

	// ④ Post 側から Comments + Author を Preload
	posts, err := u.postRepo.FindAllWithCommentsAndAuthor(ctx)
	if err != nil {
		return fmt.Errorf("FindAllWithCommentsAndAuthor: %w", err)
	}
	logJSON("④ Posts with Comments.Author (Post起点Preload)", filterPostsByUserID(posts, user.ID))

	slog.Info("=== Eager Load デモ完了 ===")
	return nil
}

// RunTransactionCallbackDemo はコールバック方式のトランザクションをデモする。
// fn が nil を返すとコミット、error を返すとロールバックされる。
func (u *demoUsecase) RunTransactionCallbackDemo(ctx context.Context) error {
	slog.Info("=== トランザクション コールバックデモ開始 ===")

	err := u.txRunner.RunInTransaction(ctx, func(txCtx context.Context) error {
		user := &domain.User{Name: "Tx Callback User", Email: "tx-callback@example.com"}
		if err := u.userRepo.Create(txCtx, user); err != nil {
			return err
		}
		slog.Info("Tx: User 作成", "id", user.ID, "name", user.Name)

		post := &domain.Post{UserID: user.ID, Title: "Tx Callback Post", Body: "コールバックTx内で作成"}
		if err := u.postRepo.Create(txCtx, post); err != nil {
			return err
		}
		slog.Info("Tx: Post 作成", "id", post.ID, "title", post.Title)

		return nil // nil を返すとコミット
	})
	if err != nil {
		return fmt.Errorf("コールバックTxデモ失敗: %w", err)
	}

	slog.Info("=== トランザクション コールバックデモ完了 (コミット済み) ===")
	return nil
}

// RunTransactionManualDemo は手動 Begin/Commit/Rollback 方式のトランザクションをデモする。
func (u *demoUsecase) RunTransactionManualDemo(ctx context.Context) error {
	slog.Info("=== トランザクション 手動デモ開始 ===")

	txCtx, tx, err := u.txRunner.Begin(ctx)
	if err != nil {
		return fmt.Errorf("Begin失敗: %w", err)
	}

	user := &domain.User{Name: "Tx Manual User", Email: "tx-manual@example.com"}
	if err := u.userRepo.Create(txCtx, user); err != nil {
		_ = tx.Rollback(txCtx)
		slog.Warn("Tx: ロールバック実行", "reason", err.Error())
		return fmt.Errorf("User作成失敗 → ロールバック: %w", err)
	}
	slog.Info("Tx: User 作成", "id", user.ID)

	post := &domain.Post{UserID: user.ID, Title: "Tx Manual Post", Body: "手動Tx内で作成"}
	if err := u.postRepo.Create(txCtx, post); err != nil {
		_ = tx.Rollback(txCtx)
		slog.Warn("Tx: ロールバック実行", "reason", err.Error())
		return fmt.Errorf("Post作成失敗 → ロールバック: %w", err)
	}
	slog.Info("Tx: Post 作成", "id", post.ID)

	if err := tx.Commit(txCtx); err != nil {
		_ = tx.Rollback(txCtx)
		return fmt.Errorf("コミット失敗: %w", err)
	}

	slog.Info("=== トランザクション 手動デモ完了 (コミット済み) ===")
	return nil
}

func logJSON(label string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		slog.Error("JSON変換失敗", "label", label, "error", err)
		return
	}
	slog.Info(label, "data", string(b))
}

func filterByID(users []domain.User, id uint) []domain.User {
	var result []domain.User
	for _, u := range users {
		if u.ID == id {
			result = append(result, u)
		}
	}
	return result
}

func filterPostsByUserID(posts []domain.Post, userID uint) []domain.Post {
	var result []domain.Post
	for _, p := range posts {
		if p.UserID == userID {
			result = append(result, p)
		}
	}
	return result
}
