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

func (c *Client) dialSignaling() error {
	c.sigMu.Lock()
	defer c.sigMu.Unlock()

	if c.sigConn != nil {
		return nil
	}

	conn, _, err := c.sigDialer.Dial(c.signalingURL, nil)
	if err != nil {
		return err
	}

	c.sigConn = conn
	go c.readSignaling()

	return nil
}

func (c *Client) joinRoom(topic string) error {
	if err := c.dialSignaling(); err != nil {
		return err
	}

	sigRoomId := c.roomId + ":" + topic

	c.mu.Lock()
	if _, ok := c.rooms[sigRoomId]; !ok {
		c.rooms[sigRoomId] = make(map[string]*peerConn)
	}
	c.mu.Unlock()

	return c.sendSignaling(SignalingMessage{
		Type:     "Request",
		SenderId: c.selfId,
		RoomId:   sigRoomId,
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
			err := c.dialSignaling()
			if err == nil {
				log.Printf("Successfully reconnected to signaling")
				// Rejoin all rooms
				c.mu.RLock()
				for sigRoomId := range c.rooms {
					c.sendSignaling(SignalingMessage{
						Type:     "Request",
						SenderId: c.selfId,
						RoomId:   sigRoomId,
					})
				}
				c.mu.RUnlock()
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
				c.initiateConnection(msg.SenderId, msg.RoomId)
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
					room, ok := c.rooms[msg.RoomId]
					exists := false
					if ok {
						_, exists = room[id]
					}
					c.mu.RUnlock()
					if !exists && c.selfId < id {
						c.initiateConnection(id, msg.RoomId)
					}
				}
			}
		}
	}
}
