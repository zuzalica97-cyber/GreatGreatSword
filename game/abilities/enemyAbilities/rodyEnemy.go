package enemyabilities

import (
	"great-sword/game"
	"great-sword/game/hitboxes"
)

var _ EnemyAbility = (*RodyAbility)(nil)

type RodyAbility struct {
	Active        bool
	ActivatedFlad bool
	Timer         float64
	Cooldown      float64
	CooldownMax   float64
	Tag           string
	Manager       *game.EntityManager
}

func NewRodyAbility(coolDown float64, tag string, manager *game.EntityManager) *RodyAbility {
	return &RodyAbility{
		Active:      false,
		CooldownMax: coolDown,
		Tag:         tag,
		Manager:     manager,
	}
}

func (d *RodyAbility) Name() string { return "Rody" }

func (d *RodyAbility) Update(enemy EnemyUser, dt float64, manager *hitboxes.CollisionManager) bool {
	if d.Cooldown > 0 {
		d.Cooldown -= dt
	}

	if !d.ActivatedFlad {
		return false
	}

	d.ActivatedFlad = false

	x, y := enemy.GetPosition()

	d.Manager.SpawnEnemy(d.Tag, x, y)

	return false
}

func (d *RodyAbility) Activate(enemy EnemyUser, world game.WorldView) bool {
	if d.Cooldown > 0 {
		return false
	}
	d.Cooldown = d.CooldownMax

	d.ActivatedFlad = true

	return false
}

func (d *RodyAbility) IsActive() bool { return d.Active }

func (d *RodyAbility) GetCooldown() float64 { return d.Cooldown }

func (d *RodyAbility) SetCooldown(value float64) { d.Cooldown = value }
