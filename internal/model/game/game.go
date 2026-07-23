// internal/model/game/game.go
package game

import "fmt"

type Game struct {
	size         int
	currentTurn  int
	moves        []Move
	isFinished   bool
	winner       int // 0 - никто, 1 - игрок 1, 2 - игрок 2
	isAutoPlay   bool
	autoMoveChan chan Move
}

func NewGame(size int) *Game {
	return &Game{
		size:         size,
		currentTurn:  0,
		moves:        make([]Move, 0),
		isFinished:   false,
		winner:       0,
		isAutoPlay:   false,
		autoMoveChan: make(chan Move, 100),
	}
}

func (g *Game) GetSize() int {
	return g.size
}

func (g *Game) SetSize(size int) {
	if size >= 4 && size <= 20 {
		g.size = size
	}
}

func (g *Game) GetCurrentTurn() int {
	return g.currentTurn
}

func (g *Game) AddMove(move Move) {
	g.moves = append(g.moves, move)
	g.currentTurn++
}

func (g *Game) GetMoves() []Move {
	return g.moves
}

func (g *Game) IsFinished() bool {
	return g.isFinished
}

func (g *Game) SetFinished(finished bool) {
	g.isFinished = finished
}

func (g *Game) GetWinner() int {
	return g.winner
}

func (g *Game) SetWinner(winner int) {
	g.winner = winner
}

func (g *Game) IsAutoPlay() bool {
	return g.isAutoPlay
}

func (g *Game) SetAutoPlay(autoPlay bool) {
	g.isAutoPlay = autoPlay
}

func (g *Game) GetAutoMoveChan() chan Move {
	return g.autoMoveChan
}

func (g *Game) String() string {
	return fmt.Sprintf("Game(size=%d, moves=%d, finished=%v)", g.size, len(g.moves), g.isFinished)
}