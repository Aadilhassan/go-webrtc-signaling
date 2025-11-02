# ⚙️ Go Signaling Server (WebRTC Backend)
This component is a high-performance, concurrent backend service written in Go (Golang). Its sole purpose is to handle the signaling required for WebRTC peers to establish a direct connection.

Once the connection is established, all heavy media (audio/video/screen share) and data channel traffic (chat/activity) flows directly between the clients (peer-to-peer), bypassing this server completely.

## 🚀 Technologies Used
| Technology       | Role                                   | Libraries                          |
|------------------|----------------------------------------|------------------------------------|
| Language         | Go (Golang)                            | N/A                                |
| Real-time Comms  | WebSockets (Signaling Transport)      | github.com/gorilla/websocket      |
| WebRTC Structure | SDP/ICE Handling (Data Structures)   | github.com/pion/webrtc/v3         |
| Concurrency      | Goroutines                            | Native Go                          |

Export to Sheets

## 🛠️ Server Functionality
The Go server performs two critical functions:

1. WebSocket Connection Management
Endpoint: /ws?roomId={ID}&userId={ID}

It upgrades incoming HTTP requests to persistent WebSocket connections.

It maintains a map of all active connections, indexed by roomId and userId.

2. Message Relay
It acts as a simple, high-speed message relay for WebRTC signaling data.

Offer/Answer (SDP): Relays the initial session negotiation data between the two identified peers.

ICE Candidates: Relays network information to help the peers discover the best path for a direct connection.

Targeted Delivery: Messages are delivered specifically to the targetId defined in the message payload, ensuring efficient, non-broadcast delivery.

## 🏃 Getting Started (Go Backend)
To run the signaling server independently:

Clone the Repository and navigate to the backend directory containing main.go.

Initialize the Go module and download dependencies (if not already done):

Bash

go mod tidy
Run the Server:

Bash

go run main.go
The server will start listening on port 8080.

Note: For deployment, compile the server into a single static binary for maximum efficiency: go build main.go

🧩 Go Code Structure (main.go)
The core logic revolves around the wsHandler function:

Go

func wsHandler(w http.ResponseWriter, r *http.Request) {
    // 1. Upgrade HTTP to WebSocket
    conn, _ := upgrader.Upgrade(w, r, nil)
    
    // 2. Extract roomId and userId
    // ...
    
    // 3. Add connection to the global 'rooms' map
    // ...
    
    // 4. Start the Message Loop
    for {
        _, message, err := conn.ReadMessage()
        // ... handle errors ...
        
        // 5. Unmarshal the SignalingMessage
        // ...
        
        // 6. Relay the message to the TargetID in the same room
        // ...
    }
    
    // 7. Cleanup on client disconnect
    // ...
}