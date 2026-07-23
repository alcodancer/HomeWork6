// internal/model/board/board.go
package board

import (
	"fmt"
	"strings"
)

type PieceInterface interface {
	GetSymbol() rune
	String() string
}

type Board struct {
	cells [][]Cell
	size  int
}

type Cell struct {
	row     int
	col     int
	piece   PieceInterface
	isEmpty bool
}

func NewBoard(size int) *Board {
	cells := make([][]Cell, size)
	for i := 0; i < size; i++ {
		cells[i] = make([]Cell, size)
		for j := 0; j < size; j++ {
			cells[i][j] = Cell{
				row:     i,
				col:     j,
				isEmpty: true,
				piece:   nil,
			}
		}
	}
	return &Board{
		cells: cells,
		size:  size,
	}
}

func (b *Board) GetSize() int {
	return b.size
}

func (b *Board) GetCell(row, col int) *Cell {
	if row >= 0 && row < b.size && col >= 0 && col < b.size {
		return &b.cells[row][col]
	}
	return nil
}

func (b *Board) SetPiece(row, col int, piece PieceInterface) {
	if cell := b.GetCell(row, col); cell != nil {
		cell.piece = piece
		cell.isEmpty = (piece == nil)
	}
}

func (b *Board) IsEmpty(row, col int) bool {
	if cell := b.GetCell(row, col); cell != nil {
		return cell.isEmpty
	}
	return false
}

func (b *Board) GetPiece(row, col int) PieceInterface {
	if cell := b.GetCell(row, col); cell != nil {
		return cell.piece
	}
	return nil
}

func (b *Board) MovePiece(fromRow, fromCol, toRow, toCol int) bool {
	if fromRow < 0 || fromRow >= b.size || fromCol < 0 || fromCol >= b.size ||
		toRow < 0 || toRow >= b.size || toCol < 0 || toCol >= b.size {
		return false
	}

	piece := b.cells[fromRow][fromCol].piece
	if piece == nil {
		return false
	}

	// Проверяем, что клетка назначения пуста (для простоты)
	if !b.cells[toRow][toCol].isEmpty {
		return false
	}

	b.cells[toRow][toCol].piece = piece
	b.cells[toRow][toCol].isEmpty = false
	b.cells[fromRow][fromCol].piece = nil
	b.cells[fromRow][fromCol].isEmpty = true

	return true
}

func (b *Board) Clear() {
	for i := 0; i < b.size; i++ {
		for j := 0; j < b.size; j++ {
			b.cells[i][j].piece = nil
			b.cells[i][j].isEmpty = true
		}
	}
}

func (b *Board) String() string {
	var result strings.Builder
	result.WriteString("  ")
	for i := 0; i < b.size; i++ {
		result.WriteString(fmt.Sprintf("%c|", 'A'+i))
	}
	result.WriteString("\n")

	for i := 0; i < b.size; i++ {
		result.WriteString(fmt.Sprintf("%d ", i+1))
		for j := 0; j < b.size; j++ {
			if b.cells[i][j].piece != nil {
				result.WriteString(fmt.Sprintf("%c|", b.cells[i][j].piece.GetSymbol()))
			} else if (i+j)%2 == 0 {
				result.WriteString(" |")
			} else {
				result.WriteString("▒|")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}