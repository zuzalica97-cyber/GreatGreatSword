package editor

import (
	"fmt"
	"great-sword/game"
	enemy "great-sword/game/Enemy"
	"great-sword/game/hitboxes"
	"great-sword/game/objects"
	"image"
	"image/color"
	"math"

	"github.com/ebitengine/debugui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/setanarut/kamera/v2"
)

// Drawable - объект, который можно ставить и рисовать в редакторе
// Враг, стена, коробка — все реализуют этот интерфейс
type Drawable interface {
	Draw(screen *ebiten.Image, camera *kamera.Camera)
	Tag() string
	SetPosition(x, y float64)
	GetPosition() (x float64, y float64)
}

// ============================================================
// EDITOR MODE
// ============================================================

type EditorMode struct {
	camera *kamera.Camera

	camX, camY float64
	zoom       float64

	standartCooldownTimer float64
	CooldownTimer         float64

	grid *Grid

	hoverX, hoverY int
	hoverValid     bool

	Brush      *Brush
	PlacedObjs []Drawable // ← поставленные объекты (только для отрисовки)

	// Состояние протягивания стены
	wallDragging bool // идёт ли протягивание
	wallStartX   int  // начальная клетка X
	wallStartY   int  // начальная клетка Y

	debugui debugui.DebugUI
}

func NewEditorMode(camera *kamera.Camera) *EditorMode {
	e := &EditorMode{
		camera:                camera,
		camX:                  0,
		camY:                  0,
		zoom:                  1.0,
		standartCooldownTimer: 0.5,
		grid:                  NewGrid(50, 50), // 50x50 клеток = 5000x5000 пикселей
		Brush:                 NewBrush(),
		PlacedObjs:            make([]Drawable, 0),
	}

	// ===== РЕГИСТРАЦИЯ ПРОТОТИПОВ =====
	// Пример: коробка
	e.Brush.Register("box", func(x, y float64) Drawable {
		return objects.SpawnRedBox(x, y, nil) // ← используем готовый объект
	})

	// Пример: враг
	e.Brush.Register("berserk", func(x, y float64) Drawable {
		return enemy.SpawnBreserk(x, y, nil, nil) // ← готовый враг
	})

	e.Brush.Register("pathetic", func(x, y float64) Drawable {
		return enemy.SpawnPathetic(x, y, nil)
	})

	e.Brush.Register("oneWall", func(x, y float64) Drawable {
		return objects.SpawnOneWall(x, y, nil)
	})

	e.Brush.Register("Wall", func(x, y float64) Drawable {
		return nil
	})

	return e
}

// ============================================================
// UPDATE
// ============================================================

func (e *EditorMode) Update(world game.WorldView, manager *hitboxes.CollisionManager) bool {
	dt := 1.0 / 60.0

	if e.CooldownTimer > 0 {
		e.CooldownTimer -= dt
	}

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

	// ===== UI =====
	if _, err := e.debugui.Update(func(ctx *debugui.Context) error {
		ctx.Window("Tools", image.Rect(10, 10, 250, 400), func(layout debugui.ContainerLayout) {
			// Список прототипов
			ctx.Loop(len(e.Brush.Prototypes), func(i int) {

				// Захватываем переменную цикла
				idx := i
				proto := e.Brush.Prototypes[idx]

				if e.CooldownTimer > 0 {
					return
				}
				ctx.Button(proto.Name).On(func() {
					e.Brush.Select(proto.Name) // ← выбираем кисть
					fmt.Println("Выбран:", proto.Name)
					fmt.Println("тикущяя кисть:", e.Brush.Current.Name)
					e.CooldownTimer = e.standartCooldownTimer
				})
			})
		})
		return nil
	}); err != nil {
		return true
	}

	if e.CooldownTimer > 0 {
		return false
	}

	if e.Brush.Current != nil && e.Brush.Current.Name == "Wall" {
		if pieces := e.HandleWallDrag(); pieces != nil {
			e.PlacedObjs = append(e.PlacedObjs, pieces...)
		}
		return false
	}

	// ===== КЛИК ПО СЕТКЕ =====
	mx, my := ebiten.CursorPosition()

	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		worldX := e.camX + float64(mx)/e.zoom
		worldY := e.camY + float64(my)/e.zoom
		cellX, cellY := WorldToCell(worldX, worldY)
		e.CooldownTimer = e.standartCooldownTimer

		for i := 0; i < len(e.PlacedObjs); i++ {
			obj := e.PlacedObjs[i]
			x, y := obj.GetPosition()

			if cellX*CellSize == int(x) && cellY*CellSize == int(y) {
				if obj.Tag()[:4] == "wall" {
					for i := 0; i < len(e.PlacedObjs); {
						fmt.Println(e.PlacedObjs[i].Tag())
						if e.PlacedObjs[i].Tag()[:7] == obj.Tag()[:7] {
							e.PlacedObjs = append(e.PlacedObjs[:i], e.PlacedObjs[i+1:]...)
						} else {
							i++
						}
					}
					return false
				}
				e.PlacedObjs = append(e.PlacedObjs[:i], e.PlacedObjs[i+1:]...)
				fmt.Println(66666)
				return false
			}
		}

		// Ставим объект
		if obj := e.Brush.Place(
			float64(cellX)*CellSize,
			float64(cellY)*CellSize,
		); obj != nil {
			e.PlacedObjs = append(e.PlacedObjs, obj)
		}
	}

	return false
}

// ============================================================
// DRAW
// ============================================================

func (e *EditorMode) Draw(screen *ebiten.Image, _ *kamera.Camera) {
	screen.Fill(color.RGBA{20, 20, 30, 255})

	e.camera.ZoomFactor = e.zoom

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

	for _, drawlr := range e.PlacedObjs {
		drawlr.Draw(screen, e.camera)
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
