package peersub

import (
	"errors"
	"time"
)

const (
	DefaultSignalingURL = "wss://rtc.tik-choco.com/signaling"
	DefaultSTUNServer   = "stun:stun.l.google.com:19302"
	DCLabel             = "peersub"
	CacheExpiry         = 5 * time.Minute
	CleanupInterval     = 1 * time.Minute
	MaxHops             = 10
)

var (
	ErrSignalingClosed = errors.New("signaling connection closed")
)
