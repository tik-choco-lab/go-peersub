package peersub

import (
	"encoding/json"
	"log"
	"time"
)

type SignalingMessage struct {
	Type       string `json:"Type"`
	Data       string `json:"Data,omitempty"`
	SenderId   string `json:"SenderId"`
	ReceiverId string `json:"ReceiverId,omitempty"`
	RoomId     string `json:"RoomId,omitempty"`
}

func (c *Client) connectSignaling() error {
	conn, _, err := c.sigDialer.Dial(c.signalingURL, nil)
	if err != nil {
		return err
	}

	c.sigConn = conn

	return c.sendSignaling(SignalingMessage{
		Type:     "Request",
		SenderId: c.selfId,
		RoomId:   c.roomId,
	})
}

func (c *Client) sendSignaling(msg SignalingMessage) error {
	c.sigMu.Lock()
	defer c.sigMu.Unlock()
	if c.sigConn == nil {
		return ErrSignalingClosed
	}
	return c.sigConn.WriteJSON(msg)
}

func (c *Client) readSignaling() {
	for {
		var msg SignalingMessage
		err := c.sigConn.ReadJSON(&msg)
		if err != nil {
			select {
			case <-c.closed:
				return
			default:
				log.Printf("Signaling read error: %v", err)
				c.reconnectSignaling()
				return
			}
		}

		c.handleSignaling(msg)
	}
}

func (c *Client) reconnectSignaling() {
	delay := 1 * time.Second
	maxDelay := 30 * time.Second

	for {
		select {
		case <-c.closed:
			return
		case <-time.After(delay):
			log.Printf("Attempting to reconnect to signaling...")
			err := c.connectSignaling()
			if err == nil {
				log.Printf("Successfully reconnected to signaling")
				go c.readSignaling()
				return
			}
			log.Printf("Reconnection failed: %v", err)
			delay *= 2
			if delay > maxDelay {
				delay = maxDelay
			}
		}
	}
}

func (c *Client) handleSignaling(msg SignalingMessage) {
	if msg.SenderId == c.selfId {
		return
	}

	switch msg.Type {
	case "Request":
		if msg.ReceiverId == "" || msg.ReceiverId == c.selfId {
			if c.selfId < msg.SenderId {
				c.initiateConnection(msg.SenderId)
			}
		}
	case "offer":
		c.handleOffer(msg)
	case "answer":
		c.handleAnswer(msg)
	case "candidate":
		c.handleCandidate(msg)
	case "peer_list":
		var pl struct {
			PeerIDs []string `json:"peer_ids"`
		}
		if err := json.Unmarshal([]byte(msg.Data), &pl); err == nil {
			for _, id := range pl.PeerIDs {
				if id != c.selfId {
					c.mu.RLock()
					_, exists := c.peers[id]
					c.mu.RUnlock()
					if !exists && c.selfId < id {
						c.initiateConnection(id)
					}
				}
			}
		}
	}
}
