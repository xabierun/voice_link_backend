package websocket

import (
	"log"
	"sync"
	"voice-link/domain/model"
)

// hub は、WebSocket接続を管理するHubの実装です
type hub struct {
	// 接続されているクライアント
	clients map[model.WebSocketClient]bool

	// クライアントへのブロードキャストメッセージ
	broadcast chan []byte

	// 新しいクライアントの登録
	register chan model.WebSocketClient

	// クライアントの登録解除
	unregister chan model.WebSocketClient

	// ミューテックス
	mu sync.RWMutex
}

// NewHub は、新しいHubインスタンスを作成します
func NewHub() model.WebSocketHub {
	return &hub{
		clients:    make(map[model.WebSocketClient]bool),
		broadcast:  make(chan []byte),
		register:   make(chan model.WebSocketClient),
		unregister: make(chan model.WebSocketClient),
	}
}

// RegisterClient は、新しいクライアントを登録します
func (h *hub) RegisterClient(client model.WebSocketClient) {
	h.register <- client
}

// UnregisterClient は、クライアントの登録を解除します
func (h *hub) UnregisterClient(client model.WebSocketClient) {
	h.unregister <- client
}

// BroadcastMessage は、全クライアントにメッセージをブロードキャストします
func (h *hub) BroadcastMessage(message []byte) {
	h.broadcast <- message
}

// Run は、Hubのメインループを実行します
func (h *hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("Client connected: UserID=%d, Total clients: %d", client.GetUserID(), len(h.clients))

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
			}
			h.mu.Unlock()
			log.Printf("Client disconnected: UserID=%d, Total clients: %d", client.GetUserID(), len(h.clients))

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				client.SendMessage(message)
			}
			h.mu.RUnlock()
		}
	}
}

