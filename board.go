package main

import "fmt"

func printBoard(b Board) {
	symbols := map[int]string{
		X:     "X",
		O:     "O",
		Empty: ".",
	}
	for i, v := range b {
		fmt.Print(symbols[v], " ")
		if (i+1)%3 == 0 {
			fmt.Println()
		}
	}
	fmt.Println()

}

func getValidMoves(b Board) []int {
	moves := []int{}
	for i := 0; i < 9; i++ {
		if b[i] == Empty {
			moves = append(moves, i)
		}
	}
	return moves
}

func applyMove(b *Board, pos int, player int) {
	b[pos] = player
}

func checkWinner(b Board) int {
	winPatterns := [][]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
		{0, 3, 6}, {1, 4, 7}, {2, 5, 8},
		{0, 4, 8}, {2, 4, 6},
	}

	for _, p := range winPatterns {
		sum := b[p[0]] + b[p[1]] + b[p[2]]

		if sum == 3 {
			return X
		}
		if sum == -3 {
			return O
		}
	}
	return Empty
}

func isDraw(b Board) bool {
	for _, v := range b {
		if v == Empty {
			return false
		}
	}
	return true
}
