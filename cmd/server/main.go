package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	ws "github.com/ionut-maxim/gobblet/internal/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

func main() {
	hub := ws.NewHub()
	go hub.Run()

	// Serve static files
	fs := http.FileServer(http.Dir("web"))
	http.Handle("/", fs)

	// WebSocket endpoint
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serveWs(hub, w, r)
	})

	log.Println("Server starting on :8080")
	log.Println("Open http://localhost:8080 in your browser")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}

func serveWs(hub *ws.Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := ws.NewClient(conn, hub)
	hub.Register <- client

	// Start client pumps
	client.Run()
}
