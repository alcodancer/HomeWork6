// internal/repository/repository.go
package repository

import (
	"chess/internal/model/board"
	"chess/internal/model/game"
	"chess/internal/model/player"
	"fmt"
	"sync"
)

var (
	players   []*player.Player
	games     []*game.Game
	moves     []game.Move
	boards    []*board.Board
	mu        sync.RWMutex
)

func init() {
	players = make([]*player.Player, 0)
	games = make([]*game.Game, 0)
	moves = make([]game.Move, 0)
	boards = make([]*board.Board, 0)
}

// Entity интерфейс для всех сущностей
type Entity interface {
	GetID() int
}

// Repository интерфейс для работы с хранилищем
type Repository interface {
	Save(entity interface{})
	GetPlayers() []*player.Player
	GetGames() []*game.Game
	GetMoves() []game.Move
	GetBoards() []*board.Board
	ClearAll()
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

func (r *repository) Save(entity interface{}) {
	mu.Lock()
	defer mu.Unlock()

	switch v := entity.(type) {
	case *player.Player:
		players = append(players, v)
		fmt.Printf("[Repository] Сохранен игрок: %s\n", v.GetName())
	case *game.Game:
		games = append(games, v)
		fmt.Printf("[Repository] Сохранена игра: %s\n", v.String())
	case game.Move:
		moves = append(moves, v)
		fmt.Printf("[Repository] Сохранен ход: %s\n", v.String())
	case *board.Board:
		boards = append(boards, v)
		fmt.Printf("[Repository] Сохранена доска размером %dx%d\n", v.GetSize(), v.GetSize())
	default:
		fmt.Printf("[Repository] Неизвестный тип: %T\n", v)
	}
}

func (r *repository) GetPlayers() []*player.Player {
	mu.RLock()
	defer mu.RUnlock()
	return players
}

func (r *repository) GetGames() []*game.Game {
	mu.RLock()
	defer mu.RUnlock()
	return games
}

func (r *repository) GetMoves() []game.Move {
	mu.RLock()
	defer mu.RUnlock()
	return moves
}

func (r *repository) GetBoards() []*board.Board {
	mu.RLock()
	defer mu.RUnlock()
	return boards
}

func (r *repository) ClearAll() {
	mu.Lock()
	defer mu.Unlock()
	players = make([]*player.Player, 0)
	games = make([]*game.Game, 0)
	moves = make([]game.Move, 0)
	boards = make([]*board.Board, 0)
}