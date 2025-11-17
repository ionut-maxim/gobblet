package game

import (
	"fmt"
	"time"
)

// PieceSize represents the size of a Gobblet piece
type PieceSize int

const (
	Small PieceSize = iota
	Medium
	Large
)

// Player represents a player in the game
type Player string

const (
	PlayerOne Player = "player1"
	PlayerTwo Player = "player2"
)

// Piece represents a Gobblet piece
type Piece struct {
	Owner Player
	Size  PieceSize
}

// Position represents a position on the board
type Position struct {
	Row int
	Col int
}

// Move represents a game move
type Move struct {
	From     *Position // nil if placing from reserve
	To       Position
	Size     PieceSize
	Player   Player
	MoveTime time.Time
}

// GameState represents the current state of the game
type GameState struct {
	ID          string
	Board       [4][4][]Piece // Stack of pieces at each position
	CurrentTurn Player
	Winner      *Player
	Moves       []Move
	PlayerOne   string // WebSocket connection ID
	PlayerTwo   string // WebSocket connection ID
	CreatedAt   time.Time
	// Reserve pieces for each player (count by size)
	PlayerOneReserve map[PieceSize]int
	PlayerTwoReserve map[PieceSize]int
}

// MessageType represents the type of WebSocket message
type MessageType string

const (
	TypeJoinGame    MessageType = "join_game"
	TypeGameState   MessageType = "game_state"
	TypeMove        MessageType = "move"
	TypeMoveResult  MessageType = "move_result"
	TypeGameOver    MessageType = "game_over"
	TypeError       MessageType = "error"
	TypePlayerJoined MessageType = "player_joined"
)

// Message represents a WebSocket message
type Message struct {
	Type    MessageType `json:"type"`
	GameID  string      `json:"game_id,omitempty"`
	Player  Player      `json:"player,omitempty"`
	Move    *Move       `json:"move,omitempty"`
	State   *GameState  `json:"state,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

// String methods for better debugging
func (p Player) String() string {
	return string(p)
}

func (s PieceSize) String() string {
	switch s {
	case Small:
		return "small"
	case Medium:
		return "medium"
	case Large:
		return "large"
	default:
		return "unknown"
	}
}

func (p Position) String() string {
	return fmt.Sprintf("(%d,%d)", p.Row, p.Col)
}
