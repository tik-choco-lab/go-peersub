package peersub

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/pion/webrtc/v3"
)

type Client struct {
	roomId       string
	selfId       string
	signalingURL string

	mu    sync.RWMutex
	rooms map[string]map[string]*peerConn // topic -> peerId -> peerConn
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
		rooms:        make(map[string]map[string]*peerConn),
		cache:        newCache(),
		subs:         make(map[string][]func([]byte)),
		closed:       make(chan struct{}),
		sigDialer:    websocket.DefaultDialer,
	}

	go c.maintenance()

	return c, nil
}

func (c *Client) Publish(topic string, data []byte) error {
	if err := c.joinRoom(topic); err != nil {
		return err
	}
	msg := NewMessage(topic, data, c.selfId)
	c.broadcast(msg)
	return nil
}

func (c *Client) Subscribe(topic string, handler func(data []byte)) error {
	if err := c.joinRoom(topic); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.subs[topic] = append(c.subs[topic], handler)
	return nil
}

// ConnectedPeerCount returns the number of distinct connected peers across topics.
func (c *Client) ConnectedPeerCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	connected := make(map[string]struct{})
	for _, peers := range c.rooms {
		for id, peer := range peers {
			if peer.pc.ConnectionState() == webrtc.PeerConnectionStateConnected {
				connected[id] = struct{}{}
			}
		}
	}
	return len(connected)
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
	for _, peers := range c.rooms {
		for _, p := range peers {
			p.pc.Close()
		}
	}
	c.rooms = make(map[string]map[string]*peerConn)
	c.mu.Unlock()
	c.sigMu.Lock()
	if c.sigConn != nil {
		c.sigConn.Close()
	}
	c.sigMu.Unlock()
}
