package peersub

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID      string `json:"id"`
	Topic   string `json:"topic"`
	Payload []byte `json:"payload"`
	Sender  string `json:"sender"`
	Hops    int    `json:"hops"`
}

func NewMessage(topic string, payload []byte, sender string) Message {
	return Message{
		ID:      uuid.New().String(),
		Topic:   topic,
		Payload: payload,
		Sender:  sender,
		Hops:    0,
	}
}

func (m Message) Marshal() []byte {
	data, _ := json.Marshal(m)
	return data
}

func UnmarshalMessage(data []byte) (Message, error) {
	var m Message
	err := json.Unmarshal(data, &m)
	return m, err
}

type cache struct {
	seen map[string]time.Time
}

func newCache() *cache {
	return &cache{
		seen: make(map[string]time.Time),
	}
}

func (c *cache) add(id string) bool {
	if _, ok := c.seen[id]; ok {
		return false
	}
	c.seen[id] = time.Now()
	return true
}

func (c *cache) cleanup(expiry time.Duration) {
	now := time.Now()
	for id, t := range c.seen {
		if now.Sub(t) > expiry {
			delete(c.seen, id)
		}
	}
}
