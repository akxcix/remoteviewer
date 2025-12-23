package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"sync"

	"github.com/gorilla/websocket"
)

type Counter struct {
	Label string `json:"label"`
	Count int    `json:"count"`
	Order int    `json:"order"`
}

type CounterStore struct {
	mu        sync.RWMutex
	counters  map[string]*Counter
	nextOrder int
	clients   map[*websocket.Conn]bool
	clientMu  sync.Mutex
}

var store = &CounterStore{
	counters:  make(map[string]*Counter),
	nextOrder: 0,
	clients:   make(map[*websocket.Conn]bool),
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (s *CounterStore) GetAll() []Counter {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Counter, 0, len(s.counters))
	for _, c := range s.counters {
		result = append(result, *c)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Order < result[j].Order
	})
	return result
}

func (s *CounterStore) Increment(label string) Counter {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.counters[label]; !exists {
		s.counters[label] = &Counter{Label: label, Count: 0, Order: s.nextOrder}
		s.nextOrder++
	}
	s.counters[label].Count++
	return *s.counters[label]
}

func (s *CounterStore) Decrement(label string) Counter {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.counters[label]; !exists {
		s.counters[label] = &Counter{Label: label, Count: 0, Order: s.nextOrder}
		s.nextOrder++
	}
	s.counters[label].Count--
	return *s.counters[label]
}

func (s *CounterStore) Broadcast() {
	s.clientMu.Lock()
	defer s.clientMu.Unlock()

	counters := s.GetAll()
	data, _ := json.Marshal(counters)

	for client := range s.clients {
		err := client.WriteMessage(websocket.TextMessage, data)
		if err != nil {
			client.Close()
			delete(s.clients, client)
		}
	}
}

func (s *CounterStore) AddClient(conn *websocket.Conn) {
	s.clientMu.Lock()
	s.clients[conn] = true
	s.clientMu.Unlock()
}

func (s *CounterStore) RemoveClient(conn *websocket.Conn) {
	s.clientMu.Lock()
	delete(s.clients, conn)
	s.clientMu.Unlock()
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

func handleGetCounters(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(store.GetAll())
}

func handleIncrement(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Label string `json:"label"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Label == "" {
		http.Error(w, "Invalid request: label required", http.StatusBadRequest)
		return
	}

	counter := store.Increment(req.Label)
	store.Broadcast()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(counter)
}

func handleDecrement(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Label string `json:"label"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Label == "" {
		http.Error(w, "Invalid request: label required", http.StatusBadRequest)
		return
	}

	counter := store.Decrement(req.Label)
	store.Broadcast()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(counter)
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	store.AddClient(conn)
	defer store.RemoveClient(conn)

	// Send initial state
	counters := store.GetAll()
	data, _ := json.Marshal(counters)
	conn.WriteMessage(websocket.TextMessage, data)

	// Keep connection alive
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func main() {
	// API routes
	http.HandleFunc("/api/counters", corsMiddleware(handleGetCounters))
	http.HandleFunc("/api/increment", corsMiddleware(handleIncrement))
	http.HandleFunc("/api/decrement", corsMiddleware(handleDecrement))
	http.HandleFunc("/ws", handleWebSocket)

	// Serve static UI files
	fs := http.FileServer(http.Dir("../ui"))
	http.Handle("/", fs)

	log.Println("Server running on http://localhost:8080")
	log.Println("  → Controller: http://localhost:8080/controller.html")
	log.Println("  → Viewer: http://localhost:8080/viewer.html")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

