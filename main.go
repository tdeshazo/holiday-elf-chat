package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"
)

//go:embed web/* web/**/*
var embedded embed.FS

type Event struct {
	ID   int
	Type string
	Data string
}

type Hub struct {
	register   chan chan Event
	unregister chan chan Event
	broadcast  chan Event
	clients    map[chan Event]struct{}
	nextID     int
}

func NewHub() *Hub {
	h := &Hub{
		register:   make(chan chan Event),
		unregister: make(chan chan Event),
		broadcast:  make(chan Event, 64),
		clients:    make(map[chan Event]struct{}),
	}
	go h.run()
	return h
}

func (h *Hub) run() {
	for {
		select {
		case ch := <-h.register:
			h.clients[ch] = struct{}{}

		case ch := <-h.unregister:
			if _, ok := h.clients[ch]; ok {
				delete(h.clients, ch)
				close(ch)
			}

		case ev := <-h.broadcast:
			h.nextID++
			ev.ID = h.nextID

			for ch := range h.clients {
				select {
				case ch <- ev:
				default:
				}
			}
		}
	}
}

func (h *Hub) Broadcast(eventType, data string) {
	h.broadcast <- Event{Type: eventType, Data: data}
}

func main() {
	hub := NewHub()
	mux := http.NewServeMux()

	// Serve static assets
	staticSub, err := fs.Sub(embedded, "web/static")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))

	// Pages
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		serveEmbedded(w, "web/pages/receiver.html", "text/html; charset=utf-8")
	})
	mux.HandleFunc("/send", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			serveEmbedded(w, "web/pages/sender.html", "text/html; charset=utf-8")
		case http.MethodPost:
			sendHandler(hub, w, r)
		default:
			http.Error(w, "GET or POST only", http.StatusMethodNotAllowed)
		}
	})

	// SSE stream
	mux.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		sseHandler(hub, w, r)
	})

	addr := ":8080"
	log.Printf("listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func serveEmbedded(w http.ResponseWriter, path, contentType string) {
	b, err := embedded.ReadFile(path)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", contentType)
	_, _ = w.Write(b)
}

func sseHandler(hub *Hub, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	clientCh := make(chan Event, 16)
	hub.register <- clientCh
	defer func() { hub.unregister <- clientCh }()

	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return

		case <-heartbeat.C:
			fmt.Fprint(w, ": keep-alive\n\n")
			flusher.Flush()

		case ev, ok := <-clientCh:
			if !ok {
				return
			}
			writeSSE(w, ev)
			flusher.Flush()

		}
	}
}

func writeSSE(w io.Writer, ev Event) {
	fmt.Fprintf(w, "id: %d\n", ev.ID)
	if ev.Type != "" {
		fmt.Fprintf(w, "event: %s\n", ev.Type)
	}
	for _, line := range strings.Split(ev.Data, "\n") {
		fmt.Fprintf(w, "data: %s\n", line)
	}
	fmt.Fprint(w, "\n")
}

func sendHandler(hub *Hub, w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	defer r.Body.Close()

	text := ""
	ct := r.Header.Get("Content-Type")

	if strings.HasPrefix(ct, "application/json") {
		var payload struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		text = payload.Text
	} else {
		_ = r.ParseForm()
		text = r.FormValue("text")
		if text == "" {
			b, _ := io.ReadAll(r.Body)
			text = string(b)
		}
	}

	text = strings.TrimSpace(text)
	if text == "" {
		http.Error(w, "empty text", http.StatusBadRequest)
		return
	}

	hub.Broadcast("message", text)
	w.WriteHeader(http.StatusNoContent)
}
