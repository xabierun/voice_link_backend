package websocket

import (
	"log"
	"time"

	"github.com/gorilla/websocket"
	"voice-link/domain/model"
)

const (
	// 書き込みタイムアウト
	writeWait = 10 * time.Second
	// Pong待機時間
	pongWait = 60 * time.Second
	// Ping間隔（Pong待機時間より短くする）
	pingPeriod = (pongWait * 9) / 10
	// 最大メッセージサイズ
	maxMessageSize = 512
)

// client は、WebSocket接続を表すクライアントの実装です
type client struct {
	userID uint
	conn   *websocket.Conn
	send   chan []byte
	hub    model.WebSocketHub
}

// NewClient は、新しいクライアントインスタンスを作成します
func NewClient(userID uint, conn *websocket.Conn, hub model.WebSocketHub) model.WebSocketClient {
	return &client{
		userID: userID,
		conn:   conn,
		send:   make(chan []byte, 256),
		hub:    hub,
	}
}

// GetUserID は、クライアントのユーザーIDを取得します
func (c *client) GetUserID() uint {
	return c.userID
}

// SendMessage は、クライアントにメッセージを送信します
func (c *client) SendMessage(message []byte) {
	select {
	case c.send <- message:
	default:
		// 送信チャネルが満杯の場合、クライアントを切断
		c.hub.UnregisterClient(c)
		c.conn.Close()
	}
}

// ReadMessage は、クライアントからのメッセージを読み取ります
func (c *client) ReadMessage() ([]byte, error) {
	_, message, err := c.conn.ReadMessage()
	return message, err
}

// Close は、クライアント接続を閉じます
func (c *client) Close() error {
	close(c.send)
	return c.conn.Close()
}

// Start は、クライアントの読み書きを開始します
func (c *client) Start() {
	// Hubにクライアントを登録
	c.hub.RegisterClient(c)

	// 読み書きのゴルーチンを開始
	go c.writePump()
	go c.readPump()
}

// readPump は、クライアントからのメッセージを読み取ります
func (c *client) readPump() {
	defer func() {
		c.hub.UnregisterClient(c)
		c.conn.Close()
	}()

	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// メッセージを処理（必要に応じてカスタマイズ）
		log.Printf("Received message from UserID %d: %s", c.userID, string(message))

		// メッセージをブロードキャスト（必要に応じてカスタマイズ）
		c.hub.BroadcastMessage(message)
	}
}

// writePump は、クライアントへのメッセージを送信します
func (c *client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// キュー内のメッセージを送信
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

