package game

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// NewGame creates a new Gobblet game
func NewGame() *GameState {
	game := &GameState{
		ID:          uuid.New().String(),
		CurrentTurn: PlayerOne,
		CreatedAt:   time.Now(),
		Moves:       make([]Move, 0),
		PlayerOneReserve: map[PieceSize]int{
			Small:  4,
			Medium: 4,
			Large:  4,
		},
		PlayerTwoReserve: map[PieceSize]int{
			Small:  4,
			Medium: 4,
			Large:  4,
		},
	}

	// Initialize empty board (each position is a stack)
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			game.Board[i][j] = make([]Piece, 0)
		}
	}

	return game
}

// MakeMove attempts to make a move and returns an error if invalid
func (g *GameState) MakeMove(move Move) error {
	// Check if game is over
	if g.Winner != nil {
		return fmt.Errorf("game is already over")
	}

	// Check if it's the player's turn
	if move.Player != g.CurrentTurn {
		return fmt.Errorf("not your turn")
	}

	// Validate the move
	if err := g.validateMove(move); err != nil {
		return err
	}

	// Remove piece from source
	if move.From != nil {
		// Moving a piece already on the board
		stack := g.Board[move.From.Row][move.From.Col]
		if len(stack) == 0 {
			return fmt.Errorf("no piece at source position")
		}
		// Remove the top piece
		g.Board[move.From.Row][move.From.Col] = stack[:len(stack)-1]
	} else {
		// Placing from reserve
		if move.Player == PlayerOne {
			g.PlayerOneReserve[move.Size]--
		} else {
			g.PlayerTwoReserve[move.Size]--
		}
	}

	// Place piece at destination
	piece := Piece{
		Owner: move.Player,
		Size:  move.Size,
	}
	g.Board[move.To.Row][move.To.Col] = append(g.Board[move.To.Row][move.To.Col], piece)

	// Record the move
	move.MoveTime = time.Now()
	g.Moves = append(g.Moves, move)

	// Check for winner
	if winner := g.checkWinner(); winner != nil {
		g.Winner = winner
	}

	// Switch turn
	if g.CurrentTurn == PlayerOne {
		g.CurrentTurn = PlayerTwo
	} else {
		g.CurrentTurn = PlayerOne
	}

	return nil
}

// validateMove checks if a move is valid
func (g *GameState) validateMove(move Move) error {
	// Check board bounds
	if move.To.Row < 0 || move.To.Row >= 4 || move.To.Col < 0 || move.To.Col >= 4 {
		return fmt.Errorf("destination out of bounds")
	}

	if move.From != nil {
		// Moving from board
		if move.From.Row < 0 || move.From.Row >= 4 || move.From.Col < 0 || move.From.Col >= 4 {
			return fmt.Errorf("source out of bounds")
		}

		stack := g.Board[move.From.Row][move.From.Col]
		if len(stack) == 0 {
			return fmt.Errorf("no piece at source position")
		}

		topPiece := stack[len(stack)-1]
		if topPiece.Owner != move.Player {
			return fmt.Errorf("cannot move opponent's piece")
		}

		if topPiece.Size != move.Size {
			return fmt.Errorf("piece size mismatch")
		}
	} else {
		// Placing from reserve
		reserve := g.PlayerOneReserve
		if move.Player == PlayerTwo {
			reserve = g.PlayerTwoReserve
		}

		if reserve[move.Size] <= 0 {
			return fmt.Errorf("no pieces of this size in reserve")
		}
	}

	// Check if destination can be covered (must be smaller or empty)
	destStack := g.Board[move.To.Row][move.To.Col]
	if len(destStack) > 0 {
		topPiece := destStack[len(destStack)-1]
		if topPiece.Size >= move.Size {
			return fmt.Errorf("cannot place on equal or larger piece")
		}
	}

	return nil
}

// checkWinner checks if there's a winner
func (g *GameState) checkWinner() *Player {
	// Check rows, columns, and diagonals for 4 in a row
	// Only the top piece of each stack counts

	// Helper to get top piece owner at position
	getTopOwner := func(row, col int) *Player {
		stack := g.Board[row][col]
		if len(stack) == 0 {
			return nil
		}
		return &stack[len(stack)-1].Owner
	}

	// Check rows
	for row := 0; row < 4; row++ {
		first := getTopOwner(row, 0)
		if first == nil {
			continue
		}
		allSame := true
		for col := 1; col < 4; col++ {
			owner := getTopOwner(row, col)
			if owner == nil || *owner != *first {
				allSame = false
				break
			}
		}
		if allSame {
			return first
		}
	}

	// Check columns
	for col := 0; col < 4; col++ {
		first := getTopOwner(0, col)
		if first == nil {
			continue
		}
		allSame := true
		for row := 1; row < 4; row++ {
			owner := getTopOwner(row, col)
			if owner == nil || *owner != *first {
				allSame = false
				break
			}
		}
		if allSame {
			return first
		}
	}

	// Check diagonal (top-left to bottom-right)
	first := getTopOwner(0, 0)
	if first != nil {
		allSame := true
		for i := 1; i < 4; i++ {
			owner := getTopOwner(i, i)
			if owner == nil || *owner != *first {
				allSame = false
				break
			}
		}
		if allSame {
			return first
		}
	}

	// Check diagonal (top-right to bottom-left)
	first = getTopOwner(0, 3)
	if first != nil {
		allSame := true
		for i := 1; i < 4; i++ {
			owner := getTopOwner(i, 3-i)
			if owner == nil || *owner != *first {
				allSame = false
				break
			}
		}
		if allSame {
			return first
		}
	}

	return nil
}

// GetAvailablePieces returns the available pieces for a player
func (g *GameState) GetAvailablePieces(player Player) map[PieceSize]int {
	if player == PlayerOne {
		return g.PlayerOneReserve
	}
	return g.PlayerTwoReserve
}

// GetTopPiece returns the top piece at a position, or nil if empty
func (g *GameState) GetTopPiece(pos Position) *Piece {
	if pos.Row < 0 || pos.Row >= 4 || pos.Col < 0 || pos.Col >= 4 {
		return nil
	}
	stack := g.Board[pos.Row][pos.Col]
	if len(stack) == 0 {
		return nil
	}
	return &stack[len(stack)-1]
}

// CanPlayerMove checks if a player can make any move
func (g *GameState) CanPlayerMove(player Player) bool {
	// Check if player has any pieces in reserve
	reserve := g.GetAvailablePieces(player)
	for _, count := range reserve {
		if count > 0 {
			return true
		}
	}

	// Check if player has any pieces on the board they can move
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			stack := g.Board[row][col]
			if len(stack) > 0 && stack[len(stack)-1].Owner == player {
				return true
			}
		}
	}

	return false
}
