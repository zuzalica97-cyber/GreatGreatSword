package editor

// ============================================================
// СЕТКА РЕДАКТОРА
// ============================================================

var commonTimer float64 = 0.1

const CellSize = 100.0

// CellKey - ключ клетки (x, y в клетках)
type CellKey [2]int

// Grid - сетка редактора
type Grid struct {
	// Поставленные кубики
	Cells map[CellKey]bool

	// Размеры мира в клетках (для сетки)
	WorldWidth, WorldHeight int
}

func NewGrid(worldWidth, worldHeight int) *Grid {
	return &Grid{
		Cells:       make(map[CellKey]bool),
		WorldWidth:  worldWidth,
		WorldHeight: worldHeight,
	}
}

// Toggle - ставит/убирает кубик
func (g *Grid) Toggle(cx, cy int) {
	if commonTimer > 0 {
		commonTimer -= 1.0 / 60.0
		return
	} else {
		commonTimer = 0.15
	}
	key := CellKey{cx, cy}
	if g.Cells[key] {
		delete(g.Cells, key)
	} else {
		g.Cells[key] = true
	}
}

// Has - есть ли кубик
func (g *Grid) Has(cx, cy int) bool {
	return g.Cells[CellKey{cx, cy}]
}

// WorldToCell - мировые координаты → клетка
func WorldToCell(worldX, worldY float64) (int, int) {
	return int(worldX / CellSize), int(worldY / CellSize)
}
