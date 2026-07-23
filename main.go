// main.go
package main

import (
	"chess/internal/model/player"
	"chess/internal/repository"
	"chess/internal/service"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	// Создаем репозиторий
	repo := repository.NewRepository()

	// Создаем сервис
	gameService := service.NewGameService(repo)

	// Запрашиваем имена игроков
	player1 := askPlayerName("первого", 1)
	player2 := askPlayerName("второго", 2)

	// Запрашиваем размер доски
	boardSize := askBoardSize()

	// Инициализируем игру
	gameService.InitGame(boardSize, player1, player2)

	// Показываем доску
	displayBoard(gameService)

	// Основной игровой цикл
	scanner := bufio.NewScanner(os.Stdin)
	for !gameService.GetGame().IsFinished() {
		fmt.Printf("\nХод игрока %d: %s\n", gameService.GetCurrentPlayer()+1, 
			[]*player.Player{player1, player2}[gameService.GetCurrentPlayer()].GetName())
		fmt.Print("Введите ход (например: A1 B2) или команду: ")

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		// Обработка команд
		parts := strings.Fields(input)
		if len(parts) == 0 {
			continue
		}

		switch strings.ToLower(parts[0]) {
		case "сдался":
			gameService.Surrender()
			displayBoard(gameService)

		case "автоход":
			count := 1
			if len(parts) > 1 {
				if c, err := strconv.Atoi(parts[1]); err == nil && c > 0 {
					count = c
				}
			}
			go gameService.MakeAutoMove(count)
			// Ждем завершения автохода
			for gameService.GetGame().IsAutoPlay() {
				time.Sleep(100 * time.Millisecond)
			}
			displayBoard(gameService)

		default:
			// Обработка хода
			if len(parts) != 2 {
				fmt.Println("Неверный формат. Используйте: A1 B2")
				continue
			}

			from := parts[0]
			to := parts[1]

			fromRow, fromCol, err1 := parseCell(from)
			toRow, toCol, err2 := parseCell(to)

			if err1 != nil || err2 != nil {
				fmt.Println("Неверный формат клетки. Используйте: A1 B2")
				continue
			}

			// Корректируем индексы для внутреннего представления
			fromRow--
			fromCol--
			toRow--
			toCol--

			success := gameService.MakeMove(fromRow, fromCol, toRow, toCol)
			if success {
				displayBoard(gameService)
				// Проверяем, не закончилась ли игра (для простоты после 20 ходов)
				if gameService.GetGame().GetCurrentTurn() >= 20 {
					gameService.GetGame().SetFinished(true)
					gameService.GetGame().SetWinner(0)
					fmt.Println("\nИгра завершена вничью после 20 ходов!")
				}
			} else {
				fmt.Println("Ход не удался. Попробуйте снова.")
			}
		}
	}

	// Вывод итогов игры
	fmt.Println("\n=== ИГРА ЗАВЕРШЕНА ===")
	if winner := gameService.GetGame().GetWinner(); winner > 0 {
		fmt.Printf("Победил игрок %d: %s\n", winner, 
			[]*player.Player{player1, player2}[winner-1].GetName())
	} else {
		fmt.Println("Ничья!")
	}
	fmt.Printf("Всего ходов: %d\n", gameService.GetGame().GetCurrentTurn())
}

func askPlayerName(order string, id int) *player.Player {
	var name string
	fmt.Printf("Как зовут %s игрока? ", order)
	fmt.Scan(&name)
	return player.NewPlayer(name, id)
}

func askBoardSize() int {
	var size int
	fmt.Print("Какое будет размер игрового поля? ")
	fmt.Scan(&size)
	if size < 4 {
		size = 4
	}
	if size > 20 {
		size = 20
	}
	return size
}

func displayBoard(gameService *service.GameService) {
	fmt.Print("\033[H\033[2J")
	fmt.Println(gameService.GetBoard().String())
}

func parseCell(cell string) (int, int, error) {
	if len(cell) < 2 {
		return 0, 0, fmt.Errorf("неверный формат")
	}

	col := int(cell[0] - 'A')
	if col < 0 || col > 25 {
		return 0, 0, fmt.Errorf("неверная колонка")
	}

	row, err := strconv.Atoi(cell[1:])
	if err != nil {
		return 0, 0, err
	}

	return row, col, nil
}