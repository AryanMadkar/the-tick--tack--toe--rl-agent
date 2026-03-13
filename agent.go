package main

import (
	"fmt"
	"math"
	"math/rand"
)

func randomMove(b Board) (int, bool) {
	moves := getValidMoves(b)
	if len(moves) == 0 {
		return -1, false
	}
	return moves[rand.Intn(len(moves))], true
}

func encodeBoard(b Board) string {
	s := ""
	for _, v := range b {
		s += fmt.Sprintf("%d", v)
	}
	return s
}

func (a *Agent) chooseAction(state string, moves []int) int {
	if rand.Float64() < a.epsilon {
		return moves[rand.Intn(len(moves))]
	}
	_, oK := a.Q[state]
	if !oK {
		a.Q[state] = make(map[int]float64)
	}
	bestMove := moves[0]
	bestVal := math.Inf(-1)
	for _, m := range moves {
		val := a.Q[state][m]
		if val > bestVal {
			bestVal = val
			bestMove = m
		}
	}
	return bestMove
}
func (a *Agent) update(state string, action int, reword float64, nextstate string, nextMoves []int) {
	if _, ok := a.Q[state]; !ok {
		a.Q[state] = make(map[int]float64)
	}
	maxNext := 0.0
	if len(nextMoves) > 0 {
		maxNext = math.Inf(-1)
		for _, m := range nextMoves {
			val := a.Q[nextstate][m]
			if val > maxNext {
				maxNext = val
			}
		}
	}
	old := a.Q[state][action]
	a.Q[state][action] = old + a.alpha*(reword+a.gamma*maxNext-old)
}
