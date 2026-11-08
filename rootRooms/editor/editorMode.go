package editor

import (
	"fmt"
	"great-sword/game"
	"great-sword/game/hitboxes"
	"image"
	"image/color"
	"math"

	"github.com/ebitengine/debugui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/setanarut/kamera/v2"
)

// ============================================================
// EDITOR MODE
// ============================================================

type EditorMode struct {
	camera *kamera.Camera

	camX, camY float64
	zoom       float64

	grid *Grid

	hoverX, hoverY int
	hoverValid     bool

	debugui debugui.DebugUI
}

func NewEditorMode(camera *kamera.Camera) *EditorMode {
	e := &EditorMode{
		camera: camera,
		camX:   0,
		camY:   0,
		zoom:   1.0,
		grid:   NewGrid(50, 50), // 50x50 клеток = 5000x5000 пикселей
	}

	return e
}

// ============================================================
// UPDATE
// ============================================================

func (e *EditorMode) Update(world game.WorldView, manager *hitboxes.CollisionManager) bool {
	dt := 1.0 / 60.0

	// ===== ДВИЖЕНИЕ КАМЕРЫ (WASD) =====
	speed := 500.0 * dt / e.zoom

	if ebiten.IsKeyPressed(ebiten.KeyW) {
		e.camY -= speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		e.camY += speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		e.camX -= speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		e.camX += speed
	}

	// ===== ЗУМ (+/-) =====
	zoomSpeed := 1.0 * dt
	if ebiten.IsKeyPressed(ebiten.KeyEqual) || ebiten.IsKeyPressed(ebiten.KeyKPAdd) {
		e.zoom += zoomSpeed * e.zoom
	}
	if ebiten.IsKeyPressed(ebiten.KeyMinus) || ebiten.IsKeyPressed(ebiten.KeyKPSubtract) {
		e.zoom -= zoomSpeed * e.zoom
	}

	if e.zoom < 0.1 {
		e.zoom = 0.1
	}
	if e.zoom > 5.0 {
		e.zoom = 5.0
	}

	e.camera.X = e.camX
	e.camera.Y = e.camY

	// ===== КУРСОР =====
	mx, my := ebiten.CursorPosition()
	worldX := e.camX + float64(mx)/e.zoom
	worldY := e.camY + float64(my)/e.zoom

	cellX, cellY := WorldToCell(worldX, worldY)

	e.hoverX = cellX
	e.hoverY = cellY
	e.hoverValid = cellX >= 0 && cellY >= 0 &&
		cellX < e.grid.WorldWidth && cellY < e.grid.WorldHeight

	// ===== КЛИК =====
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && e.hoverValid {
		e.grid.Toggle(cellX, cellY)
	}

	// Обновляем UI. Функция внутри вызывается каждый кадр.
	if _, err := e.debugui.Update(func(ctx *debugui.Context) error {
		// Создаём окно с кнопкой
		ctx.Window("Tools", image.Rect(10, 10, 210, 100), func(layout debugui.ContainerLayout) {
			ctx.Button("Click Me").On(func() {
				fmt.Println("Кнопка нажата!")
			})
		})
		return nil
	}); err != nil {
		return true
	}

	return false
}

// ============================================================
// DRAW
// ============================================================

func (e *EditorMode) Draw(screen *ebiten.Image, _ *kamera.Camera) {
	screen.Fill(color.RGBA{20, 20, 30, 255})

	screenW, screenH := screen.Bounds().Dx(), screen.Bounds().Dy()

	// ===== ВИДИМЫЕ ГРАНИЦЫ =====
	worldLeft := e.camX
	worldTop := e.camY
	worldRight := e.camX + float64(screenW)/e.zoom
	worldBottom := e.camY + float64(screenH)/e.zoom

	startX := int(math.Floor(worldLeft / CellSize))
	startY := int(math.Floor(worldTop / CellSize))
	endX := int(math.Ceil(worldRight / CellSize))
	endY := int(math.Ceil(worldBottom / CellSize))

	// ===== СЕТКА =====
	gridColor := color.RGBA{60, 60, 80, 255}

	for x := startX; x <= endX; x++ {
		screenX := float32((float64(x)*CellSize - e.camX) * e.zoom)
		vector.StrokeLine(screen, screenX, 0, screenX, float32(screenH), 1, gridColor, false)
	}

	for y := startY; y <= endY; y++ {
		screenY := float32((float64(y)*CellSize - e.camY) * e.zoom)
		vector.StrokeLine(screen, 0, screenY, float32(screenW), screenY, 1, gridColor, false)
	}

	// ===== КУБИКИ =====
	for key := range e.grid.Cells {
		screenX := float32((float64(key[0])*CellSize - e.camX) * e.zoom)
		screenY := float32((float64(key[1])*CellSize - e.camY) * e.zoom)
		size := float32(CellSize * e.zoom)

		vector.FillRect(screen, screenX, screenY, size, size, color.RGBA{200, 50, 50, 255}, true)
	}

	// ===== ПОДСВЕТКА КЛЕТКИ =====
	if e.hoverValid {
		screenX := float32((float64(e.hoverX)*CellSize - e.camX) * e.zoom)
		screenY := float32((float64(e.hoverY)*CellSize - e.camY) * e.zoom)
		size := float32(CellSize * e.zoom)

		vector.StrokeRect(screen, screenX, screenY, size, size, 2, color.RGBA{255, 255, 0, 255}, false)
	}

	// Рисуем UI поверх всего
	e.debugui.Draw(screen)
}

func (e *EditorMode) Tag() string {
	return "editor"
}

func (e *EditorMode) IsActive() bool {
	return true
}
