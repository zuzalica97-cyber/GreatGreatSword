package game

import (
	"great-sword/game/hitboxes"
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/setanarut/kamera/v2"
)

// ============================================================
// КОМНАТА
// ============================================================

// Room - структура комнаты
// Размеры кратны 50 и больше 0.
// Координаты — положение комнаты в мире (относительно нуля).
type Room struct {
	// Позиция комнаты в мире (левый верхний угол)
	X, Y float64

	// Размеры комнаты (кратны 50, больше 0)
	Width, Height float64

	// Карточка комнаты (что внутри)
	Card *RoomCard

	Active bool

	Walls []*hitboxes.Wall

	ID string
}

// NewRoom - создаёт комнату с проверкой размеров
func NewRoom(x, y, width, height float64, card *RoomCard, manager *hitboxes.CollisionManager) *Room {
	// Проверка: размеры кратны 50 и больше 0
	if width <= 0 || height <= 0 {
		panic("размеры комнаты должны быть больше 0")
	}
	if int(width)%50 != 0 || int(height)%50 != 0 {
		panic("размеры комнаты должны быть кратны 50")
	}

	r := &Room{
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
		Card:   card,
		Active: true,
		ID:     "room" + string(rand.Intn(1000)),
	}

	for _, i := range r.CreateWalls(100) {
		manager.AddObject(i)
		r.Walls = append(r.Walls, i)
	}

	return r

}

// ============================================================
// ПРОВЕРКИ
// ============================================================

// Contains - проверяет, находится ли точка внутри комнаты
func (r *Room) Contains(px, py float64) bool {
	return px >= r.X && px <= r.X+r.Width &&
		py >= r.Y && py <= r.Y+r.Height
}

// ClampPosition - ограничивает позицию внутри комнаты
func (r *Room) ClampPosition(px, py, size float64) (float64, float64) {
	if px < r.X {
		px = r.X
	}
	if px > r.X+r.Width-size {
		px = r.X + r.Width - size
	}
	if py < r.Y {
		py = r.Y
	}
	if py > r.Y+r.Height-size {
		py = r.Y + r.Height - size
	}
	return px, py
}

// GetBounds - возвращает границы комнаты
func (r *Room) GetBounds() (minX, minY, maxX, maxY float64) {
	return r.X, r.Y, r.X + r.Width, r.Y + r.Height
}

// ============================================================
// СТЕНЫ
// ============================================================

// CreateWalls - создаёт 4 стены вокруг комнаты
func (r *Room) CreateWalls(thickness float64) []*hitboxes.Wall {
	walls := make([]*hitboxes.Wall, 0)

	// Левая стена
	walls = append(walls, hitboxes.NewWall(
		r.X-thickness, r.Y-thickness,
		thickness, r.Height+thickness*2,
	))

	// Правая стена
	walls = append(walls, hitboxes.NewWall(
		r.X+r.Width, r.Y-thickness,
		thickness, r.Height+thickness*2,
	))

	// Верхняя стена
	walls = append(walls, hitboxes.NewWall(
		r.X-thickness, r.Y-thickness,
		r.Width+thickness*2, thickness,
	))

	// Нижняя стена
	walls = append(walls, hitboxes.NewWall(
		r.X-thickness, r.Y+r.Height,
		r.Width+thickness*2, thickness,
	))

	return walls
}

// ============================================================
// Функции для Entity
// ============================================================

// Update - комната не обновляется (она статична)
func (r *Room) Update(world WorldView, manager *hitboxes.CollisionManager) bool {
	return false
}

// Tag - тег для поиска
func (r *Room) Tag() string {
	return "room"
}

// IsActive - комната всегда активна
func (r *Room) IsActive() bool {
	return true
}

// Draw - рисует пол и стены комнаты
func (r *Room) Draw(screen *ebiten.Image, camera *kamera.Camera) {
	// ===== ПОЛ (серый) =====
	vector.FillRect(
		screen,
		float32(r.X-camera.X),
		float32(r.Y-camera.Y),
		float32(r.Width),
		float32(r.Height),
		color.RGBA{80, 80, 80, 255}, // серый пол
		true,
	)

	// ===== СТЕНЫ (красные) =====

	for _, w := range r.Walls {
		// Левая стена
		vector.FillRect(
			screen,
			float32(w.X-camera.X),
			float32(w.Y-camera.Y),
			float32(w.Width),
			float32(w.Height),
			color.RGBA{200, 0, 0, 255},
			true,
		)
	}

}
