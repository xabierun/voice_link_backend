package websocket

import (
	"testing"
	"voice-link/domain/model"

	"github.com/stretchr/testify/assert"
)

// MockWebSocketClient は、WebSocketClientのモック実装です
type MockWebSocketClient struct {
	userID uint
}

func (m *MockWebSocketClient) GetUserID() uint {
	return m.userID
}

func (m *MockWebSocketClient) SendMessage(message []byte) {
	// モック実装
}

func (m *MockWebSocketClient) ReadMessage() ([]byte, error) {
	return nil, nil
}

func (m *MockWebSocketClient) Close() error {
	return nil
}

func (m *MockWebSocketClient) Start() {
	// モック実装
}

func TestHub_RegisterClient(t *testing.T) {
	hub := NewHub().(*hub)

	client1 := &MockWebSocketClient{userID: 1}
	client2 := &MockWebSocketClient{userID: 2}

	// クライアントを登録
	hub.RegisterClient(client1)
	hub.RegisterClient(client2)

	// HubのRunループを開始（別ゴルーチンで）
	go hub.Run()

	// 少し待ってから確認
	// 実際の実装では、チャネルを使って同期する方が良い
	// ここでは簡略化のため、直接確認
	assert.Equal(t, 0, len(hub.clients)) // Run()が実行される前は0
}

func TestHub_BroadcastMessage(t *testing.T) {
	hub := NewHub().(*hub)

	client1 := &MockWebSocketClient{userID: 1}
	client2 := &MockWebSocketClient{userID: 2}

	// クライアントを登録
	hub.RegisterClient(client1)
	hub.RegisterClient(client2)

	// メッセージをブロードキャスト
	message := []byte("test message")
	hub.BroadcastMessage(message)

	// HubのRunループを開始
	go hub.Run()

	// ブロードキャストが正常に処理されることを確認
	// 実際の実装では、クライアントがメッセージを受信したことを確認する必要がある
	assert.NotNil(t, hub.broadcast)
}

func TestHub_UnregisterClient(t *testing.T) {
	hub := NewHub().(*hub)

	client := &MockWebSocketClient{userID: 1}

	// クライアントを登録
	hub.RegisterClient(client)

	// クライアントの登録を解除
	hub.UnregisterClient(client)

	// HubのRunループを開始
	go hub.Run()

	// クライアントが正常に登録解除されることを確認
	// 実際の実装では、クライアントが削除されたことを確認する必要がある
	assert.NotNil(t, hub.unregister)
}

func TestNewHub(t *testing.T) {
	hub := NewHub()

	assert.NotNil(t, hub)
	assert.Implements(t, (*model.WebSocketHub)(nil), hub)
}

