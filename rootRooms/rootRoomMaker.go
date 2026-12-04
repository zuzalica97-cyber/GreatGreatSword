package rootrooms

import (
	"great-sword/game"
	enemy "great-sword/game/Enemy"
	"great-sword/game/hitboxes"
	"great-sword/game/objects"
	gameW "great-sword/game/world"
)

func RoomSpechal(world *gameW.World, manager *hitboxes.CollisionManager) *game.EntityManager {
	// ===== 1. СНАЧАЛА КОМНАТА =====
	card := game.NewRoomCard()
	card.AddEnemy("litelHaiter", 700, 200)

	walls := []game.XYWals{
		// Верхняя стена комнаты
		{X: 0, Y: 0, Horizontal: true, Long: 10},

		// Нижняя стена комнаты
		{X: 0, Y: 2000, Horizontal: true, Long: 20},

		// Левая стена комнаты
		{X: 0, Y: 0, Horizontal: false, Long: 20},

		{X: 1000, Y: 0, Horizontal: false, Long: 10},

		// Правая стена комнаты
		{X: 2000, Y: 1000, Horizontal: false, Long: 10},

		{X: 1000, Y: 1000, Horizontal: true, Long: 10},
	}

	gameRoom := game.NewRoom(0, 0, 1500, 1500, card, manager, walls)
	world.AddEntity(gameRoom) // ← ПЕРВОЙ

	// ===== 4. МЕНЕДЖЕР СУЩНОСТЕЙ =====
	em := game.NewEntityManager()
	em.RegisterEnemyType("berserk", func(x, y float64) game.Enemy {
		return enemy.SpawnBreserk(x, y, manager, em)
	})
	em.RegisterEnemyType("pathetic", func(x, y float64) game.Enemy {
		return enemy.SpawnPathetic(x, y, manager)
	})
	em.RegisterEnemyType("bastard", func(x, y float64) game.Enemy {
		return enemy.SpawnBastard(x, y, manager)
	})
	em.RegisterEnemyType("litelHaiter", func(x, y float64) game.Enemy {
		return enemy.SpawnLitelHaiter(x, y, manager)
	})
	em.RegisterObjectType("redBox", func(x, y float64) game.Object {
		return objects.SpawnRedBox(x, y, manager)
	})

	world.AddEntity(em)

	em.SpawnFromRoom(gameRoom)

	return em

}
