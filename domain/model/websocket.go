package model

// WebSocketHub は、WebSocket接続を管理するHubのインターフェースです
type WebSocketHub interface {
	// RegisterClient は、新しいクライアントを登録します
	RegisterClient(client WebSocketClient)
	// UnregisterClient は、クライアントの登録を解除します
	UnregisterClient(client WebSocketClient)
	// BroadcastMessage は、全クライアントにメッセージをブロードキャストします
	BroadcastMessage(message []byte)
	// Run は、Hubのメインループを開始します
	Run()
}

// WebSocketClient は、WebSocket接続を表すクライアントのインターフェースです
type WebSocketClient interface {
	// GetUserID は、クライアントのユーザーIDを取得します
	GetUserID() uint
	// SendMessage は、クライアントにメッセージを送信します
	SendMessage(message []byte)
	// ReadMessage は、クライアントからのメッセージを読み取ります
	ReadMessage() ([]byte, error)
	// Close は、クライアント接続を閉じます
	Close() error
	// Start は、クライアントの読み書きを開始します
	Start()
}
