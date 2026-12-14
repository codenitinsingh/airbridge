package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/codenitinsingh/airbridge/src/core/api"
	"github.com/codenitinsingh/airbridge/src/core/clipboard"
	abcrypto "github.com/codenitinsingh/airbridge/src/core/crypto"
	"github.com/codenitinsingh/airbridge/src/core/discovery"
	"github.com/codenitinsingh/airbridge/src/core/transfer"
	"github.com/codenitinsingh/airbridge/src/core/tray"
)

func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}

func main() {
	deviceName := envOr("AIRBRIDGE_DEVICE_NAME", "Windows-PC")
	lanAddr := ":" + envOr("AIRBRIDGE_LAN_PORT", "47777")
	controlAddr := "127.0.0.1:" + envOr("AIRBRIDGE_CONTROL_PORT", "47778")
	secret := envOr("AIRBRIDGE_PAIRING_SECRET", "airbridge-local-dev-secret")

	home, _ := os.UserHomeDir()
	downloadDir := envOr("AIRBRIDGE_DOWNLOAD_DIR", filepath.Join(home, "Downloads", "AirBridge"))

	key, err := abcrypto.DeriveRoomKey(secret)
	if err != nil {
		log.Fatalf("key derivation failed: %v", err)
	}
	roomHash := abcrypto.RoomHashHex(secret)

	reg := discovery.NewRegistry()
	guard := &clipboard.Guard{}
	stop := make(chan struct{})

	srv := &api.Server{
		DeviceName: deviceName,
		Registry:   reg,
		OnSendText: func(text string) error {
			for _, peer := range reg.List() {
				if peer.Addr == "" || peer.Port == 0 {
					continue
				}
				conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", peer.Addr, peer.Port), 3*time.Second)
				if err != nil {
					continue
				}
				_ = transfer.WriteEncryptedFrame(conn, key, abcrypto.TypeClipText, []byte(text))
				_ = conn.Close()
			}
			return nil
		},
	}

	// 1. Start encrypted LAN TCP listener
	ln, err := net.Listen("tcp", lanAddr)
	if err != nil {
		log.Fatalf("lan listen failed: %v", err)
	}
	defer ln.Close()

	go func() {
		var pendingMeta *transfer.FileMeta
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				for {
					ftype, payload, err := transfer.ReadEncryptedFrame(c, key)
					if err != nil {
						return
					}
					switch ftype {
					case abcrypto.TypeClipText:
						txt := string(payload)
						guard.MarkApplied(txt)
						_ = clipboard.WriteText(txt)
						srv.AddEvent(api.SyncEvent{Direction: "inbound", Type: "clip_text", Preview: txt})
					case abcrypto.TypeFileMeta:
						var m transfer.FileMeta
						if json.Unmarshal(payload, &m) == nil {
							pendingMeta = &m
						}
					case abcrypto.TypeFileData:
						if pendingMeta != nil {
							if saved, err := transfer.SaveReceivedFile(downloadDir, *pendingMeta, payload); err == nil {
								srv.AddEvent(api.SyncEvent{Direction: "inbound", Type: "file", Preview: filepath.Base(saved)})
							}
							pendingMeta = nil
						}
					}
				}
			}(conn)
		}
	}()

	// 2. Start LAN multicast beacon & listener
	go discovery.StartBeacon(stop, discovery.PeerBeacon{
		DeviceName: deviceName,
		Platform:   "windows",
		Port:       47777,
		RoomHash:   roomHash,
	})
	go discovery.StartListener(stop, roomHash, reg)

	// 3. Start Win32 clipboard watcher
	go clipboard.Watch(stop, guard, func(txt string) {
		_ = srv.OnSendText(txt)
		srv.AddEvent(api.SyncEvent{Direction: "outbound", Type: "clip_text", Preview: txt})
	})

	// 4. Start loopback-only control API
	go func() {
		log.Printf("AirBridge control API listening on http://%s", controlAddr)
		if err := http.ListenAndServe(controlAddr, srv.Handler()); err != nil {
			log.Printf("control api stopped: %v", err)
		}
	}()

	// 5. Run native Win32 system tray
	tray.Run(stop, func() {
		log.Printf("AirBridge active | roomHash=%s... | peers=%d", roomHash[:12], len(reg.List()))
	})
}
