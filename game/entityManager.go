package game

import (
	"great-sword/game/hitboxes"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/setanarut/kamera/v2"
)

type EntityManager struct {
	// Все сущности
	entities []Entity
	objects  []Object

	// Враги (отдельный слайс для быстрого доступа)
	enemies []Enemy

	spawners       map[string]func(x, y float64) Enemy  // ← реестр функций спавна врагов
	objectSpawners map[string]func(x, y float64) Object // ← для обьектов

	// Игрок
	player Player
}

func NewEntityManager() *EntityManager {
	return &EntityManager{
		entities: make([]Entity, 0),
		enemies:  make([]Enemy, 0),
		objects:  make([]Object, 0),

		spawners:       make(map[string]func(x float64, y float64) Enemy),
		objectSpawners: make(map[string]func(x float64, y float64) Object),
	}
}

// ============================================================
// ДОБАВЛЕНИЕ
// ============================================================

// RegisterEnemyType - регистрирует тип врага (вызывается из main)
func (em *EntityManager) RegisterEnemyType(name string, spawner func(x, y float64) Enemy) {
	em.spawners[name] = spawner
}

// SpawnEnemy - создаёт врага по типу
func (em *EntityManager) SpawnEnemy(enemyType string, x, y float64) {
	spawner, ok := em.spawners[enemyType]
	if !ok {
		log.Printf("Неизвестный тип врага: %s", enemyType)
		return
	}

	enemy := spawner(x, y)
	if enemy == nil {
		return
	}

	em.enemies = append(em.enemies, enemy)
	em.entities = append(em.entities, enemy)
}

// RegisterObjectType - регистрирует тип объекта
func (em *EntityManager) RegisterObjectType(name string, spawner func(x, y float64) Object) {
	em.objectSpawners[name] = spawner
}

// SpawnObject - создаёт объект по типу
func (em *EntityManager) SpawnObject(objectType string, x, y float64) {
	spawner, ok := em.objectSpawners[objectType]
	if !ok {
		log.Printf("Неизвестный тип объекта: %s", objectType)
		return
	}

	obj := spawner(x, y)
	if obj == nil {
		return
	}

	em.objects = append(em.objects, obj)
	em.entities = append(em.entities, obj)
}

// AddPlayer - добавляет игрока
func (em *EntityManager) AddPlayer(player Player) {
	em.player = player
	em.entities = append(em.entities, player)

}

// SpawnFromRoom - спавнит всех врагов из карточки комнаты
func (em *EntityManager) SpawnFromRoom(room *Room) {
	for _, spawn := range room.Card.Enemies {
		// Координаты относительно комнаты
		worldX := room.X + spawn.X
		worldY := room.Y + spawn.Y
		em.SpawnEnemy(spawn.EnemyType, worldX, worldY)
	}

	// Объекты
	for _, spawn := range room.Card.Objects {
		worldX := room.X + spawn.X
		worldY := room.Y + spawn.Y
		em.SpawnObject(spawn.ObjectType, worldX, worldY)
	}
}

// ============================================================
// ОБНОВЛЕНИЕ
// ============================================================

func (em *EntityManager) Update(world WorldView, manager *hitboxes.CollisionManager) bool {

	// 1. Обновляем игрока
	if em.player != nil {
		em.player.Update(world, manager)
	}

	if em.enemies != nil {

		// 2. Обновляем врагов
		for i := 0; i < len(em.enemies); i++ {
			enemy := em.enemies[i]

			// Если враг мёртв — удаляем его из всех систем
			if !enemy.IsActive() || enemy.GetHealth() <= 0 {
				em.RemoveEnemy(i, manager)
				i--
				continue
			}
			enemy.StUpdateCoolDown(1.0/60.0, world, manager)

			enemy.Update(world, manager)
		}
	}

	// 3. Объекты
	for i := 0; i < len(em.objects); i++ {
		obj := em.objects[i]

		// Если объект уничтожен — удаляем
		if !obj.IsActive() {
			em.removeObject(i, manager)
			i--
			continue
		}

		obj.Update(world, manager)
	}

	return false
}

// ============================================================
// УДАЛЕНИЕ
// ============================================================

// removeEnemy - удаляет врага из всех систем
func (em *EntityManager) RemoveEnemy(index int, manager *hitboxes.CollisionManager) {
	enemy := em.enemies[index]
	// 2. Вызываем OnDeath (счёт, буст и т.д.)
	enemy.OnDeath(manager, enemy)
	// 3. Удаляем из слайса врагов
	em.enemies = append(em.enemies[:index], em.enemies[index+1:]...)
	em.entities = append(em.entities[:index], em.entities[index+1:]...)
}

// removeObject - удаляет объект из всех систем
func (em *EntityManager) removeObject(index int, manager *hitboxes.CollisionManager) {
	obj := em.objects[index]
	// Вызываем OnDestroy (удаление из коллизий)
	obj.OnDestroy(manager)
	// Удаляем из слайса объектов
	em.objects = append(em.objects[:index], em.objects[index+1:]...)

	// Удаляем из общего слайса сущностей
	for i, e := range em.entities {
		if e == obj {
			em.entities = append(em.entities[:i], em.entities[i+1:]...)
			break
		}
	}
}

func (em *EntityManager) RemoveAllEnemy(manager *hitboxes.CollisionManager) {
	for i := 0; i < len(em.enemies); i++ {
		enemy := em.enemies[i]
		enemy.OnDeath(manager, enemy)
	}

	// Удаляем только врагов из entities, а не всё
	filtered := make([]Entity, 0, len(em.entities))
	for _, e := range em.entities {
		if _, isEnemy := e.(Enemy); !isEnemy {
			filtered = append(filtered, e)
		}
	}
	em.entities = filtered
	em.enemies = make([]Enemy, 0)
}

// ============================================================
// ОТРИСОВКА
// ============================================================

func (em *EntityManager) Draw(screen *ebiten.Image, camera *kamera.Camera) {
	for _, entity := range em.entities {

		if drawler, ok := entity.(Drawler); ok {
			drawler.Draw(screen, camera)
		}

	}
}

// ============================================================
// ПОИСК
// ============================================================

func (em *EntityManager) GetEnemies() []Enemy {
	return em.enemies
}

func (em *EntityManager) GetObjects() []Object {
	return em.objects
}

func (em *EntityManager) GetPlayer() Player {
	return em.player
}

func (em *EntityManager) IsActive() bool {
	return true
}

func (em *EntityManager) CollEntity() int {
	return len(em.spawners)
}

func (em *EntityManager) Tag() string {
	return "EntityManager"
}
