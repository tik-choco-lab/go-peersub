package peersub

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/pion/webrtc/v3"
)

type peerConn struct {
	pc     *webrtc.PeerConnection
	dc     *webrtc.DataChannel
	id     string
	client *Client
	mu     sync.Mutex
}

func (c *Client) initiateConnection(peerId string, roomId string) {
	pc, err := c.newPeerConnection(peerId, roomId)
	if err != nil {
		log.Printf("Failed to create peer connection: %v", err)
		return
	}

	dc, err := pc.CreateDataChannel(DCLabel, nil)
	if err != nil {
		log.Printf("Failed to create data channel: %v", err)
		return
	}

	p := &peerConn{pc: pc, dc: dc, id: peerId, client: c}
	c.setupDataChannel(p, dc)

	c.mu.Lock()
	if _, ok := c.rooms[roomId]; !ok {
		c.rooms[roomId] = make(map[string]*peerConn)
	}
	c.rooms[roomId][peerId] = p
	c.mu.Unlock()

	offer, err := pc.CreateOffer(nil)
	if err != nil {
		return
	}
	pc.SetLocalDescription(offer)

	data, _ := json.Marshal(offer)
	c.sendSignaling(SignalingMessage{
		Type:       "offer",
		SenderId:   c.selfId,
		ReceiverId: peerId,
		RoomId:     roomId,
		Data:       string(data),
	})
}

func (c *Client) handleOffer(msg SignalingMessage) {
	pc, err := c.newPeerConnection(msg.SenderId, msg.RoomId)
	if err != nil {
		return
	}

	p := &peerConn{pc: pc, id: msg.SenderId, client: c}
	c.mu.Lock()
	if _, ok := c.rooms[msg.RoomId]; !ok {
		c.rooms[msg.RoomId] = make(map[string]*peerConn)
	}
	c.rooms[msg.RoomId][msg.SenderId] = p
	c.mu.Unlock()

	pc.OnDataChannel(func(dc *webrtc.DataChannel) {
		if dc.Label() == DCLabel {
			c.setupDataChannel(p, dc)
		}
	})

	var offer webrtc.SessionDescription
	json.Unmarshal([]byte(msg.Data), &offer)
	pc.SetRemoteDescription(offer)

	answer, _ := pc.CreateAnswer(nil)
	pc.SetLocalDescription(answer)

	data, _ := json.Marshal(answer)
	c.sendSignaling(SignalingMessage{
		Type:       "answer",
		SenderId:   c.selfId,
		ReceiverId: msg.SenderId,
		RoomId:     msg.RoomId,
		Data:       string(data),
	})
}

func (c *Client) handleAnswer(msg SignalingMessage) {
	c.mu.RLock()
	room, ok := c.rooms[msg.RoomId]
	var p *peerConn
	if ok {
		p, ok = room[msg.SenderId]
	}
	c.mu.RUnlock()
	if !ok {
		return
	}

	var answer webrtc.SessionDescription
	json.Unmarshal([]byte(msg.Data), &answer)
	p.pc.SetRemoteDescription(answer)
}

func (c *Client) handleCandidate(msg SignalingMessage) {
	c.mu.RLock()
	room, ok := c.rooms[msg.RoomId]
	var p *peerConn
	if ok {
		p, ok = room[msg.SenderId]
	}
	c.mu.RUnlock()
	if !ok {
		return
	}

	var candidate webrtc.ICECandidateInit
	json.Unmarshal([]byte(msg.Data), &candidate)
	p.pc.AddICECandidate(candidate)
}

func (c *Client) newPeerConnection(peerId string, roomId string) (*webrtc.PeerConnection, error) {
	config := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{
			{URLs: []string{DefaultSTUNServer}},
		},
	}
	pc, err := webrtc.NewPeerConnection(config)
	if err != nil {
		return nil, err
	}

	pc.OnICECandidate(func(i *webrtc.ICECandidate) {
		if i == nil {
			return
		}
		data, _ := json.Marshal(i.ToJSON())
		c.sendSignaling(SignalingMessage{
			Type:       "candidate",
			SenderId:   c.selfId,
			ReceiverId: peerId,
			RoomId:     roomId,
			Data:       string(data),
		})
	})

	pc.OnConnectionStateChange(func(s webrtc.PeerConnectionState) {
		if s == webrtc.PeerConnectionStateDisconnected || s == webrtc.PeerConnectionStateFailed || s == webrtc.PeerConnectionStateClosed {
			c.mu.Lock()
			if room, ok := c.rooms[roomId]; ok {
				delete(room, peerId)
			}
			c.mu.Unlock()
		}
	})

	return pc, nil
}

func (c *Client) setupDataChannel(p *peerConn, dc *webrtc.DataChannel) {
	p.dc = dc
	dc.OnMessage(func(msg webrtc.DataChannelMessage) {
		c.onMessageReceived(msg.Data, p.id)
	})
}
