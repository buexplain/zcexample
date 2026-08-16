// Package ws 提供 WebSocket 演示所需的连接中心：管理客户端注册、广播与关闭。
package ws

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Event 是服务器与客户端之间交互的统一消息结构。
type Event struct {
	Type    string `json:"type"`              // 消息类型：join/leave/echo/server-time
	Seq     int    `json:"seq,omitempty"`     // 回显消息编号
	Content string `json:"content,omitempty"` // 消息内容
	Time    string `json:"time"`              // 服务器时间
	Clients int    `json:"clients,omitempty"` // 广播时的在线客户端数
}

// NewEvent 构造一条带服务器时间的消息。
func NewEvent(eventType, content string) Event {
	return Event{Type: eventType, Content: content, Time: time.Now().Format(time.RFC3339)}
}

// Bytes 序列化为 JSON 字节。
func (e Event) Bytes() []byte {
	data, _ := json.Marshal(e)
	return data
}

// Client 表示一个 WebSocket 客户端连接：send 通道串行化写操作，
// 由 WritePump 独占消费，保证并发场景下 gorilla 连接写入安全。
type Client struct {
	conn *websocket.Conn
	send chan []byte
	once sync.Once
}

// NewClient 创建客户端包装。
func NewClient(conn *websocket.Conn) *Client {
	return &Client{conn: conn, send: make(chan []byte, 32)}
}

// Send 非阻塞投递消息，发送缓冲满时丢弃（保证广播不被慢客户端阻塞）。
func (c *Client) Send(msg []byte) {
	select {
	case c.send <- msg:
	default:
	}
}

// Close 幂等关闭客户端：关闭 send 通道，WritePump 随之关闭连接。
func (c *Client) Close() {
	c.once.Do(func() { close(c.send) })
}

// WritePump 从 send 通道消费消息写入连接；通道关闭或 ctx 取消时退出。
func (c *Client) WritePump(ctx context.Context) {
	defer c.conn.Close()
	ping := time.NewTicker(30 * time.Second)
	defer ping.Stop()
	for {
		select {
		case msg, ok := <-c.send:
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage,
					websocket.FormatCloseMessage(websocket.CloseNormalClosure, "bye"))
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ping.C:
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

// Hub 管理全部客户端连接。
type Hub struct {
	mu      sync.RWMutex
	clients map[*Client]struct{}
}

// Default 全局默认连接中心，供控制器与广播器共用。
var Default = NewHub()

// NewHub 创建连接中心。
func NewHub() *Hub {
	return &Hub{clients: make(map[*Client]struct{})}
}

// Register 注册客户端连接。
func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
	slog.Info("ws client connected", "clients", h.Count())
}

// Unregister 注销客户端连接。
func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
	slog.Info("ws client disconnected", "clients", h.Count())
}

// Count 返回当前在线客户端数量。
func (h *Hub) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// Broadcast 向全部客户端广播消息。
func (h *Hub) Broadcast(msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		c.Send(msg)
	}
}

// BroadcastEvent 广播事件消息并附带当前在线客户端数。
func (h *Hub) BroadcastEvent(e Event) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	e.Clients = len(h.clients)
	data := e.Bytes()
	for c := range h.clients {
		c.Send(data)
	}
}

// CloseAll 关闭全部客户端（幂等，供优雅退出调用）。
func (h *Hub) CloseAll() {
	h.mu.Lock()
	clients := h.clients
	h.clients = make(map[*Client]struct{})
	h.mu.Unlock()
	for c := range clients {
		c.Close()
	}
}

// StartBroadcast 周期性向全部客户端广播服务器时间，ctx 取消时退出。
func (h *Hub) StartBroadcast(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			h.BroadcastEvent(Event{Type: "server-time", Time: time.Now().Format(time.RFC3339)})
		case <-ctx.Done():
			return
		}
	}
}
