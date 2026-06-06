package main

import (
	"context"
	"log"
	"log/slog"
	"os"

	"github.com/joho/godotenv"

	"github.com/poty-tom/mysql-gorm/internal/infrastructure/database"
	infrarepo "github.com/poty-tom/mysql-gorm/internal/infrastructure/repository"
	"github.com/poty-tom/mysql-gorm/internal/usecase"
)

func main() {
	_ = godotenv.Load()

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})))

	// 1. DB接続
	db, err := database.NewDB()
	if err != nil {
		log.Fatalf("DB接続失敗: %v", err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	// 2. AutoMigrate
	if err := database.Migrate(db); err != nil {
		log.Fatalf("マイグレーション失敗: %v", err)
	}

	// 3. infrastructure層: リポジトリ生成 (*gorm.DB はここで閉じる)
	userRepo := infrarepo.NewUserRepository(db)
	postRepo := infrarepo.NewPostRepository(db)
	commentRepo := infrarepo.NewCommentRepository(db)
	txRunner := infrarepo.NewTransactionRunner(db)

	// 4. usecase層: リポジトリインターフェースのみに依存 (gorm.io/gorm を参照しない)
	userUC := usecase.NewUserUsecase(userRepo)
	postUC := usecase.NewPostUsecase(postRepo)
	commentUC := usecase.NewCommentUsecase(commentRepo)
	demoUC := usecase.NewDemoUsecase(userRepo, postRepo, commentRepo, txRunner)

	ctx := context.Background()

	// 5. CRUD デモ
	runCRUDDemo(ctx, userUC, postUC, commentUC)

	// 6. Eager load デモ
	if err := demoUC.RunEagerLoadDemo(ctx); err != nil {
		log.Fatalf("Eager loadデモ失敗: %v", err)
	}

	// 7. トランザクション コールバックデモ
	if err := demoUC.RunTransactionCallbackDemo(ctx); err != nil {
		log.Fatalf("Txコールバックデモ失敗: %v", err)
	}

	// 8. トランザクション 手動デモ
	if err := demoUC.RunTransactionManualDemo(ctx); err != nil {
		log.Fatalf("Tx手動デモ失敗: %v", err)
	}

	slog.Info("全デモ完了")
}

func runCRUDDemo(ctx context.Context, userUC usecase.UserUsecase, postUC usecase.PostUsecase, commentUC usecase.CommentUsecase) {
	slog.Info("=== CRUD デモ開始 ===")

	// --- User CRUD ---
	user, err := userUC.CreateUser(ctx, "Alice", "alice@example.com")
	if err != nil {
		log.Fatalf("User作成失敗: %v", err)
	}
	slog.Info("User作成", "id", user.ID, "name", user.Name, "email", user.Email)

	found, err := userUC.GetUser(ctx, user.ID)
	if err != nil {
		log.Fatalf("User取得失敗: %v", err)
	}
	slog.Info("User取得", "id", found.ID, "name", found.Name)

	if err := userUC.UpdateUserName(ctx, user.ID, "Alice Updated"); err != nil {
		log.Fatalf("User更新失敗: %v", err)
	}
	slog.Info("User更新完了", "id", user.ID, "new_name", "Alice Updated")

	users, err := userUC.ListUsers(ctx)
	if err != nil {
		log.Fatalf("User一覧取得失敗: %v", err)
	}
	slog.Info("User一覧", "count", len(users))

	// --- Post CRUD ---
	post, err := postUC.CreatePost(ctx, user.ID, "Hello World", "最初の投稿です")
	if err != nil {
		log.Fatalf("Post作成失敗: %v", err)
	}
	slog.Info("Post作成", "id", post.ID, "title", post.Title)

	if err := postUC.UpdatePostTitle(ctx, post.ID, "Hello World (Updated)"); err != nil {
		log.Fatalf("Post更新失敗: %v", err)
	}
	slog.Info("Post更新完了", "id", post.ID)

	posts, err := postUC.ListPostsByUser(ctx, user.ID)
	if err != nil {
		log.Fatalf("Post一覧取得失敗: %v", err)
	}
	slog.Info("Post一覧", "count", len(posts))

	// --- Comment CRUD ---
	comment, err := commentUC.CreateComment(ctx, post.ID, user.ID, "最初のコメントです")
	if err != nil {
		log.Fatalf("Comment作成失敗: %v", err)
	}
	slog.Info("Comment作成", "id", comment.ID, "body", comment.Body)

	comments, err := commentUC.ListCommentsByPost(ctx, post.ID)
	if err != nil {
		log.Fatalf("Comment一覧取得失敗: %v", err)
	}
	slog.Info("Comment一覧", "count", len(comments))

	// --- Delete (ソフトデリート) ---
	if err := commentUC.DeleteComment(ctx, comment.ID); err != nil {
		log.Fatalf("Comment削除失敗: %v", err)
	}
	slog.Info("Comment削除完了 (soft delete)", "id", comment.ID)

	if err := postUC.DeletePost(ctx, post.ID); err != nil {
		log.Fatalf("Post削除失敗: %v", err)
	}
	slog.Info("Post削除完了 (soft delete)", "id", post.ID)

	if err := userUC.DeleteUser(ctx, user.ID); err != nil {
		log.Fatalf("User削除失敗: %v", err)
	}
	slog.Info("User削除完了 (soft delete)", "id", user.ID)

	slog.Info("=== CRUD デモ完了 ===")
}
