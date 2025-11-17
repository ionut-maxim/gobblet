package websocket

import (
	"fmt"
	"log"
	"sync"

	"github.com/ionut-maxim/gobblet/internal/game"
)

// ClientMessage represents a message from a client
type ClientMessage struct {
	Client  *Client
	Message game.Message
}

// Hub maintains the set of active clients and broadcasts messages
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Active games
	games map[string]*game.GameState

	// Game ID to clients mapping
	gameClients map[string]map[*Client]bool

	// Register requests from clients
	Register chan *Client

	// Unregister requests from clients
	Unregister chan *Client

	// Handle messages from clients
	HandleMessage chan *ClientMessage

	// Mutex for thread-safe operations
	mu sync.RWMutex

	// Waiting queue for players looking for a game
	waitingQueue []*Client
}

// NewHub creates a new Hub
func NewHub() *Hub {
	return &Hub{
		clients:       make(map[*Client]bool),
		games:         make(map[string]*game.GameState),
		gameClients:   make(map[string]map[*Client]bool),
		Register:      make(chan *Client),
		Unregister:    make(chan *Client),
		HandleMessage: make(chan *ClientMessage),
		waitingQueue:  make([]*Client, 0),
	}
}

// Run starts the hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.clients[client] = true
			log.Printf("Client connected: %s", client.ID)

		case client := <-h.Unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				h.removeFromWaitingQueue(client)
				h.handleClientDisconnect(client)
				log.Printf("Client disconnected: %s", client.ID)
			}

		case msg := <-h.HandleMessage:
			h.processMessage(msg)
		}
	}
}

// processMessage processes a message from a client
func (h *Hub) processMessage(cm *ClientMessage) {
	switch cm.Message.Type {
	case game.TypeJoinGame:
		h.handleJoinGame(cm.Client)
	case game.TypeMove:
		h.handleMove(cm.Client, cm.Message)
	default:
		cm.Client.sendError("Unknown message type")
	}
}

// handleJoinGame handles a client joining a game
func (h *Hub) handleJoinGame(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Check if there's someone waiting
	if len(h.waitingQueue) > 0 {
		// Match with waiting player
		opponent := h.waitingQueue[0]
		h.waitingQueue = h.waitingQueue[1:]

		// Create new game
		gameState := game.NewGame()
		gameState.PlayerOne = opponent.ID
		gameState.PlayerTwo = client.ID

		h.games[gameState.ID] = gameState

		// Set up game clients
		h.gameClients[gameState.ID] = make(map[*Client]bool)
		h.gameClients[gameState.ID][opponent] = true
		h.gameClients[gameState.ID][client] = true

		// Assign players
		opponent.gameID = gameState.ID
		opponent.player = game.PlayerOne
		client.gameID = gameState.ID
		client.player = game.PlayerTwo

		// Notify both players
		opponent.Send(game.Message{
			Type:   game.TypeGameState,
			GameID: gameState.ID,
			Player: game.PlayerOne,
			State:  gameState,
		})

		client.Send(game.Message{
			Type:   game.TypeGameState,
			GameID: gameState.ID,
			Player: game.PlayerTwo,
			State:  gameState,
		})

		log.Printf("Game created: %s (Player1: %s, Player2: %s)", gameState.ID, opponent.ID, client.ID)
	} else {
		// Add to waiting queue
		h.waitingQueue = append(h.waitingQueue, client)
		client.Send(game.Message{
			Type:    game.TypeJoinGame,
			Message: "Waiting for opponent...",
		})
		log.Printf("Client %s added to waiting queue", client.ID)
	}
}

// handleMove handles a move from a client
func (h *Hub) handleMove(client *Client, msg game.Message) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if client.gameID == "" {
		client.sendError("Not in a game")
		return
	}

	gameState, ok := h.games[client.gameID]
	if !ok {
		client.sendError("Game not found")
		return
	}

	if msg.Move == nil {
		client.sendError("No move provided")
		return
	}

	// Set the player making the move
	msg.Move.Player = client.player

	// Validate and make the move
	if err := gameState.MakeMove(*msg.Move); err != nil {
		client.sendError(fmt.Sprintf("Invalid move: %v", err))
		return
	}

	// Broadcast updated game state to both players
	h.broadcastGameState(client.gameID, gameState)

	// Check if game is over
	if gameState.Winner != nil {
		h.broadcastGameOver(client.gameID, gameState)
	}
}

// broadcastGameState sends the game state to all clients in a game
func (h *Hub) broadcastGameState(gameID string, state *game.GameState) {
	clients, ok := h.gameClients[gameID]
	if !ok {
		return
	}

	for client := range clients {
		client.Send(game.Message{
			Type:   game.TypeGameState,
			GameID: gameID,
			Player: client.player,
			State:  state,
		})
	}
}

// broadcastGameOver sends game over message to all clients in a game
func (h *Hub) broadcastGameOver(gameID string, state *game.GameState) {
	clients, ok := h.gameClients[gameID]
	if !ok {
		return
	}

	winner := "draw"
	if state.Winner != nil {
		winner = string(*state.Winner)
	}

	for client := range clients {
		client.Send(game.Message{
			Type:    game.TypeGameOver,
			GameID:  gameID,
			Message: fmt.Sprintf("Game over! Winner: %s", winner),
			State:   state,
		})
	}

	log.Printf("Game %s ended. Winner: %s", gameID, winner)
}

// handleClientDisconnect handles a client disconnecting from a game
func (h *Hub) handleClientDisconnect(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if client.gameID == "" {
		return
	}

	// Notify other player
	clients, ok := h.gameClients[client.gameID]
	if ok {
		for c := range clients {
			if c != client {
				c.Send(game.Message{
					Type:    TypeError,
					Message: "Opponent disconnected",
				})
			}
		}

		// Clean up game
		delete(h.gameClients, client.gameID)
		delete(h.games, client.gameID)
	}
}

// removeFromWaitingQueue removes a client from the waiting queue
func (h *Hub) removeFromWaitingQueue(client *Client) {
	for i, c := range h.waitingQueue {
		if c == client {
			h.waitingQueue = append(h.waitingQueue[:i], h.waitingQueue[i+1:]...)
			break
		}
	}
}

const TypeError = game.TypeError
