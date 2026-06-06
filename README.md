# mysql-gorm

Go + GORM + MySQL を用いたクリーンアーキテクチャのサンプル実装。  
CRUD・Eager Load（Preload）・トランザクション（コールバック方式／手動方式）の典型パターンを動作するデモとして収録している。

---

## 目的

| テーマ | 内容 |
|---|---|
| レイヤー分離 | domain / repository interface / usecase / infrastructure の4層に分離し、usecase 層が `gorm.io/gorm` に依存しない設計を示す |
| Soft Delete | `gorm.DeletedAt` を埋め込むだけで論理削除が有効になる仕組みを示す |
| Eager Load | `Preload` による1〜3段階の関連取得パターンを示す |
| トランザクション | context にTXを埋め込む手法でusecaseを汚染せずに伝播させる2方式を示す |

---

## プロジェクト構成

```
.
├── cmd/
│   └── main.go                          # エントリポイント・依存解決・デモ実行
├── internal/
│   ├── domain/                          # ドメインモデル（構造体 + GORMタグ）
│   │   ├── user.go
│   │   ├── post.go
│   │   └── comment.go
│   ├── repository/                      # リポジトリ・トランザクションインターフェース
│   │   ├── user_repository.go
│   │   ├── post_repository.go
│   │   ├── comment_repository.go
│   │   └── transaction.go
│   ├── usecase/                         # ビジネスロジック（gorm非依存）
│   │   ├── user_usecase.go
│   │   ├── post_usecase.go
│   │   ├── comment_usecase.go
│   │   └── demo_usecase.go
│   └── infrastructure/
│       ├── database/
│       │   └── mysql.go                 # DB接続・コネクションプール・AutoMigrate
│       └── repository/                  # GORMによるリポジトリ実装
│           ├── user_repository.go
│           ├── post_repository.go
│           ├── comment_repository.go
│           └── transaction.go           # dbFromCtx・RunInTransaction・Begin/Commit/Rollback
├── docker-compose.yml                   # MySQL 8.4 コンテナ
├── .env.example                         # 環境変数サンプル
├── go.mod
└── go.sum
```

---

## 依存関係

```
go 1.26.4

gorm.io/gorm              v1.31.1   ORM本体
gorm.io/driver/mysql      v1.6.0    MySQLドライバアダプタ
github.com/go-sql-driver/mysql v1.8.1  (indirect) 実体のMySQLドライバ
github.com/joho/godotenv  v1.5.1    .envファイル読み込み
```

usecase・domain・repository interface は `gorm.io/gorm` を import しない。GORM への直接依存は `internal/infrastructure/` に閉じている。

---

## ドメインモデルと ER 図

```
users
  id          UINT PK
  name        VARCHAR(100) NOT NULL
  email       VARCHAR(255) NOT NULL UNIQUE
  created_at  DATETIME
  updated_at  DATETIME
  deleted_at  DATETIME (soft delete index)

posts
  id          UINT PK
  user_id     UINT NOT NULL INDEX  --FK--> users.id
  title       VARCHAR(200) NOT NULL
  body        TEXT
  created_at  DATETIME
  updated_at  DATETIME
  deleted_at  DATETIME (soft delete index)

comments
  id          UINT PK
  post_id     UINT NOT NULL INDEX  --FK--> posts.id
  author_id   UINT NOT NULL INDEX  --FK--> users.id  ※命名規則外のFK名のためタグで明示
  body        TEXT NOT NULL
  created_at  DATETIME
  updated_at  DATETIME
  deleted_at  DATETIME (soft delete index)
```

> **注意**: `Comment.AuthorID` はGORMのデフォルト命名規則（`UserID`）と異なるため、  
> `gorm:"foreignKey:AuthorID"` タグで外部キーを明示している。

---

## レイヤーの依存関係

```
cmd/main.go
  └── infrastructure/database        DB接続・AutoMigrate
  └── infrastructure/repository      GORM実装（*gorm.DB を保持）
        └── domain                   構造体参照
        └── repository (interface)   インターフェース実装
  └── usecase
        └── repository (interface)   インターフェースのみ参照（*gorm.DB 非依存）
        └── domain                   構造体参照
```

---

## DB アクセスのポイント

### 1. コネクションプール設定

`internal/infrastructure/database/mysql.go` で `sql.DB` に対して以下を設定している。

| 設定 | 値 |
|---|---|
| `SetMaxOpenConns` | 25 |
| `SetMaxIdleConns` | 10 |
| `SetConnMaxLifetime` | 30分 |
| `SetConnMaxIdleTime` | 10分 |

### 2. Soft Delete

全モデルに `gorm.DeletedAt` を埋め込んでいる。`db.Delete()` は `UPDATE ... SET deleted_at = NOW()` を発行し、通常の `Find` / `First` では `WHERE deleted_at IS NULL` が自動付与される。

### 3. context へのトランザクション埋め込み

`dbFromCtx` が各リポジトリの全メソッドで使われており、contextにTXが入っていればそれを、なければ通常の `*gorm.DB` を返す。usecase 層は `*gorm.DB` を一切知らずにトランザクションを利用できる。

```go
// internal/infrastructure/repository/transaction.go
func dbFromCtx(ctx context.Context, base *gorm.DB) *gorm.DB {
    if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok && tx != nil {
        return tx
    }
    return base.WithContext(ctx)
}
```

### 4. Eager Load（Preload）

GORMの `Preload` で関連を一括取得する。N+1問題を回避するため、必要な関連は呼び出し側でまとめて指定する。

| メソッド | 発行されるPreload |
|---|---|
| `FindAllWithPosts` | `Preload("Posts")` |
| `FindAllWithPostsAndComments` | `Preload("Posts")` + `Preload("Posts.Comments")` |
| `FindAllWithFull` | Posts + Posts.Comments + Posts.Comments.Author（3段階） |
| `FindAllWithCommentsAndAuthor` | `Preload("Comments")` + `Preload("Comments.Author")` |

---

## トランザクション方式

### コールバック方式（`RunInTransaction`）

```go
err := txRunner.RunInTransaction(ctx, func(txCtx context.Context) error {
    // txCtx を渡すだけで自動的にTX内で実行される
    _ = userRepo.Create(txCtx, user)
    _ = postRepo.Create(txCtx, post)
    return nil // nil → COMMIT / error → ROLLBACK
})
```

内部では `db.Transaction(func(tx *gorm.DB) error { ... })` を使い、コールバックの返り値でコミット／ロールバックを制御する。

### 手動方式（`Begin` / `Commit` / `Rollback`）

```go
txCtx, tx, err := txRunner.Begin(ctx)
// 以降 txCtx を各リポジトリに渡す（同一TXで動く）
if err := userRepo.Create(txCtx, user); err != nil {
    _ = tx.Rollback(txCtx)
    return err
}
if err := tx.Commit(txCtx); err != nil {
    _ = tx.Rollback(txCtx)
    return err
}
```

`Begin` が返す `txCtx` の内部に `*gorm.DB`（TX）が格納されており、以降のリポジトリ呼び出しはすべて同一TX上で動作する。

---

## 起動手順

### 1. 環境変数の設定

```bash
cp .env.example .env
# .env を必要に応じて編集
```

### 2. MySQL コンテナ起動

```bash
docker compose up -d
```

`healthcheck` が通るまで約30秒かかる。

### 3. アプリ実行

```bash
go run ./cmd/main.go
```

起動時に `AutoMigrate` でテーブルを自動作成し、以下のデモを順に実行する。

| ステップ | 内容 |
|---|---|
| CRUD デモ | User / Post / Comment の作成・取得・更新・削除（soft delete）|
| Eager Load デモ | 4パターンの Preload を実行しJSON出力 |
| Txコールバックデモ | `RunInTransaction` でUser + Postをアトミックに作成 |
| Tx手動デモ | `Begin / Commit / Rollback` でUser + Postをアトミックに作成 |

---

## 実行フロー（シーケンス概要）

```
main
 ├─ database.NewDB()           接続 + コネクションプール設定
 ├─ database.Migrate()         AutoMigrate (users / posts / comments)
 ├─ infrarepo.New*()           GORM実装リポジトリ生成（*gorm.DB を注入）
 ├─ usecase.New*()             ユースケース生成（interfaceのみ注入）
 │
 ├─ runCRUDDemo()
 │   ├─ userUC.CreateUser      → userRepo.Create       → INSERT users
 │   ├─ userUC.GetUser         → userRepo.FindByID     → SELECT users WHERE id=? AND deleted_at IS NULL
 │   ├─ userUC.UpdateUserName  → FindByID + repo.Update → SELECT + UPDATE users
 │   ├─ userUC.ListUsers       → userRepo.FindAll      → SELECT users WHERE deleted_at IS NULL
 │   ├─ postUC.CreatePost      → postRepo.Create       → INSERT posts
 │   ├─ postUC.UpdatePostTitle → FindByID + repo.Update → SELECT + UPDATE posts
 │   ├─ commentUC.CreateComment→ commentRepo.Create    → INSERT comments
 │   ├─ commentUC.DeleteComment→ commentRepo.Delete    → UPDATE comments SET deleted_at=NOW()
 │   ├─ postUC.DeletePost      → postRepo.Delete       → UPDATE posts SET deleted_at=NOW()
 │   └─ userUC.DeleteUser      → userRepo.Delete       → UPDATE users SET deleted_at=NOW()
 │
 ├─ demoUC.RunEagerLoadDemo()
 │   ├─ テストデータ作成（User + 2Post + 1Comment）
 │   ├─ FindAllWithPosts               → SELECT users + SELECT posts WHERE user_id IN(...)
 │   ├─ FindAllWithPostsAndComments    → +SELECT comments WHERE post_id IN(...)
 │   ├─ FindAllWithFull                → +SELECT users WHERE id IN(...)  ※Comment.Author
 │   └─ FindAllWithCommentsAndAuthor   → Post起点で同様
 │
 ├─ demoUC.RunTransactionCallbackDemo()
 │   └─ RunInTransaction → BEGIN → INSERT user → INSERT post → COMMIT
 │
 └─ demoUC.RunTransactionManualDemo()
     └─ Begin → INSERT user → INSERT post → Commit
```
