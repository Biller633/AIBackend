package client

import (
	"fmt"
	"time"

	"github.com/gorilla/websocket"
)

// Client WebSocket客户端
type Client struct {
	conn    *websocket.Conn
	addr    string
	timeout time.Duration
}

// NewClient 创建新的WebSocket客户端
func NewClient(addr string, timeout time.Duration) *Client {
	return &Client{
		addr:    addr,
		timeout: timeout,
	}
}

// Connect 连接到WebSocket服务器
func (c *Client) Connect() error {
	var err error
	c.conn, _, err = websocket.DefaultDialer.Dial(c.addr, nil)
	if err != nil {
		return fmt.Errorf("websocket connection failed: %v", err)
	}
	return nil
}

// Close 关闭连接
func (c *Client) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}

// Send 发送数据
func (c *Client) Send(data []byte) error {
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}
	return c.conn.WriteMessage(websocket.BinaryMessage, data)
}

// Receive 接收数据
func (c *Client) Receive() ([]byte, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("not connected")
	}

	// 设置读取超时
	c.conn.SetReadDeadline(time.Now().Add(c.timeout))

	_, message, err := c.conn.ReadMessage()
	if err != nil {
		return nil, fmt.Errorf("read message failed: %v", err)
	}

	return message, nil
}
