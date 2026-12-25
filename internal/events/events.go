package events

import (
	"sync"
	"time"
)

const (
	ClientCreated      = "client.created"
	ClientExpired      = "client.expired"
	ClientQuotaReached = "client.quota_reached"
	TrafficSpike       = "client.traffic_spike"
	NodeOffline        = "node.offline"
	NodeOnline         = "node.online"
	TunnelDown         = "tunnel.down"
	TunnelUp           = "tunnel.up"
	SecurityBan        = "security.ban"
	AdminLogin         = "admin.login"
	BackupResult       = "backup.result"
)

var AllTypes = []string{
	ClientCreated,
	ClientExpired,
	ClientQuotaReached,
	TrafficSpike,
	NodeOffline,
	NodeOnline,
	TunnelDown,
	TunnelUp,
	SecurityBan,
	AdminLogin,
	BackupResult,
}

func IsValidType(t string) bool {
	for _, v := range AllTypes {
		if v == t {
			return true
		}
	}
	return false
}

type Event struct {
	Type    string         `json:"event"`
	Key     string         `json:"key"`
	Title   string         `json:"title"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data"`
	At      time.Time      `json:"timestamp"`
}

type Bus struct {
	mu   sync.RWMutex
	subs []func(Event)
}

func NewBus() *Bus {
	return &Bus{}
}

func (b *Bus) Subscribe(fn func(Event)) {
	if b == nil || fn == nil {
		return
	}
	b.mu.Lock()
	b.subs = append(b.subs, fn)
	b.mu.Unlock()
}

func (b *Bus) Publish(e Event) {
	if b == nil {
		return
	}
	if e.At.IsZero() {
		e.At = time.Now().UTC()
	}
	if e.Data == nil {
		e.Data = map[string]any{}
	}
	b.mu.RLock()
	subs := make([]func(Event), len(b.subs))
	copy(subs, b.subs)
	b.mu.RUnlock()
	for _, fn := range subs {
		fn(e)
	}
}
