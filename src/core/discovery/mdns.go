package discovery

import (
	"encoding/json"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	MulticastAddr  = "239.255.77.77:47776"
	BroadcastPort  = 47776
	BLEServiceUUID = "7A6F0001-9B1E-4C2D-8A11-414952425249"
	RFCOMMSPP      = "00001101-0000-1000-8000-00805F9B34FB"
)

type PeerBeacon struct {
	Type       string `json:"type,omitempty"`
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

// LocalIPv4s returns active non-loopback, non-link-local IPv4 addresses on this machine.
func LocalIPv4s() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var preferred, fallback []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		nameLower := strings.ToLower(iface.Name)
		isVirtual := strings.Contains(nameLower, "vethernet") ||
			strings.Contains(nameLower, "wsl") ||
			strings.Contains(nameLower, "docker") ||
			strings.Contains(nameLower, "vmware") ||
			strings.Contains(nameLower, "virtualbox")
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			if isVirtual {
				fallback = append(fallback, ip4.String())
			} else {
				preferred = append(preferred, ip4.String())
			}
		}
	}
	return append(preferred, fallback...)
}

func broadcastTargets() []string {
	targets := []string{MulticastAddr, "255.255.255.255:47776"}
	ifaces, err := net.Interfaces()
	if err != nil {
		return targets
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagBroadcast == 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			mask := ipNet.Mask
			if ip4 == nil || len(mask) != 4 || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			bcast := make(net.IP, 4)
			for i := 0; i < 4; i++ {
				bcast[i] = ip4[i] | ^mask[i]
			}
			targets = append(targets, bcast.String()+":47776")
		}
	}
	return targets
}

// StartBeacon broadcasts this device's presence on LAN multicast + subnet UDP broadcasts every 3 seconds.
func StartBeacon(stop <-chan struct{}, self PeerBeacon) {
	conn, err := net.ListenPacket("udp4", ":0")
	if err != nil {
		return
	}
	defer conn.Close()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	send := func() {
		self.Type = "beacon"
		self.LastSeen = time.Now().Unix()
		ips := LocalIPv4s()
		if len(ips) > 0 {
			self.Addr = ips[0]
		}
		payload, err := json.Marshal(self)
		if err != nil {
			return
		}
		for _, t := range broadcastTargets() {
			if dst, err := net.ResolveUDPAddr("udp4", t); err == nil {
				_, _ = conn.WriteTo(payload, dst)
			}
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

// StartListener listens on UDP :47776 for peer beacons and active DISCOVER probes from Android.
func StartListener(stop <-chan struct{}, self PeerBeacon, reg *Registry) {
	conn, err := net.ListenPacket("udp4", "0.0.0.0:47776")
	if err != nil {
		return
	}
	defer conn.Close()

	// Also join multicast group best-effort
	if maddr, err := net.ResolveUDPAddr("udp4", MulticastAddr); err == nil {
		if mconn, err := net.ListenMulticastUDP("udp4", nil, maddr); err == nil {
			defer mconn.Close()
			go readDiscoveryLoop(stop, mconn, self, reg)
		}
	}

	readDiscoveryLoop(stop, conn, self, reg)
}

func readDiscoveryLoop(stop <-chan struct{}, conn net.PacketConn, self PeerBeacon, reg *Registry) {
	buf := make([]byte, 2048)
	for {
		select {
		case <-stop:
			return
		default:
			_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
			n, src, err := conn.ReadFrom(buf)
			if err != nil {
				continue
			}
			var b PeerBeacon
			if err := json.Unmarshal(buf[:n], &b); err != nil || b.RoomHash != self.RoomHash {
				continue
			}
			udpSrc, ok := src.(*net.UDPAddr)
			if !ok {
				continue
			}
			if b.Type == "discover" {
				reply := self
				reply.Type = "beacon"
				reply.LastSeen = time.Now().Unix()
				if ips := LocalIPv4s(); len(ips) > 0 {
					reply.Addr = ips[0]
				}
				if payload, err := json.Marshal(reply); err == nil {
					_, _ = conn.WriteTo(payload, udpSrc)
				}
			}
			if b.DeviceName != "" && b.DeviceName != self.DeviceName {
				b.Addr = udpSrc.IP.String()
				reg.Upsert(b)
			}
		}
	}
}
