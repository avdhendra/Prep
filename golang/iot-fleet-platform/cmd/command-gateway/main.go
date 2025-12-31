package main

import (
	"log"
	"net/http"
	"sync"
	"github.com/gorilla/websocket"
	ck "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/example/iot-fleet-platform/internal/common/config"
)

var upgrader = websocket.Upgrader{}

type Hub struct {
	mu sync.RWMutex
	conns map[string]*websocket.Conn // deviceID -> conn
}

func NewHub() *Hub { return &Hub{conns: map[string]*websocket.Conn{}} }

func (h *Hub) Register(deviceID string, c *websocket.Conn) {
	h.mu.Lock(); defer h.mu.Unlock(); h.conns[deviceID] = c
}

func (h *Hub) Send(deviceID string, msg []byte) {
	h.mu.RLock(); defer h.mu.RUnlock()
	if c, ok := h.conns[deviceID]; ok { c.WriteMessage(websocket.TextMessage, msg) }
}

func main() {
	cfg := config.FromEnv()
	h := NewHub()

	// WS endpoint for devices
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("device_id")
		c, err := upgrader.Upgrade(w, r, nil); if err != nil { return }
		h.Register(id, c); log.Println("device connected", id)
	})

	// Kafka consumer for device.commands
	go func(){
		c, err := ck.NewConsumer(&ck.ConfigMap{"bootstrap.servers": cfg.KafkaBrokers, "group.id":"command-gateway","auto.offset.reset":"earliest"})
		if err != nil { log.Fatal(err) }
		defer c.Close()
		c.Subscribe("device.commands", nil)
		for {
			if ev := c.Poll(100); ev != nil {
				if m, ok := ev.(*ck.Message); ok {
					// Key = deviceID
					if m.Key != nil { h.Send(string(m.Key), m.Value) }
				}
			}
		}
	}()

	log.Println("command-gateway listening", cfg.WSAddr)
	log.Fatal(http.ListenAndServe(cfg.WSAddr, nil))
}
