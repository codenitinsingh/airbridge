package api

import (
	"encoding/json"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/codenitinsingh/airbridge/src/core/discovery"
)

const trayGlassUI = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>AirBridge Local Tray Companion</title>
<style>
body{margin:0;background:#080c14;color:#f8fafc;font-family:system-ui,-apple-system,sans-serif;padding:24px}
.wrap{max-width:720px;margin:0 auto}
.glass{background:rgba(17,24,39,.78);border:1px solid rgba(255,255,255,.12);border-radius:16px;padding:18px;margin-bottom:14px}
.pill{display:inline-block;padding:4px 10px;border-radius:99px;background:rgba(56,189,248,.14);border:1px solid rgba(56,189,248,.35);color:#38bdf8;font-size:12px}
.ipbox{display:flex;align-items:center;justify-content:space-between;gap:12px;margin-top:12px;padding:12px 14px;border-radius:12px;background:#090d16;border:1px solid rgba(56,189,248,.28)}
.ipval{font-family:ui-monospace,Consolas,monospace;font-size:18px;font-weight:700;color:#22c55e}
input,button{font:inherit;border-radius:10px;padding:10px 14px;border:1px solid rgba(255,255,255,.14);background:#0b111e;color:#f8fafc}
button{background:#38bdf8;color:#080c14;font-weight:600;cursor:pointer;border:none}
.row{display:flex;gap:8px;margin-top:10px}.row input{flex:1}
.ev{padding:8px 0;border-bottom:1px solid rgba(255,255,255,.07);font-size:13px}
</style></head><body><div class="wrap">
<div class="glass"><span class="pill">100% Local LAN (0.0.0.0:47777) + BLE • Zero Cloud</span>
<h1 style="margin:10px 0 4px;font-size:22px">AirBridge Tray Companion</h1>
<div id="meta" style="color:#94a3b8;font-size:13px">Loading daemon metrics...</div>
<div class="ipbox"><div><div style="font-size:11px;color:#94a3b8">WINDOWS LAN IPv4 ADDRESS (AUTO-DISCOVERED BY ANDROID)</div><div id="lanip" class="ipval">Detecting...</div></div><button onclick="copyIP()">Copy IP</button></div></div>
<div class="glass"><strong>Quick Push to Paired LAN Peers</strong>
<div class="row"><input id="txt" placeholder="Type or paste text to beam over LAN..."><button onclick="push()">Send</button></div></div>
<div class="glass"><strong>Recent LAN Transfers</strong><div id="hist" style="margin-top:8px"></div></div>
</div><script>
let currentIP='';
async function refresh(){
 const h=await (await fetch('/health')).json();
 currentIP=(h.lan_ips&&h.lan_ips[0])||'No active Wi-Fi IP';
 document.getElementById('lanip').textContent=currentIP+' : '+(h.lan_port||47777);
 document.getElementById('meta').textContent='Device: '+h.device+' | Daemon Heap: '+h.ram_kb+' KB | Active LAN Peers: '+h.peers;
 const ev=await (await fetch('/api/history')).json();
 document.getElementById('hist').innerHTML=(ev.events||[]).map(e=>'<div class="ev">['+e.direction+'] '+e.type+': '+e.preview.replace(/</g,'&lt;')+'</div>').join('')||'<div class="ev">No events yet.</div>';
}
function copyIP(){ if(currentIP) navigator.clipboard.writeText(currentIP); }
async function push(){
 const el=document.getElementById('txt'); if(!el.value)return;
 await fetch('/api/clipboard',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({text:el.value})});
 el.value=''; refresh();
}
refresh(); setInterval(refresh,3000);
</script></body></html>`

type SyncEvent struct {
	Timestamp string `json:"timestamp"`
	Direction string `json:"direction"`
	Type      string `json:"type"`
	Preview   string `json:"preview"`
}

type Server struct {
	DeviceName string
	LANPort    int
	Registry   *discovery.Registry
	OnSendText func(string) error

	mu      sync.RWMutex
	history []SyncEvent
}

func (s *Server) AddEvent(ev SyncEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ev.Timestamp == "" {
		ev.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	s.history = append([]SyncEvent{ev}, s.history...)
	if len(s.history) > 50 {
		s.history = s.history[:50]
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(trayGlassUI))
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		port := s.LANPort
		if port == 0 {
			port = 47777
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status":   "ok",
			"device":   s.DeviceName,
			"ram_kb":   m.Alloc / 1024,
			"peers":    len(s.Registry.List()),
			"lan_ips":  discovery.LocalIPv4s(),
			"lan_port": port,
		})
	})

	mux.HandleFunc("/api/peers", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"peers": s.Registry.List()})
	})

	mux.HandleFunc("/api/history", func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		defer s.mu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]any{"events": s.history})
	})

	mux.HandleFunc("/api/clipboard", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil || req.Text == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "valid non-empty text required"})
			return
		}
		if s.OnSendText != nil {
			if err := s.OnSendText(req.Text); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
		}
		s.AddEvent(SyncEvent{Direction: "outbound", Type: "clip_text", Preview: truncate(req.Text, 80)})
		writeJSON(w, http.StatusOK, map[string]string{"status": "sent"})
	})

	return mux
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
