package main

import (
	"fmt"
)

var easyBoard = [][]int{
	{5, 3, 0, 0, 7, 0, 0, 0, 0},
	{6, 0, 0, 1, 9, 5, 0, 0, 0},
	{0, 9, 8, 0, 0, 0, 0, 6, 0},
	{8, 0, 0, 0, 6, 0, 0, 0, 3},
	{4, 0, 0, 8, 0, 3, 0, 0, 1},
	{7, 0, 0, 0, 2, 0, 0, 0, 6},
	{0, 6, 0, 0, 0, 0, 2, 8, 0},
	{0, 0, 0, 4, 1, 9, 0, 0, 5},
	{0, 0, 0, 0, 8, 0, 0, 7, 9},
} // Średni – idealny do sprawdzenia, czy algorytm radzi sobie z głębszą rekurencją
var mediumBoard = [][]int{
	{0, 0, 0, 6, 0, 0, 4, 0, 0},
	{7, 0, 0, 0, 0, 3, 6, 0, 0},
	{0, 0, 0, 0, 9, 1, 0, 8, 0},
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 5, 0, 1, 8, 0, 0, 0, 3},
	{0, 0, 0, 3, 0, 6, 0, 4, 5},
	{0, 4, 0, 2, 0, 0, 0, 6, 0},
	{9, 0, 3, 0, 0, 0, 0, 0, 0},
	{0, 2, 0, 0, 0, 0, 1, 0, 0},
}

// Trudny – wymaga częstego cofania się (backtrackingu)
var anotherHardBoard = [][]int{
	{0, 0, 0, 8, 0, 1, 0, 0, 0},
	{0, 0, 0, 0, 0, 0, 4, 3, 0},
	{5, 0, 0, 0, 0, 0, 0, 0, 7},
	{0, 0, 0, 0, 7, 0, 8, 0, 0},
	{0, 0, 0, 0, 0, 0, 1, 0, 0},
	{0, 2, 0, 0, 3, 0, 0, 0, 0},
	{6, 0, 0, 0, 0, 0, 0, 7, 5},
	{0, 0, 3, 4, 0, 0, 0, 0, 0},
	{0, 0, 0, 2, 0, 0, 6, 0, 0},
}

// Ekspert / Evil – bardzo mało podpowiedzi na starcie
var expertBoard = [][]int{
	{0, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 0, 0, 3, 0, 8, 5},
	{0, 0, 1, 0, 2, 0, 0, 0, 0},
	{0, 0, 0, 5, 0, 7, 0, 0, 0},
	{0, 0, 4, 0, 0, 0, 1, 0, 0},
	{0, 9, 0, 0, 0, 0, 0, 0, 0},
	{5, 0, 0, 0, 0, 0, 0, 7, 3},
	{0, 0, 2, 0, 1, 0, 0, 0, 0},
	{0, 0, 0, 0, 4, 0, 0, 0, 9},
}
var hardBoard = [][]int{
	{8, 0, 0, 0, 0, 0, 0, 0, 0},
	{0, 0, 3, 6, 0, 0, 0, 0, 0},
	{0, 7, 0, 0, 9, 0, 2, 0, 0},
	{0, 5, 0, 0, 0, 7, 0, 0, 0},
	{0, 0, 0, 0, 4, 5, 7, 0, 0},
	{0, 0, 0, 1, 0, 0, 0, 3, 0},
	{0, 0, 1, 0, 0, 0, 0, 6, 8},
	{0, 0, 8, 5, 0, 0, 0, 1, 0},
	{0, 9, 0, 0, 0, 0, 4, 0, 0},
}

func printBoard(board [][]int) {
	for i := range board {
		if i == 3 || i == 6 {

			fmt.Println("-------    -------    -------")
			fmt.Println()
		}
		fmt.Println("-------    -------    -------")
		for j := range board[i] {
			if j == 3 || j == 6 {
				fmt.Print("|    ")
			}
			if board[i][j] == 0 {
				fmt.Print("| ")
			} else {
				fmt.Printf("|%x", board[i][j])
			}
			if j == 8 {
				fmt.Print("|")
			}
		}
		fmt.Println()
	}
	fmt.Println("-------    -------    -------")
}

func canBePlaceInARow(board [][]int, x, y, value int) bool {
	for i := range 9 {
		if i == x {
			continue
		}
		if board[y][i] == value {
			return false
		}
	}
	return true
}

func canBePlaceInAColumn(board [][]int, x, y, value int) bool {

	for i := range 9 {
		if i == y {
			continue
		}
		if board[i][x] == value {
			return false
		}
	}
	return true
}

func canBePlaceInASquare(board [][]int, x, y, value int) bool {

	startX := (x / 3) * 3
	startY := (y / 3) * 3

	for i := startY; i < startY+3; i++ {
		for j := startX; j < startX+3; j++ {
			if j == x && i == y {
				continue
			}

			if board[i][j] == value {
				return false
			}
		}
	}
	return true
}

func canBePlaced(board [][]int, x, y, value int) bool {
	if board[y][x] != 0 {
		return false
	}
	return canBePlaceInAColumn(board, x, y, value) && canBePlaceInARow(board, x, y, value) && canBePlaceInASquare(board, x, y, value)
}

func addAValueInARow(board [][]int, y int) bool {
	for value := 1; value < 10; value++ {
		counter := 0
		var lastX int
		var lastY int
		for x := range 9 {
			if canBePlaced(board, x, y, value) {
				counter++
				lastX = x
				lastY = y
				// jesli bedzie tylko 1 wystapeinie to mozna implementowac i znowu petlaa
			}

		}
		if counter == 1 {
			board[lastY][lastX] = value
			return true
		}
	}
	return false
}

func addAValueInAColumn(board [][]int, x int) bool {
	for value := 1; value < 10; value++ {
		counter := 0
		var lastX int
		var lastY int
		for y := range 9 {
			if canBePlaced(board, x, y, value) {
				counter++
				lastX = x
				lastY = y
			}
		}
		if counter == 1 {
			board[lastY][lastX] = value
			return true
		}
	}
	return false
}

func addAValueInASquare(board [][]int, squareIdx int) bool {
	startX := (squareIdx % 3) * 3
	startY := (squareIdx / 3) * 3
	for value := 1; value < 10; value++ {
		counter := 0
		lastX := 0
		lastY := 0

		for i := startY; i < startY+3; i++ {
			for j := startX; j < startX+3; j++ {
				if canBePlaced(board, j, i, value) {
					counter++
					lastX = j
					lastY = i
				}
			}
		}
		if counter == 1 {
			board[lastY][lastX] = value
			return true
		}
	}
	return false
}

func backtrackingSolve(board [][]int) bool {
	for y := range 9 {
		for x := range 9 {
			if board[y][x] == 0 {
				for value := 1; value < 10; value++ {
					if canBePlaced(board, x, y, value) {
						board[y][x] = value
						if backtrackingSolve(board) {
							return true
						}
						board[y][x] = 0
					}
				}
				return false
			}
		}
	}
	return true
}

func main() {
	board := hardBoard
	fmt.Println("Start Board")
	printBoard(board)
	for i := 0; i < 9; i++ {
		changed := false
		if addAValueInARow(board, i) {
			changed = true
		}
		if addAValueInAColumn(board, i) {
			changed = true
		}
		if addAValueInASquare(board, i) {
			changed = true
		}
		if changed {
			i = -1
		}
	}
	backtrackingSolve(board)
	fmt.Println("Result")
	printBoard(board)

}

// kazda kolumna 1-9
// kazdy wiersz 1-9
// kazdy kwadrat 1-9
