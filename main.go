package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/gdamore/tcell"
)

const SnakeSymbol = '█'
const AppleSymbol = 0x25CF
const GameFrameWidth = 30
const GameFrameHeight = 15
const GameFrameSymbol = '▓'

type Point struct {
	row, col int
}

type Snake struct {
	parts          []*Point
	velRow, velCol int
	symbol         rune
}

type Apple struct {
	point  *Point
	symbol rune
}

var screen tcell.Screen
var snake *Snake
var apple *Apple
var score int
var pointsToClear []*Point
var isGameOver bool
var isGamePaused bool
var debugLog string
var hasGameStarted bool
var baseSpeed = 120 * time.Millisecond
var currentSpeed = baseSpeed
var snakeStyle tcell.Style
var appleStyle tcell.Style
var frameStyle tcell.Style

func main() {
	rand.Seed(time.Now().UnixNano())

	InitScreen()
	InitGameState()
	inputChan := InitUserInput()

	// 👉 Start screen
	for !hasGameStarted {
		DrawStartScreen()
		if ReadInput(inputChan) != "" {
			hasGameStarted = true
		}
		time.Sleep(50 * time.Millisecond)
	}

	for !isGameOver {
		HandleUserInput(ReadInput(inputChan))
		UpdateState()
		DrawState()
		time.Sleep(currentSpeed)
	}

	screenWidth, screenHeight := screen.Size()
	PrintStringCentered(screenHeight/2, screenWidth/2, "Game Over!")
	PrintStringCentered(screenHeight/2+1, screenWidth/2,
		fmt.Sprintf("Your score is %d...", score))
	screen.Show()
	time.Sleep(3 * time.Second)
	screen.Fini()
}

func DrawStartScreen() {
	screen.Clear()
	w, h := screen.Size()
	PrintStringCentered(h/2-1, w/2, "🐍 SNAKE GAME")
	PrintStringCentered(h/2+1, w/2, "Press any key to start")
	PrintStringCentered(h/2+2, w/2, "Press Q  to quit")
	screen.Show()
}

func UpdateState() {
	if isGamePaused {
		return
	}

	UpdateSnake()
	UpdateApple()
}

func UpdateSnake() {
	head := GetSnakeHead()
	snake.parts = append(snake.parts, &Point{
		row: head.row + snake.velRow,
		col: head.col + snake.velCol,
	})

	WrapSnakeAround() //  NIEUW

	if !AppleIsInsideSnake() {
		snake.parts = snake.parts[1:]
	} else {
		score++
		if score%5 == 0 && currentSpeed > 30*time.Millisecond {
			currentSpeed -= 10 * time.Millisecond
		}
	}

	if IsSnakeEatingItself() {
		isGameOver = true
	}
}

func WrapSnakeAround() {
	head := GetSnakeHead()

	if head.row < 0 {
		head.row = GameFrameHeight - 1
	} else if head.row >= GameFrameHeight {
		head.row = 0
	}

	if head.col < 0 {
		head.col = GameFrameWidth - 1
	} else if head.col >= GameFrameWidth {
		head.col = 0
	}
}

func IsSnakeEatingItself() bool {
	head := GetSnakeHead()
	for _, p := range snake.parts[:GetSnakeHeadIndex()] {
		if p.row == head.row && p.col == head.col {
			return true
		}
	}

	return false
}

func GetSnakeHeadIndex() int {
	return len(snake.parts) - 1
}

func GetSnakeHead() *Point {
	return snake.parts[len(snake.parts)-1]
}

func UpdateApple() {
	for AppleIsInsideSnake() {
		apple.point.row, apple.point.col =
			rand.Intn(GameFrameHeight), rand.Intn(GameFrameWidth)
	}
}

func AppleIsInsideSnake() bool {
	for _, p := range snake.parts {
		if p.row == apple.point.row && p.col == apple.point.col {
			return true
		}
	}

	return false
}

func DrawState() {
	ClearScreen()
	PrintGameFrame()

	DrawSnake()
	DrawApple()

	w, h := screen.Size()
	PrintString(1, w-15, fmt.Sprintf("Score: %d", score))

	if isGamePaused {
		PrintStringCentered(h/2, w/2, "⏸ PAUSED")
		PrintStringCentered(h/2+1, w/2, "Press P to continue")
	}

	screen.Show()
}

func ClearScreen() {
	for _, p := range pointsToClear {
		PrintFilledRectInGameFrame(p.row, p.col, 1, 1, ' ')
	}

	pointsToClear = []*Point{}
}

func DrawSnake() {
	for _, p := range snake.parts {
		PrintFilledRectInGameFrameStyled(p.row, p.col, 1, 1, snake.symbol, snakeStyle)
		pointsToClear = append(pointsToClear, p)
	}
}

func PrintFilledRectInGameFrameStyled(row, col, width, height int, ch rune, style tcell.Style) {
	r, c := GetGameFrameTopLeft()
	PrintFilledRectStyled(row+r, col+c, width, height, ch, style)
}

func DrawApple() {
	PrintFilledRectInGameFrameStyled(
		apple.point.row,
		apple.point.col,
		1, 1,
		apple.symbol,
		appleStyle,
	)
	pointsToClear = append(pointsToClear, apple.point)
}

func InitScreen() {
	var err error
	screen, err = tcell.NewScreen()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	if err := screen.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	defStyle := tcell.StyleDefault.
		Background(tcell.ColorBlack).
		Foreground(tcell.ColorWhite)
	screen.SetStyle(defStyle)
	snakeStyle = tcell.StyleDefault.Foreground(tcell.ColorGreen)
	appleStyle = tcell.StyleDefault.Foreground(tcell.ColorRed)
	frameStyle = tcell.StyleDefault.Foreground(tcell.ColorGray)
}

func InitGameState() {
	snake = &Snake{
		parts: []*Point{
			{row: 9, col: 3}, // tail
			{row: 8, col: 3},
			{row: 7, col: 3},
			{row: 6, col: 3},
			{row: 5, col: 3}, // head
		},
		velRow: -1,
		velCol: 0,
		symbol: SnakeSymbol,
	}

	apple = &Apple{
		point:  &Point{row: 10, col: 10},
		symbol: AppleSymbol,
	}
}

func HandleUserInput(key string) {

	switch key {
	case "Rune[q]", "KeyCtrlC":
		screen.Fini()
		os.Exit(0)

	case "Rune[p]":
		isGamePaused = !isGamePaused

	case "KeyUp", "Rune[w]":
		if snake.velRow != 1 {
			snake.velRow = -1
			snake.velCol = 0
		}
	case "KeyDown", "Rune[s]":
		if snake.velRow != -1 {
			snake.velRow = 1
			snake.velCol = 0
		}
	case "KeyLeft", "Rune[a]":
		if snake.velCol != 1 {
			snake.velRow = 0
			snake.velCol = -1
		}
	case "KeyRight", "Rune[d]":
		if snake.velCol != -1 {
			snake.velRow = 0
			snake.velCol = 1
		}
	}
}

func InitUserInput() chan string {
	inputChan := make(chan string)
	go func() {
		for {
			switch ev := screen.PollEvent().(type) {
			case *tcell.EventKey:
				if ev.Key() == tcell.KeyCtrlC {
					inputChan <- "KeyCtrlC"
				} else {
					inputChan <- ev.Name()
				}
			}
		}
	}()
	return inputChan
}

func ReadInput(inputChan chan string) string {
	var key string
	select {
	case key = <-inputChan:
	default:
		key = ""
	}

	return key
}

func PrintGameFrame() {
	gameFrameTopLeftRow, gameFrameTopLeftCol := GetGameFrameTopLeft()
	row, col := gameFrameTopLeftRow-1, gameFrameTopLeftCol-1
	width, height := GameFrameWidth+2, GameFrameHeight+2

	PrintUnfilledRect(row, col, width, height, GameFrameSymbol)
}

func PrintStringCentered(row, col int, str string) {
	col = col - len(str)/2
	PrintString(row, col, str)
}

func PrintString(row, col int, str string) {
	for _, c := range str {
		PrintFilledRect(row, col, 1, 1, c)
		col += 1
	}
}

func PrintFilledRectInGameFrame(row, col, width, height int, ch rune) {
	r, c := GetGameFrameTopLeft()
	PrintFilledRect(row+r, col+c, width, height, ch)
}

func PrintFilledRectStyled(row, col, width, height int, ch rune, style tcell.Style) {
	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			screen.SetContent(col+c, row+r, ch, nil, style)
		}
	}
}

func PrintFilledRect(row, col, width, height int, ch rune) {
	for r := 0; r < height; r++ {
		for c := 0; c < width; c++ {
			screen.SetContent(col+c, row+r, ch, nil, snakeStyle)
		}
	}
}

func PrintUnfilledRect(row, col, width, height int, ch rune) {
	for c := 0; c < width; c++ {
		screen.SetContent(col+c, row, ch, nil, frameStyle)
	}

	for r := 1; r < height-1; r++ {
		screen.SetContent(col, row+r, ch, nil, frameStyle)
		screen.SetContent(col+width-1, row+r, ch, nil, frameStyle)
	}

	for c := 0; c < width; c++ {
		screen.SetContent(col+c, row+height-1, ch, nil, frameStyle)
	}
}

func GetGameFrameTopLeft() (int, int) {
	screenWidth, screenHeight := screen.Size()
	return screenHeight/2 - GameFrameHeight/2, screenWidth/2 - GameFrameWidth/2
}
