package peersub

import (
	"github.com/pion/webrtc/v3"
)

func (c *Client) onMessageReceived(data []byte, fromPeerId string) {
	m, err := UnmarshalMessage(data)
	if err != nil {
		return
	}

	if m.Hops >= MaxHops {
		return
	}

	if !c.cache.add(m.ID) {
		return
	}

	c.mu.RLock()
	handlers, ok := c.subs[m.Topic]
	c.mu.RUnlock()
	if ok {
		for _, h := range handlers {
			go h(m.Payload)
		}
	}

	m.Hops++
	c.broadcast(m, fromPeerId)
}

func (c *Client) broadcast(m Message, excludePeerIds ...string) {
	data := m.Marshal()
	sigRoomId := c.roomId + ":" + m.Topic

	c.mu.RLock()
	peers, ok := c.rooms[sigRoomId]
	if !ok {
		c.mu.RUnlock()
		return
	}
	peerList := make([]*peerConn, 0, len(peers))
	for id, p := range peers {
		shouldExclude := false
		for _, ex := range excludePeerIds {
			if id == ex {
				shouldExclude = true
				break
			}
		}
		if !shouldExclude {
			peerList = append(peerList, p)
		}
	}
	c.mu.RUnlock()

	for _, p := range peerList {
		if p.dc != nil && p.dc.ReadyState() == webrtc.DataChannelStateOpen {
			p.dc.Send(data)
		}
	}
}
