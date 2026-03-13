package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
	"time"
)

type Board [9]int

const (
	X     = 1
	O     = -1
	Empty = 0
)

type Agent struct {
	Q       map[string]map[int]float64
	alpha   float64
	gamma   float64
	epsilon float64
}

const (
	totalGames  = 10_000_000
	logEvery    = 10_00000
	graphWidth  = 70
	graphHeight = 12
)

func newAgent() *Agent {
	return &Agent{
		Q:       make(map[string]map[int]float64),
		alpha:   0.1,
		gamma:   0.9,
		epsilon: 0.1,
	}
}

func (a *Agent) saveModel(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	return encoder.Encode(a.Q)
}

func (a *Agent) loadModel(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	return decoder.Decode(&a.Q)
}

func appendPoint(points []float64, val float64, max int) []float64 {
	points = append(points, val)
	if len(points) > max {
		points = points[len(points)-max:]
	}
	return points
}

func renderGraph(points []float64, width, height int) string {
	if len(points) == 0 {
		return "(collecting training data...)"
	}
	if width <= 0 || height <= 0 {
		return ""
	}

	plot := points
	if len(plot) > width {
		plot = plot[len(plot)-width:]
	}

	minV := plot[0]
	maxV := plot[0]
	for _, v := range plot {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}

	if math.Abs(maxV-minV) < 1e-9 {
		maxV = minV + 1
	}

	grid := make([][]byte, height)
	for r := 0; r < height; r++ {
		grid[r] = make([]byte, width)
		for c := 0; c < width; c++ {
			grid[r][c] = ' '
		}
	}

	offset := width - len(plot)
	for i, v := range plot {
		norm := (v - minV) / (maxV - minV)
		row := height - 1 - int(norm*float64(height-1)+0.5)
		if row < 0 {
			row = 0
		}
		if row >= height {
			row = height - 1
		}
		col := offset + i
		if col >= 0 && col < width {
			grid[row][col] = '*'
		}
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("X win-rate trend (window=%d): min=%.2f%% max=%.2f%%\n", logEvery, minV, maxV))
	for r := 0; r < height; r++ {
		sb.WriteString("|")
		sb.Write(grid[r])
		sb.WriteString("|\n")
	}
	sb.WriteString("+")
	sb.WriteString(strings.Repeat("-", width))
	sb.WriteString("+\n")

	return sb.String()
}

func main() {

	rand.Seed(time.Now().UnixNano())

	agent := newAgent()
	start := time.Now()

	xWins := 0
	oWins := 0
	draws := 0

	xWinsWindow := 0
	oWinsWindow := 0
	drawsWindow := 0

	trend := make([]float64, 0, graphWidth)

	for g := 1; g <= totalGames; g++ {

		var board Board
		player := X

		var history []struct {
			state  string
			action int
			player int
		}

		for {

			state := encodeBoard(board)
			moves := getValidMoves(board)

			if len(moves) == 0 {
				break
			}

			action := agent.chooseAction(state, moves)

			history = append(history, struct {
				state  string
				action int
				player int
			}{state, action, player})

			applyMove(&board, action, player)

			winner := checkWinner(board)

			if winner != Empty || isDraw(board) {

				if winner == X {
					xWins++
					xWinsWindow++
				} else if winner == O {
					oWins++
					oWinsWindow++
				} else {
					draws++
					drawsWindow++
				}

				for _, h := range history {

					reward := 0.0

					if winner == h.player {
						reward = 1
					} else if winner == Empty {
						reward = 0.5
					} else {
						reward = -1
					}

					agent.update(h.state, h.action, reward, "", nil)
				}

				break
			}

			player *= -1
		}

		if g%logEvery == 0 {
			windowRate := float64(xWinsWindow) / float64(logEvery) * 100.0
			trend = appendPoint(trend, windowRate, graphWidth)

			elapsed := time.Since(start)
			gamesPerSec := float64(g) / elapsed.Seconds()
			eta := time.Duration(float64(totalGames-g)/gamesPerSec) * time.Second

			fmt.Print("\033[H\033[2J")
			fmt.Printf("Training progress: %d/%d (%.2f%%)\n", g, totalGames, float64(g)*100.0/float64(totalGames))
			fmt.Printf("Overall: X=%d O=%d Draw=%d\n", xWins, oWins, draws)
			fmt.Printf("Window (%d games): X=%d O=%d Draw=%d | X win-rate=%.2f%%\n", logEvery, xWinsWindow, oWinsWindow, drawsWindow, windowRate)
			fmt.Printf("Speed: %.0f games/s | Elapsed: %s | ETA: %s\n\n", gamesPerSec, elapsed.Truncate(time.Second), eta.Truncate(time.Second))
			fmt.Print(renderGraph(trend, graphWidth, graphHeight))

			xWinsWindow = 0
			oWinsWindow = 0
			drawsWindow = 0
		}
	}

	fmt.Println("\nTraining Done.")
	fmt.Printf("Final: X=%d O=%d Draw=%d\n", xWins, oWins, draws)
	fmt.Printf("Total time: %s\n", time.Since(start).Truncate(time.Second))
	// SAVE MODEL
	err := agent.saveModel("model.json")
	if err != nil {
		fmt.Println("Error saving:", err)
		return
	}

	fmt.Println("Model saved.")
}
