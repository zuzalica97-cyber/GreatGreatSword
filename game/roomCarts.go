package game

// ============================================================
// КАРТОЧКА КОМНАТЫ
// ============================================================
// RoomCard - карточка комнаты
type RoomCard struct {
	Enemies       []EnemySpawn
	Objects       []ObjectSpawn
	WalsPositions []XYWals
}

// EnemySpawn - данные о спавне одного врага
type EnemySpawn struct {
	EnemyType string  // "berserk", "pathetic", "hater"
	X, Y      float64 // координаты спавна
}

// для обьектов
type ObjectSpawn struct {
	ObjectType string
	X, Y       float64 // координаты спавна
}

func NewRoomCard() *RoomCard {
	return &RoomCard{
		Enemies: make([]EnemySpawn, 0),
		Objects: make([]ObjectSpawn, 0),
	}
}

// AddEnemy - добавляет врага в карточку
func (rc *RoomCard) AddEnemy(enemyType string, x, y float64) {
	rc.Enemies = append(rc.Enemies, EnemySpawn{
		EnemyType: enemyType,
		X:         x,
		Y:         y,
	})
}

// AddEnemy - добавляет врага в карточку
func (rc *RoomCard) AddObject(objectType string, x, y float64) {
	rc.Objects = append(rc.Objects, ObjectSpawn{
		ObjectType: objectType,
		X:          x,
		Y:          y,
	})
}
