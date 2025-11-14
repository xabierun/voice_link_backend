# アーキテクチャルール

このドキュメントは、Voice Link Backend APIのアーキテクチャルールとガイドラインを定義します。

## アーキテクチャ概要

本プロジェクトは、**Clean Architecture（クリーンアーキテクチャ）**の原則に基づいて設計されています。各層が明確な責務を持ち、依存関係の方向が一方向に保たれることで、保守性とテスタビリティを確保しています。

## レイヤー構造

```
┌─────────────────────────────────────┐
│         Interface Layer              │  ← HTTPハンドラー、ルーティング
├─────────────────────────────────────┤
│         UseCase Layer                │  ← ビジネスロジック
├─────────────────────────────────────┤
│         Domain Layer                 │  ← ドメインモデル、インターフェース
├─────────────────────────────────────┤
│      Infrastructure Layer            │  ← データベース、外部サービス
└─────────────────────────────────────┘
```

## 各層の責務

### 1. Domain層 (`domain/`)

**責務:**
- ドメインモデルの定義
- ビジネスルールの表現
- リポジトリインターフェースの定義
- 他の層への依存なし

**配置するもの:**
- エンティティ（`model/`）
- リポジトリインターフェース
- ドメインサービスインターフェース

**配置しないもの:**
- 実装コード
- フレームワーク依存のコード
- 外部ライブラリへの直接依存

**例:**
```go
// domain/model/user.go
type User struct {
    ID    uint
    Name  string
    Email string
}

type UserRepository interface {
    Create(user *User) error
    FindByID(id uint) (*User, error)
}
```

### 2. Infrastructure層 (`infrastructure/`)

**責務:**
- Domain層で定義されたインターフェースの実装
- 外部システム（データベース、API、WebSocket等）との連携
- 技術的な詳細の実装

**配置するもの:**
- リポジトリの実装（`persistence/`）
- WebSocket実装（`websocket/`）
- 外部APIクライアント
- 設定管理

**配置しないもの:**
- ビジネスロジック
- HTTPハンドラー

**例:**
```go
// infrastructure/persistence/user_repository.go
type userRepository struct {
    db *gorm.DB
}

func (r *userRepository) Create(user *model.User) error {
    return r.db.Create(user).Error
}
```

### 3. UseCase層 (`usecase/`)

**責務:**
- ビジネスロジックの実装
- ドメインオブジェクトの操作
- トランザクション管理
- バリデーション

**配置するもの:**
- ユースケースの実装
- ビジネスロジック
- ドメインオブジェクトの組み合わせ

**配置しないもの:**
- HTTPリクエスト/レスポンスの処理
- フレームワーク固有のコード
- データベース接続の詳細

**依存関係:**
- Domain層のみに依存
- Infrastructure層の実装は、Domain層のインターフェース経由で使用

**例:**
```go
// usecase/user_usecase.go
type userUseCase struct {
    userRepo model.UserRepository
}

func (u *userUseCase) Register(name, email, password string) (*model.User, error) {
    // ビジネスロジック
    hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    user := &model.User{
        Name:     name,
        Email:    email,
        Password: string(hashedPassword),
    }
    return user, u.userRepo.Create(user)
}
```

### 4. Interface層 (`interface/`)

**責務:**
- HTTPリクエスト/レスポンスの処理
- ルーティング設定
- ミドルウェア
- 入力のバリデーション（HTTPレベル）

**配置するもの:**
- HTTPハンドラー（`handler/`）
- ルーター（`router/`）
- ミドルウェア（`middleware/`）
- DTO（Data Transfer Object）

**配置しないもの:**
- ビジネスロジック
- データベースアクセス

**依存関係:**
- UseCase層に依存
- Domain層のインターフェースを使用

**例:**
```go
// interface/handler/user/user_handler.go
type UserHandler struct {
    userUseCase usecase.UserUseCase
}

func (h *UserHandler) GetCurrentUser(c echo.Context) error {
    userID := middleware.GetUserIDFromContext(c)
    user, err := h.userUseCase.GetByID(userID)
    if err != nil {
        return common.SendNotFoundError(c, "User not found")
    }
    return c.JSON(http.StatusOK, user)
}
```

## 依存関係のルール

### 依存関係の方向

```
Interface → UseCase → Domain ← Infrastructure
```

**重要な原則:**
1. **Domain層は他の層に依存しない**
2. **UseCase層はDomain層のみに依存**
3. **Infrastructure層はDomain層のインターフェースを実装**
4. **Interface層はUseCase層に依存**

### 禁止事項

❌ **Domain層から他の層をインポート**
```go
// ❌ 悪い例
import "voice-link/infrastructure/persistence"
```

❌ **UseCase層からInfrastructure層を直接インポート**
```go
// ❌ 悪い例（通常は避ける）
import "voice-link/infrastructure/persistence"
// 代わりにDomain層のインターフェースを使用
```

✅ **UseCase層からInfrastructure層をインポート（実装が必要な場合のみ）**
```go
// ✅ 良い例（WebSocketなど、実装が必要な場合）
import wsInfra "voice-link/infrastructure/websocket"
// Domain層のインターフェースを実装するため
```

❌ **Interface層にビジネスロジックを記述**
```go
// ❌ 悪い例
func (h *UserHandler) Register(c echo.Context) error {
    // ビジネスロジックをハンドラーに書かない
    hashedPassword := bcrypt.GenerateFromPassword(...)
    // ...
}
```

## ファイル命名規則

### パッケージ名
- 小文字のみ
- 単数形を使用
- 簡潔で明確な名前

### ファイル名
- スネークケース（`user_handler.go`）
- パッケージ名を含める（`user_handler.go` in `user` package）

### 構造体名
- パスカルケース
- インターフェースは動詞形（`UserRepository`）
- 実装は名詞形（`userRepository`）

## コード組織のルール

### 1. パッケージ構造

```
domain/
  └── model/
      ├── user.go          # ユーザーモデル
      └── websocket.go     # WebSocketインターフェース

infrastructure/
  ├── persistence/
  │   └── user_repository.go
  └── websocket/
      ├── hub.go
      └── client.go

usecase/
  ├── user_usecase.go
  └── websocket_usecase.go

interface/
  ├── handler/
  │   ├── auth/
  │   ├── user/
  │   └── websocket/
  ├── middleware/
  └── router/
```

### 2. 依存性注入

`main.go`で依存関係を注入します。

```go
// main.go
userRepo := persistence.NewUserRepository(db)
userUseCase := usecase.NewUserUseCase(userRepo)
userHandler := user.NewUserHandler(userUseCase)
```

### 3. インターフェースの定義場所

- **Domain層**: ビジネスロジックに関わるインターフェース
- **UseCase層**: ユースケースのインターフェース（オプション）

## 実装例

### WebSocket実装の例

**Domain層** (`domain/model/websocket.go`)
```go
type WebSocketHub interface {
    RegisterClient(client WebSocketClient)
    BroadcastMessage(message []byte)
    Run()
}
```

**Infrastructure層** (`infrastructure/websocket/hub.go`)
```go
type hub struct {
    clients map[model.WebSocketClient]bool
    // ...
}

func NewHub() model.WebSocketHub {
    return &hub{...}
}
```

**UseCase層** (`usecase/websocket_usecase.go`)
```go
type websocketUseCase struct {
    hub model.WebSocketHub
}

func (u *websocketUseCase) HandleConnection(c echo.Context) error {
    // JWT認証などのビジネスロジック
    client := wsInfra.NewClient(userID, conn, u.hub)
    client.Start()
    return nil
}
```

**Interface層** (`interface/handler/websocket/websocket_handler.go`)
```go
type WebSocketHandler struct {
    websocketUseCase usecase.WebSocketUseCase
}

func (h *WebSocketHandler) HandleWebSocket(c echo.Context) error {
    return h.websocketUseCase.HandleConnection(c)
}
```

## テスト戦略

### 各層のテスト方針

1. **Domain層**: ユニットテスト（ビジネスロジックの検証）
2. **UseCase層**: ユニットテスト（モックリポジトリを使用）
3. **Infrastructure層**: 統合テスト（実際のデータベースを使用）
4. **Interface層**: ユニットテスト（モックUseCaseを使用）

### モックの使用

UseCase層のテストでは、Domain層のインターフェースをモック化します。

```go
// usecase/user_usecase_test.go
type mockUserRepository struct {
    model.UserRepository
}

func (m *mockUserRepository) FindByID(id uint) (*model.User, error) {
    // モック実装
}
```

## チェックリスト

新しい機能を追加する際は、以下を確認してください：

- [ ] Domain層にインターフェースを定義したか
- [ ] Infrastructure層でインターフェースを実装したか
- [ ] UseCase層にビジネスロジックを実装したか
- [ ] Interface層のハンドラーは薄い層になっているか
- [ ] 依存関係の方向が正しいか
- [ ] テストが書かれているか

## 参考資料

- [Clean Architecture by Robert C. Martin](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Go Project Layout](https://github.com/golang-standards/project-layout)

