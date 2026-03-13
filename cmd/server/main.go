package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

const (
	X                   = 1
	O                   = -1
	Empty               = 0
	defaultAgentDelayMs = 500
)

type Board [9]int

type QModel map[string]map[int]float64

type Server struct {
	model QModel
	delay time.Duration
}

type NewGameRequest struct {
	Human string `json:"human"`
}

type MoveRequest struct {
	Board []int `json:"board"`
	Move  int   `json:"move"`
	Human int   `json:"human"`
}

type GameResponse struct {
	Board     []int  `json:"board"`
	Winner    int    `json:"winner"`
	Draw      bool   `json:"draw"`
	AgentMove int    `json:"agentMove,omitempty"`
	Message   string `json:"message"`
}

func main() {
	rand.Seed(time.Now().UnixNano())

	projectRoot, err := findProjectRoot()
	if err != nil {
		log.Fatalf("failed to locate project root: %v", err)
	}

	modelPath := os.Getenv("MODEL_PATH")
	if modelPath == "" {
		modelPath = filepath.Join(projectRoot, "model.json")
	}

	model, err := loadModel(modelPath)
	if err != nil {
		log.Fatalf("failed to load model from %s: %v", modelPath, err)
	}

	agentDelay := getAgentDelay()

	s := &Server{model: model, delay: agentDelay}

	app := fiber.New(fiber.Config{AppName: "XO Agent Server"})

	app.Get("/api/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true, "states": len(model)})
	})

	app.Post("/api/new", s.newGame)
	app.Post("/api/move", s.playMove)

	webDir := filepath.Join(projectRoot, "web")
	indexPath := filepath.Join(webDir, "index.html")
	app.Static("/", webDir)
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendFile(indexPath)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("server running on http://localhost:%s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}

func findProjectRoot() (string, error) {
	searchStarts := []string{}

	if wd, err := os.Getwd(); err == nil {
		searchStarts = append(searchStarts, wd)
	}

	if exePath, err := os.Executable(); err == nil {
		searchStarts = append(searchStarts, filepath.Dir(exePath))
	}

	for _, start := range searchStarts {
		cur := start
		for {
			webIndex := filepath.Join(cur, "web", "index.html")
			if fileExists(webIndex) {
				return cur, nil
			}

			parent := filepath.Dir(cur)
			if parent == cur {
				break
			}
			cur = parent
		}
	}

	return "", errors.New("could not find folder containing web/index.html")
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

func getAgentDelay() time.Duration {
	delayMs := defaultAgentDelayMs
	if raw := os.Getenv("AGENT_DELAY_MS"); raw != "" {
		if ms, err := strconv.Atoi(raw); err == nil && ms >= 0 {
			delayMs = ms
		}
	}
	return time.Duration(delayMs) * time.Millisecond
}

func loadModel(path string) (QModel, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	model := make(QModel)
	if err := json.NewDecoder(f).Decode(&model); err != nil {
		return nil, err
	}
	return model, nil
}

func (s *Server) newGame(c *fiber.Ctx) error {
	var req NewGameRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	human := parseHuman(req.Human)
	var b Board
	resp := GameResponse{Board: b[:], Message: "new game started"}

	if human == O {
		move, ok := bestMove(s.model, b)
		if ok {
			applyMove(&b, move, X)
			resp.Board = b[:]
			resp.AgentMove = move
			resp.Message = fmt.Sprintf("agent played first at %d", move)
		}
	}

	return c.JSON(resp)
}

func (s *Server) playMove(c *fiber.Ctx) error {
	var req MoveRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	board, err := toBoard(req.Board)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	human := req.Human
	if human != X && human != O {
		human = X
	}
	agent := -human

	if req.Move < 0 || req.Move > 8 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "move must be between 0 and 8"})
	}

	if checkWinner(board) != Empty || isDraw(board) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "game is already finished"})
	}

	if board[req.Move] != Empty {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "cell is already occupied"})
	}

	applyMove(&board, req.Move, human)

	winner := checkWinner(board)
	if winner != Empty {
		return c.JSON(GameResponse{
			Board:   board[:],
			Winner:  winner,
			Draw:    false,
			Message: "you won",
		})
	}
	if isDraw(board) {
		return c.JSON(GameResponse{
			Board:   board[:],
			Winner:  Empty,
			Draw:    true,
			Message: "draw",
		})
	}

	agentMove, ok := bestMove(s.model, board)
	if s.delay > 0 {
		time.Sleep(s.delay)
	}
	if ok {
		applyMove(&board, agentMove, agent)
	}

	winner = checkWinner(board)
	if winner == agent {
		return c.JSON(GameResponse{
			Board:     board[:],
			Winner:    winner,
			Draw:      false,
			AgentMove: agentMove,
			Message:   "agent won",
		})
	}

	if isDraw(board) {
		return c.JSON(GameResponse{
			Board:     board[:],
			Winner:    Empty,
			Draw:      true,
			AgentMove: agentMove,
			Message:   "draw",
		})
	}

	return c.JSON(GameResponse{
		Board:     board[:],
		Winner:    Empty,
		Draw:      false,
		AgentMove: agentMove,
		Message:   "your turn",
	})
}

func parseHuman(s string) int {
	switch s {
	case "O", "o", "-1":
		return O
	default:
		return X
	}
}

func toBoard(cells []int) (Board, error) {
	var b Board
	if len(cells) != 9 {
		return b, fmt.Errorf("board must have 9 cells")
	}
	for i, v := range cells {
		if v != X && v != O && v != Empty {
			return b, fmt.Errorf("invalid board value at index %d", i)
		}
		b[i] = v
	}
	return b, nil
}

func encodeBoard(b Board) string {
	out := ""
	for _, v := range b {
		out += strconv.Itoa(v)
	}
	return out
}

func bestMove(model QModel, b Board) (int, bool) {
	moves := getValidMoves(b)
	if len(moves) == 0 {
		return -1, false
	}

	state := encodeBoard(b)
	stateQ, ok := model[state]
	if !ok {
		return moves[rand.Intn(len(moves))], true
	}

	best := moves[0]
	bestVal := math.Inf(-1)
	found := false
	for _, m := range moves {
		v, exists := stateQ[m]
		if !exists {
			continue
		}
		if !found || v > bestVal {
			bestVal = v
			best = m
			found = true
		}
	}

	if !found {
		return moves[rand.Intn(len(moves))], true
	}
	return best, true
}

func getValidMoves(b Board) []int {
	moves := make([]int, 0, 9)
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
	patterns := [8][3]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
		{0, 3, 6}, {1, 4, 7}, {2, 5, 8},
		{0, 4, 8}, {2, 4, 6},
	}
	for _, p := range patterns {
		s := b[p[0]] + b[p[1]] + b[p[2]]
		if s == 3 {
			return X
		}
		if s == -3 {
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
