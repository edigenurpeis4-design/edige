package main

import (
	"fmt"
	"image/color"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 400
	screenHeight = 600
	gravity      = 0.5
	jumpStrength = -8
	pipeWidth    = 60
	pipeGap      = 150
	pipeSpeed    = 3
	pipeInterval = 100 // расстояние между трубами по X
)

type Game struct {
	bird     Bird
	pipes    []Pipe
	score    int
	gameOver bool
	started  bool
}

type Bird struct {
	x, y  float64
	vy    float64
	size  float64
}

type Pipe struct {
	x      float64
	gapY   float64 // Y-координата центра щели
	width  float64
	height float64
	passed bool
}

func init() {
	rand.Seed(time.Now().UnixNano())
}

func NewGame() *Game {
	return &Game{
		bird: Bird{
			x:    screenWidth / 4,
			y:    screenHeight / 2,
			size: 20,
		},
		pipes: make([]Pipe, 0),
	}
}

func (g *Game) Update() error {
	if !g.started {
		if ebiten.IsKeyPressed(ebiten.KeySpace) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			g.started = true
			g.bird.vy = jumpStrength
		}
		return nil
	}

	if g.gameOver {
		if ebiten.IsKeyPressed(ebiten.KeySpace) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			// Рестарт
			*g = *NewGame()
			g.started = true
			g.bird.vy = jumpStrength
		}
		return nil
	}

	// Прыжок
	if ebiten.IsKeyPressed(ebiten.KeySpace) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		// Простая защита от зажатия клавиши — проверяем, что скорость не слишком отрицательная
		if g.bird.vy > -5 {
			g.bird.vy = jumpStrength
		}
	}

	// Физика птицы
	g.bird.vy += gravity
	g.bird.y += g.bird.vy

	// Проверка столкновения с землёй/потолком
	if g.bird.y+g.bird.size >= screenHeight || g.bird.y-g.bird.size <= 0 {
		g.gameOver = true
	}

	// Генерация труб
	if len(g.pipes) == 0 || g.pipes[len(g.pipes)-1].x < screenWidth-pipeInterval {
		g.spawnPipe()
	}

	// Обновление труб
	for i := range g.pipes {
		g.pipes[i].x -= pipeSpeed

		// Проверка прохождения трубы
		if !g.pipes[i].passed && g.pipes[i].x+g.pipes[i].width < g.bird.x {
			g.pipes[i].passed = true
			g.score++
		}

		// Столкновение с трубой
		if g.checkCollision(g.pipes[i]) {
			g.gameOver = true
		}
	}

	// Удаление труб за экраном
	newPipes := g.pipes[:0]
	for _, p := range g.pipes {
		if p.x+p.width > 0 {
			newPipes = append(newPipes, p)
		}
	}
	g.pipes = newPipes

	return nil
}

func (g *Game) spawnPipe() {
	minGapY := pipeGap / 2 + 50
	maxGapY := screenHeight - pipeGap/2 - 50
	gapY := float64(rand.Intn(int(maxGapY-minGapY)) + int(minGapY))

	g.pipes = append(g.pipes, Pipe{
		x:      screenWidth,
		gapY:   gapY,
		width:  pipeWidth,
		height: screenHeight,
	})
}

func (g *Game) checkCollision(p Pipe) bool {
	birdLeft := g.bird.x - g.bird.size
	birdRight := g.bird.x + g.bird.size
	birdTop := g.bird.y - g.bird.size
	birdBottom := g.bird.y + g.bird.size

	pipeLeft := p.x
	pipeRight := p.x + p.width
	pipeTopBottom := p.gapY - pipeGap/2
	pipeBottomTop := p.gapY + pipeGap/2

	// Проверка пересечения по X
	if birdRight > pipeLeft && birdLeft < pipeRight {
		// Проверка пересечения по Y (верхняя или нижняя труба)
		if birdTop < pipeTopBottom || birdBottom > pipeBottomTop {
			return true
		}
	}
	return false
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Фон (небо)
	screen.Fill(color.RGBA{135, 206, 235, 255})

	// Трубы
	for _, p := range g.pipes {
		// Верхняя труба
		vector.DrawFilledRect(screen, float32(p.x), 0, float32(p.width), float32(p.gapY-pipeGap/2), color.RGBA{34, 139, 34, 255}, false)
		// Нижняя труба
		vector.DrawFilledRect(screen, float32(p.x), float32(p.gapY+pipeGap/2), float32(p.width), float32(screenHeight-(p.gapY+pipeGap/2)), color.RGBA{34, 139, 34, 255}, false)
		// Обводка труб
		vector.StrokeRect(screen, float32(p.x), 0, float32(p.width), float32(p.gapY-pipeGap/2), 2, color.RGBA{0, 100, 0, 255}, false)
		vector.StrokeRect(screen, float32(p.x), float32(p.gapY+pipeGap/2), float32(p.width), float32(screenHeight-(p.gapY+pipeGap/2)), 2, color.RGBA{0, 100, 0, 255}, false)
	}

	// Земля
	vector.DrawFilledRect(screen, 0, screenHeight-20, screenWidth, 20, color.RGBA{139, 69, 19, 255}, false)

	// Птица (жёлтый круг)
	vector.DrawFilledCircle(screen, float32(g.bird.x), float32(g.bird.y), float32(g.bird.size), color.RGBA{255, 215, 0, 255}, false)
	// Глаз
	vector.DrawFilledCircle(screen, float32(g.bird.x+8), float32(g.bird.y-5), 5, color.White, false)
	vector.DrawFilledCircle(screen, float32(g.bird.x+10), float32(g.bird.y-5), 2, color.Black, false)
	// Клюв
	vector.DrawFilledRect(screen, float32(g.bird.x+15), float32(g.bird.y), 10, 6, color.RGBA{255, 69, 0, 255}, false)

	// Счёт
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Score: %d", g.score), 10, 10)

	// Сообщения
	if !g.started {
		ebitenutil.DebugPrintAt(screen, "Press SPACE or Click to start", screenWidth/2-100, screenHeight/2)
	}
	if g.gameOver {
		ebitenutil.DebugPrintAt(screen, "GAME OVER! Press SPACE or Click to restart", screenWidth/2-130, screenHeight/2)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Final Score: %d", g.score), screenWidth/2-50, screenHeight/2+20)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Flappy Bird - Go Edition")

	game := NewGame()
	if err := ebiten.RunGame(game); err != nil {
		panic(err)
	}
}