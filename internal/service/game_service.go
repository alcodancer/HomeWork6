// internal/service/game_service.go
package service

import (
	"chess/internal/model/board"
	"chess/internal/model/game"
	"chess/internal/model/player"
	"chess/internal/repository"
	"fmt"
	"math/rand"
	"time"
)

type GameService struct {
	repo       repository.Repository
	game       *game.Game
	board      *board.Board
	players    []*player.Player
	currentPlayer int
}

func NewGameService(repo repository.Repository) *GameService {
	return &GameService{
		repo:          repo,
		currentPlayer: 0,
	}
}

func (s *GameService) InitGame(boardSize int, player1, player2 *player.Player) {
	s.players = []*player.Player{player1, player2}
	s.game = game.NewGame(boardSize)
	s.board = board.SetupInitialBoard(boardSize)

	// Сохраняем в репозиторий
	s.repo.Save(player1)
	s.repo.Save(player2)
	s.repo.Save(s.game)
	s.repo.Save(s.board)

	s.currentPlayer = 0
}

func (s *GameService) MakeMove(fromRow, fromCol, toRow, toCol int) bool {
	if s.game.IsFinished() {
		fmt.Println("Игра уже завершена!")
		return false
	}

	// Проверяем, что ход принадлежит текущему игроку
	piece := s.board.GetPiece(fromRow, fromCol)
	if piece == nil {
		fmt.Println("Нет фигуры на указанной клетке!")
		return false
	}

	// Проверяем, что клетка назначения пуста
	if !s.board.IsEmpty(toRow, toCol) {
		fmt.Println("Клетка назначения занята!")
		return false
	}

	// Выполняем ход
	if !s.board.MovePiece(fromRow, fromCol, toRow, toCol) {
		return false
	}

	// Создаем запись о ходе
	move := game.NewMove(fromRow, fromCol, toRow, toCol, piece.(*game.Piece), s.currentPlayer+1)
	s.game.AddMove(move)

	// Сохраняем ход в репозиторий
	s.repo.Save(move)

	// Переключаем игрока
	s.currentPlayer = (s.currentPlayer + 1) % 2

	return true
}

func (s *GameService) MakeAutoMove(count int) {
	if s.game.IsFinished() {
		fmt.Println("Игра уже завершена!")
		return
	}

	s.game.SetAutoPlay(true)
	fmt.Printf("Автоход: будет выполнено %d ходов с задержкой 2-4 сек\n", count)

	for i := 0; i < count && !s.game.IsFinished(); i++ {
		time.Sleep(time.Duration(2000+rand.Intn(2000)) * time.Millisecond)

		// Ищем случайную фигуру текущего игрока
		var fromRow, fromCol, toRow, toCol int
		found := false

		// Пытаемся найти ход (для простоты ищем любую фигуру и двигаем в случайную пустую клетку)
		for attempts := 0; attempts < 100 && !found; attempts++ {
			fromRow = rand.Intn(s.board.GetSize())
			fromCol = rand.Intn(s.board.GetSize())

			piece := s.board.GetPiece(fromRow, fromCol)
			if piece == nil {
				continue
			}

			// Проверяем, что фигура принадлежит текущему игроку
			pieceColor := piece.(*game.Piece).GetColor()
			currentColor := game.White
			if s.currentPlayer == 1 {
				currentColor = game.Black
			}

			if pieceColor != currentColor {
				continue
			}

			// Ищем случайную пустую клетку
			for attempts2 := 0; attempts2 < 20; attempts2++ {
				toRow = rand.Intn(s.board.GetSize())
				toCol = rand.Intn(s.board.GetSize())

				if s.board.IsEmpty(toRow, toCol) {
					found = true
					break
				}
			}
		}

		if !found {
			fmt.Printf("Не найдено доступных ходов для игрока %d\n", s.currentPlayer+1)
			break
		}

		// Выполняем ход
		success := s.MakeMove(fromRow, fromCol, toRow, toCol)
		if success {
			// Сохраняем обновленную доску в репозиторий
			s.repo.Save(s.board)
			s.displayBoard()
		} else {
			i-- // Пробуем еще раз
		}
	}

	s.game.SetAutoPlay(false)
}

func (s *GameService) Surrender() {
	if s.game.IsFinished() {
		fmt.Println("Игра уже завершена!")
		return
	}

	winner := 2
	if s.currentPlayer == 0 {
		winner = 2
	} else {
		winner = 1
	}

	s.game.SetFinished(true)
	s.game.SetWinner(winner)
	s.game.SetAutoPlay(false)

	fmt.Printf("Игрок %d сдался! Победил игрок %d\n", s.currentPlayer+1, winner)
}

func (s *GameService) GetGame() *game.Game {
	return s.game
}

func (s *GameService) GetBoard() *board.Board {
	return s.board
}

func (s *GameService) GetCurrentPlayer() int {
	return s.currentPlayer
}

func (s *GameService) displayBoard() {
	// Очищаем экран и перемещаем курсор в начало
	fmt.Print("\033[H\033[2J")
	fmt.Println(s.board.String())
	fmt.Printf("\nХод игрока %d: %s\n", s.currentPlayer+1, s.players[s.currentPlayer].GetName())
	fmt.Println("Введите ход (например: A1 B2) или команду:")
	fmt.Println("  'сдался' - сдаться")
	fmt.Println("  'автоход N' - выполнить N случайных ходов")
}