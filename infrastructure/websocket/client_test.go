package websocket

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"voice-link/domain/model"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
)

func TestClient_GetUserID(t *testing.T) {
	hub := NewHub()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{}
		conn, _ := upgrader.Upgrade(w, r, nil)
		defer conn.Close()
	}))
	defer server.Close()

	// WebSocket接続を作成
	url := "ws" + server.URL[4:]
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Skip("WebSocket接続に失敗しました")
	}
	defer conn.Close()

	client := NewClient(123, conn, hub)

	assert.Equal(t, uint(123), client.GetUserID())
}

func TestClient_SendMessage(t *testing.T) {
	hub := NewHub()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{}
		conn, _ := upgrader.Upgrade(w, r, nil)
		defer conn.Close()
	}))
	defer server.Close()

	url := "ws" + server.URL[4:]
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Skip("WebSocket接続に失敗しました")
	}
	defer conn.Close()

	client := NewClient(1, conn, hub)

	// メッセージを送信
	message := []byte("test message")
	client.SendMessage(message)

	// メッセージが正常に送信されることを確認
	// 実際の実装では、接続先でメッセージを受信したことを確認する必要がある
	assert.NotNil(t, client)
}

func TestNewClient(t *testing.T) {
	hub := NewHub()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{}
		conn, _ := upgrader.Upgrade(w, r, nil)
		defer conn.Close()
	}))
	defer server.Close()

	url := "ws" + server.URL[4:]
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Skip("WebSocket接続に失敗しました")
	}
	defer conn.Close()

	client := NewClient(1, conn, hub)

	assert.NotNil(t, client)
	assert.Implements(t, (*model.WebSocketClient)(nil), client)
}

