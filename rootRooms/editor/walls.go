package editor

import (
	"great-sword/game/objects"
	"math/rand"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
)

func CreateWallWithParams(x, y float64, b *Brush, long int, gorizontal bool) []Drawable {
	var DrawblSice []Drawable

	anti := 1
	if long < 0 {
		anti = -1
		long = -long
	}

	randID := strconv.Itoa(rand.Intn(900) + 100)

	b.Register("wall", func(x, y float64) Drawable {
		return objects.SpawnOnePiceWall(x, y, nil, randID)
	})

	b.Select("wall")

	// ВАЖНО: включаем начальную клетку (i = 0)
	for i := 0; i <= long; i++ {
		if gorizontal {
			DrawblSice = append(DrawblSice, b.Place(x+float64(i*100*anti), y))
		} else {
			DrawblSice = append(DrawblSice, b.Place(x, y+float64(i*100*anti)))
		}
	}

	b.Remow("wall")
	b.Select("Wall")

	return DrawblSice
}

// HandleWallDrag - обрабатывает протягивание стены
// Вызывается каждый кадр, пока выбран "Wall"
// Возвращает true, если стена была создана (нужно обновить PlacedObjs)
func (e *EditorMode) HandleWallDrag() []Drawable {
	mx, my := ebiten.CursorPosition()

	// Переводим экранные координаты в клетки
	worldX := e.camX + float64(mx)/e.zoom
	worldY := e.camY + float64(my)/e.zoom
	cellX, cellY := WorldToCell(worldX, worldY)

	// ===== НАЧАЛО ПРОТЯГИВАНИЯ =====
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && !e.wallDragging {
		// Запоминаем начальную клетку
		e.wallDragging = true
		e.wallStartX = cellX
		e.wallStartY = cellY
		return nil
	}

	// ===== КОНЕЦ ПРОТЯГИВАНИЯ =====
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && e.wallDragging {
		e.wallDragging = false

		// Финальная клетка
		endX := cellX
		endY := cellY

		// ===== ВЫЧИСЛЯЕМ ПАРАМЕТРЫ =====
		dx := endX - e.wallStartX
		dy := endY - e.wallStartY

		var long int
		var gorizontal bool

		if dx == 0 {
			// Финальная клетка на той же вертикали → горизонтальная
			// Длина = смещение по Y (может быть отрицательной)
			long = dy
			gorizontal = true
		} else {
			// Финальная клетка смещена по X → вертикальная
			// Длина = смещение по X (может быть отрицательной)
			long = dx
			gorizontal = false
		}

		// ===== СОЗДАЁМ СТЕНУ =====
		wallPieces := CreateWallWithParams(
			float64(e.wallStartX)*CellSize,
			float64(e.wallStartY)*CellSize,
			e.Brush,
			long,
			!gorizontal,
		)

		return wallPieces
	}

	return nil
}
