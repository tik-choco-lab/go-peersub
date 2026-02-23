package peersub

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Client struct {
	roomId       string
	selfId       string
	signalingURL string

	mu    sync.RWMutex
	peers map[string]*peerConn
	cache *cache
	subs  map[string][]func([]byte)

	sigConn   *websocket.Conn
	sigDialer *websocket.Dialer
	sigMu     sync.Mutex
	closed    chan struct{}
}

func NewClient(roomId string) (*Client, error) {
	c := &Client{
		roomId:       roomId,
		selfId:       uuid.New().String(),
		signalingURL: DefaultSignalingURL,
		peers:        make(map[string]*peerConn),
		cache:        newCache(),
		subs:         make(map[string][]func([]byte)),
		closed:       make(chan struct{}),
		sigDialer:    websocket.DefaultDialer,
	}

	if err := c.connectSignaling(); err != nil {
		return nil, err
	}

	go c.readSignaling()
	go c.maintenance()

	return c, nil
}

func (c *Client) Publish(topic string, data []byte) error {
	msg := NewMessage(topic, data, c.selfId)
	c.broadcast(msg)
	return nil
}

func (c *Client) Subscribe(topic string, handler func(data []byte)) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.subs[topic] = append(c.subs[topic], handler)
	return nil
}

func (c *Client) maintenance() {
	ticker := time.NewTicker(CleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			c.cache.cleanup(CacheExpiry)
		case <-c.closed:
			return
		}
	}
}

func (c *Client) Close() {
	close(c.closed)
	c.mu.Lock()
	for _, p := range c.peers {
		p.pc.Close()
	}
	c.peers = make(map[string]*peerConn)
	c.mu.Unlock()
	c.sigMu.Lock()
	if c.sigConn != nil {
		c.sigConn.Close()
	}
	c.sigMu.Unlock()
}
