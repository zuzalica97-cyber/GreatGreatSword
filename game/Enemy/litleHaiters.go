package enemy

import (
	"great-sword/game"
	enemyabilities "great-sword/game/abilities/enemyAbilities"
	"great-sword/game/hitboxes"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/setanarut/kamera/v2"
)

var _ game.Enemy = (*OneBastard)(nil)
var _ game.Entity = (*OneBastard)(nil)
var _ hitboxes.HitBoxer = (*OneBastard)(nil)
var _ enemyabilities.EnemyUser = (*OneBastard)(nil)

// ============================================================
// ОСНОВНАЯ СТРУКТУРА ВРАГА
// ============================================================

type OnelitelHaiter struct {
	*BaseEnemy
	Abilities []enemyabilities.EnemyAbility
	oldSpeed  float64
}

// ============================================================
// КОНСТРУКТОР
// ============================================================

// ============================================================
// СОЗДАНИЕ ВРАГА
// ============================================================

func SpawnLitelHaiter(x, y float64, manager *hitboxes.CollisionManager) *OneBastard {
	enemy := &OneBastard{
		BaseEnemy: NewBaseEnemy(
			x, y,
			45,                             // size
			50,                             // health
			5,                              // damage
			350,                            // baseSpeed
			450,                            // maxSpeed
			0.5,                            // чем ближе к 1, тем дольше скользит
			90.0,                           // как быстро разгоняется
			color.RGBA{130, 130, 130, 255}, //ДЗ нужно поравить силу ооталкивания чтобы тяжёлые обьекты легко отталкивали лёгкие а то аура мешает
			50,
			1,
			"litelHaiter",
			180.0, // 360 градусов в секунду
			550.0, // ускорение
			750.0, // замедление
			0.3,   // плавность
		),
		oldSpeed: 0,
	}

	enemy.Abilities = append(enemy.Abilities,
		enemyabilities.NewDashAbility(150, 400, 2, 0.5),
		enemyabilities.NewFleeAbility(600, enemy.MaxSpeed, 400, 300),
		enemyabilities.NewShootAbility(400, 5, 5, 2),
	)

	if manager != nil {
		manager.AddObject(enemy)
	}

	return enemy
}

// ============================================================
// ОБНОВЛЕНИЕ
// ============================================================

func (enemy *OnelitelHaiter) Update(worldView game.WorldView, manager *hitboxes.CollisionManager) bool {
	dt := 1.0 / 60.0

	playerX, playerY := getPlayerPosition(worldView)

	// === УСТАНОВКА ЦЕЛИ ===
	enemy.SetTarget(playerX, playerY)

	// === ОБНОВЛЕНИЕ СПОСОБНОСТЕЙ ===
	enemy.CurrentSpeed = enemy.Speed

	for _, ability := range enemy.Abilities {
		ability.Activate(enemy, worldView)
		ability.Update(enemy, dt, manager)
	}

	// === ОБНОВЛЕНИЕ ЭФФЕКТОВ ===
	enemy.UpdateEffects(dt)

	enemy.StMovment(dt)

	// === КУЛДАУН (ОТТАЛКИВАНИЕ) ===
	if enemy.CooldownActive {
		enemy.CurrentSpeed = -enemy.CurrentSpeed / 3
	}

	return false
}

// ============================================================
// ОТРИСОВКА
// ============================================================

func (b *OnelitelHaiter) Draw(screen *ebiten.Image, camera *kamera.Camera) {

	b.StDraw(screen, camera)

}

// ============================================================
// ИНТЕРФЕЙС game.Entity
// ============================================================

func (b *OnelitelHaiter) Tag() string {

	return b.TagName
}

func (b *OnelitelHaiter) IsActive() bool {
	return true
}
