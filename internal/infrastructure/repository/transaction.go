package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	repoiface "github.com/poty-tom/mysql-gorm/internal/repository"
)

type txKey struct{}

// dbFromCtx は context に TX が埋め込まれていればそれを、なければ base を返す。
// 各リポジトリがこれを使うことで、usecase 層に *gorm.DB を露出せずトランザクションを伝播させる。
func dbFromCtx(ctx context.Context, base *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok && tx != nil {
		return tx
	}
	return base.WithContext(ctx)
}

type transactionRunner struct {
	db *gorm.DB
}

func NewTransactionRunner(db *gorm.DB) repoiface.TransactionManager {
	return &transactionRunner{db: db}
}

// RunInTransaction はコールバック方式。fn が error を返すとロールバック、nil を返すとコミット。
func (r *transactionRunner) RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := context.WithValue(ctx, txKey{}, tx)
		return fn(txCtx)
	})
}

// Begin は手動制御方式。返った context に TX が埋め込まれているので、以降の Repository 呼び出しに渡す。
func (r *transactionRunner) Begin(ctx context.Context) (context.Context, repoiface.Transaction, error) {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return ctx, nil, fmt.Errorf("トランザクション開始に失敗しました: %w", tx.Error)
	}
	txCtx := context.WithValue(ctx, txKey{}, tx)
	return txCtx, &txHandle{tx: tx}, nil
}

type txHandle struct {
	tx *gorm.DB
}

func (h *txHandle) Commit(_ context.Context) error {
	if err := h.tx.Commit().Error; err != nil {
		return fmt.Errorf("コミットに失敗しました: %w", err)
	}
	return nil
}

func (h *txHandle) Rollback(_ context.Context) error {
	if err := h.tx.Rollback().Error; err != nil {
		return fmt.Errorf("ロールバックに失敗しました: %w", err)
	}
	return nil
}
