package usecase

import (
	"errors"
	"net/http"
	"os"
	"voice-link/domain/model"
	wsInfra "voice-link/infrastructure/websocket"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
)

// WebSocketUseCase は、WebSocket接続に関するビジネスロジックを定義するインターフェースです
type WebSocketUseCase interface {
	// HandleConnection は、WebSocket接続を処理します
	HandleConnection(c echo.Context) error
}

// JWTClaims は、JWTトークンに含まれるクレーム情報を定義します
type JWTClaims struct {
	UserID uint `json:"user_id"`
	jwt.RegisteredClaims
}

type websocketUseCase struct {
	hub model.WebSocketHub
	upgrader websocket.Upgrader
}

// NewWebSocketUseCase は、新しいWebSocketUseCaseインスタンスを作成します
func NewWebSocketUseCase(hub model.WebSocketHub) WebSocketUseCase {
	return &websocketUseCase{
		hub: hub,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				// 本番環境では適切なオリジンチェックを実装してください
				return true
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
	}
}

// HandleConnection は、WebSocket接続を処理します
func (u *websocketUseCase) HandleConnection(c echo.Context) error {
	// JWTトークンを取得
	userID, err := u.extractUserIDFromToken(c)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": err.Error(),
		})
	}

	// WebSocket接続にアップグレード
	conn, err := u.upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}

	// クライアントを作成して開始
	client := u.createClient(userID, conn)
	client.Start()

	return nil
}

// extractUserIDFromToken は、JWTトークンからユーザーIDを抽出します
func (u *websocketUseCase) extractUserIDFromToken(c echo.Context) (uint, error) {
	// クエリパラメータまたはヘッダーからトークンを取得
	tokenString := c.QueryParam("token")
	if tokenString == "" {
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader != "" {
			// Bearerトークンの形式をチェック
			if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
				tokenString = authHeader[7:]
			}
		}
	}

	if tokenString == "" {
		return 0, errors.New("token is required")
	}

	// JWTトークンを検証
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 署名アルゴリズムの検証
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(os.Getenv("JWT_SECRET")), nil
	})

	if err != nil {
		return 0, errors.New("invalid token")
	}

	// クレームの取得
	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return 0, errors.New("invalid token claims")
	}

	return claims.UserID, nil
}

// createClient は、WebSocketクライアントを作成します
func (u *websocketUseCase) createClient(userID uint, conn *websocket.Conn) model.WebSocketClient {
	// infrastructure層のクライアント実装を使用
	return wsInfra.NewClient(userID, conn, u.hub)
}

