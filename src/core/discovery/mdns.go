package discovery

import (
	"encoding/json"
	"net"
	"sync"
	"time"
)

const (
	MulticastAddr  = "239.255.77.77:47776" // Lightweight LAN discovery beacon
	BLEServiceUUID = "7A6F0001-9B1E-4C2D-8A11-414952425249"
	RFCOMMSPP      = "00001101-0000-1000-8000-00805F9B34FB"
)

type PeerBeacon struct {
	DeviceName string `json:"device_name"`
	Platform   string `json:"platform"`
	Port       int    `json:"port"`
	RoomHash   string `json:"room_hash"`
	Addr       string `json:"addr,omitempty"`
	LastSeen   int64  `json:"last_seen"`
}

type Registry struct {
	mu    sync.RWMutex
	peers map[string]PeerBeacon
}

func NewRegistry() *Registry {
	return &Registry{peers: make(map[string]PeerBeacon)}
}

func (r *Registry) Upsert(p PeerBeacon) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p.LastSeen = time.Now().Unix()
	r.peers[p.DeviceName+"@"+p.Addr] = p
}

func (r *Registry) List() []PeerBeacon {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]PeerBeacon, 0, len(r.peers))
	cutoff := time.Now().Add(-30 * time.Second).Unix()
	for _, p := range r.peers {
		if p.LastSeen >= cutoff {
			out = append(out, p)
		}
	}
	return out
}

// StartBeacon broadcasts this device's presence on the local LAN every 4 seconds.
func StartBeacon(stop <-chan struct{}, self PeerBeacon) {
	addr, err := net.ResolveUDPAddr("udp4", MulticastAddr)
	if err != nil {
		return
	}
	conn, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		return
	}
	defer conn.Close()

	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()

	send := func() {
		self.LastSeen = time.Now().Unix()
		if payload, err := json.Marshal(self); err == nil {
			_, _ = conn.Write(payload)
		}
	}
	send()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			send()
		}
	}
}

// StartListener listens for peer LAN discovery beacons matching roomHash.
func StartListener(stop <-chan struct{}, roomHash string, reg *Registry) {
	addr, err := net.ResolveUDPAddr("udp4", MulticastAddr)
	if err != nil {
		return
	}
	conn, err := net.ListenMulticastUDP("udp4", nil, addr)
	if err != nil {
		return
	}
	defer conn.Close()

	buf := make([]byte, 2048)
	for {
		select {
		case <-stop:
			return
		default:
			_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			n, src, err := conn.ReadFromUDP(buf)
			if err != nil {
				continue
			}
			var b PeerBeacon
			if err := json.Unmarshal(buf[:n], &b); err == nil && b.RoomHash == roomHash {
				b.Addr = src.IP.String()
				reg.Upsert(b)
			}
		}
	}
}
