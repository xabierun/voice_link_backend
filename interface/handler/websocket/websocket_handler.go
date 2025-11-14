package websocket

import (
	"voice-link/usecase"

	"github.com/labstack/echo/v4"
)

// WebSocketHandler は、WebSocket接続を処理するHTTPハンドラーです
type WebSocketHandler struct {
	websocketUseCase usecase.WebSocketUseCase
}

// NewWebSocketHandler は、新しいWebSocketHandlerインスタンスを作成します
func NewWebSocketHandler(websocketUseCase usecase.WebSocketUseCase) *WebSocketHandler {
	return &WebSocketHandler{
		websocketUseCase: websocketUseCase,
	}
}

// HandleWebSocket は、WebSocket接続を処理するEchoハンドラーです
func (h *WebSocketHandler) HandleWebSocket(c echo.Context) error {
	return h.websocketUseCase.HandleConnection(c)
}
