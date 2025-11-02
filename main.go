package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Define the structure for a signaling message
type SignalingMessage struct {
	Type     string      `json:"type"` // "offer", "answer", "ice-candidate", "join"
	Data     interface{} `json:"data"` // SDP or ICE Candidate payload
	TargetID string      `json:"targetId,omitempty"`
}

// Global state to store active WebSocket connections
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // Allow all origins for simplicity
}

// Store connections by room and user ID
var rooms = make(map[string]map[string]*websocket.Conn)
var roomsMutex sync.RWMutex

func main() {
	// WebSocket endpoint for signaling
	http.HandleFunc("/ws", wsHandler)
	
	// Optional: Serve the HTML client for testing
    http.Handle("/", http.FileServer(http.Dir(".")))

	// Start the server
	log.Println("Signaling server listening on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade failed:", err)
		return
	}
	defer conn.Close()

	// Parse room ID and user ID from URL query parameters (e.g., /ws?roomId=myRoom&userId=UserA)
	params := r.URL.Query()
	roomId := params.Get("roomId")
	userId := params.Get("userId")

	if roomId == "" || userId == "" {
		log.Println("Missing roomId or userId")
		return
	}

	log.Printf("User %s joined room %s\n", userId, roomId)

	// Add the new user to the room map
	roomsMutex.Lock()
	if rooms[roomId] == nil {
		rooms[roomId] = make(map[string]*websocket.Conn)
	}
	rooms[roomId][userId] = conn
	roomsMutex.Unlock()
	
	// Message loop
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Println("Read error:", err)
			break // Exit the loop on error (e.g., client disconnect)
		}

		// Unmarshal the incoming message
		var msg SignalingMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Println("JSON unmarshal error:", err)
			continue
		}

		// Relay the message to all other peers in the room
		roomsMutex.RLock()
		room := rooms[roomId]
		roomsMutex.RUnlock()

		if room != nil {
			// Find the recipient if targetId is set, otherwise broadcast (though we expect targetId)
			if msg.TargetID != "" {
				if targetConn, ok := room[msg.TargetID]; ok {
					if targetConn != conn {
						// Send message to the specific target
						if err := targetConn.WriteMessage(websocket.TextMessage, message); err != nil {
							log.Println("Write error to target:", err)
						}
					}
				}
			} else {
				// Safety broadcast (less efficient, but handles missed targetId)
				for id, c := range room {
					if id != userId { 
						if err := c.WriteMessage(websocket.TextMessage, message); err != nil {
							log.Println("Broadcast write error:", err)
						}
					}
				}
			}
		}
	}

	// Clean up on disconnect
	roomsMutex.Lock()
	if rooms[roomId] != nil {
		delete(rooms[roomId], userId)
		if len(rooms[roomId]) == 0 {
			delete(rooms, roomId)
		}
	}
	roomsMutex.Unlock()
	log.Printf("User %s left room %s\n", userId, roomId)
}