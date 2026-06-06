package repository

import "context"

// TransactionRunner はコールバック方式のトランザクションを提供する。
// fn が nil を返すとコミット、error を返すとロールバックされる。
type TransactionRunner interface {
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// Transaction は手動制御のトランザクションハンドルを表す。
type Transaction interface {
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

// TransactionManager は TransactionRunner に加え、手動 Begin を提供する。
// Begin が返す context には TX が埋め込まれており、各 Repository はこれを透過的に使用する。
type TransactionManager interface {
	TransactionRunner
	Begin(ctx context.Context) (context.Context, Transaction, error)
}
