package enemy

import (
	"great-sword/game"
	movmentcommon "great-sword/game/Enemy/movmentCommon"
	"great-sword/game/common"
	"great-sword/game/effects"
	"great-sword/game/hitboxes"
	"great-sword/game/player"
	"great-sword/game/weapons"
	"log"
	"math/rand"
	"reflect"

	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/setanarut/kamera/v2"
)

var _ weapons.WeaponUser = (*BaseEnemy)(nil)
var _ hitboxes.EffectUser = (*BaseEnemy)(nil)
var _ hitboxes.HitBoxer = (*BaseEnemy)(nil)
var _ hitboxes.LetterReceiver = (*BaseEnemy)(nil)
var _ hitboxes.LetterSender = (*BaseEnemy)(nil) // проверяем, что реализует интерфейс

// ============================================================
// БАЗОВАЯ СТРУКТУРА ВРАГА
// ============================================================

type BaseEnemy struct {
	// Позиция
	X, Y float64

	// Размер
	Size int

	// Характеристики
	Health   float64
	Damage   int
	Speed    float64
	MaxSpeed float64

	// Состояния
	Active           bool
	CooldownActive   bool
	CooldownTimer    float64
	CooldownDuration float64

	// Цвет
	Color color.RGBA

	// Уникальный ID
	Index int

	// Цель (игрок)
	TargetX, TargetY float64
	TargetDistance   float64

	// Скорость
	SpeedX, SpeedY float64
	CurrentSpeed   float64

	Friction, Acceleration float64

	DirectionX, DirectionY float64

	// Вес объекта (чем больше, тем сложнее сдвинуть)
	Weight float64

	// Плотность объекта (0.0 - 1.0)
	// 0.0 = проницаемый, 1.0 = твёрдый (стена)
	Density float64

	// Тег
	TagName string

	HasAuraField        bool // имеет ли ауру
	AffectedByAuraField bool // реагирует ли на чужую ауру

	EffectsManagerEnemy *effects.EffectManager
	Effects             []hitboxes.Effect // список активных эффектов

	Rotation *RotationComponent

	// Письма (для системы писем)
	Letters []*hitboxes.Letter

	// Сила вращения
	RotationForce     float64 // текущая сила вращения (0.0 - 10.0)
	RotationDirection float64 // -1 = влево, 0 = стоит, 1 = вправо
	AngularVelocity   float64 // текущая угловая скорость (для инерции)

	weapon []weapons.Weapon
}

// ============================================================
// КОНСТРУКТОР
// ============================================================

func NewBaseEnemy(x, y float64, size int, health float64, damage int, speed, maxSpeed, friction, acceleration float64, color color.RGBA, weight, density float64, tag string, rotSpeed, aceleration, deceleration, smooth float64) *BaseEnemy {
	b := &BaseEnemy{
		X:                   x,
		Y:                   y,
		Size:                size,
		Health:              health,
		Damage:              damage,
		Speed:               speed,
		MaxSpeed:            maxSpeed,
		Friction:            friction,
		Acceleration:        acceleration,
		Active:              true,
		Color:               color,
		Weight:              weight,
		Density:             density,
		CooldownDuration:    2.0,
		HasAuraField:        true,
		AffectedByAuraField: true,
		Rotation:            NewRotationComponent(rotSpeed, acceleration, deceleration, smooth),
	}

	b.TagName = tag + string(rand.Intn(1000))

	return b

}

// ============================================================
// УДАЛЁННЫЕ ФУНКЦИИ (теперь в BaseEnemy):
// - GetPosition / SetPosition
// - GetSpeed / SetSpeed
// - GetSpeedXY / SetSpeedXY
// - IsMoving
// - ApplyPush
// - GetTarget / SetTarget / GetTargetDistance
// - GetAABB / GetHitBoxID
// - IsActive / IsStatic
// - Tag
// - GetHealth / SetHealth / TakeDamage
// - MoveTowardsTarget
// - ActivateCooldown / UpdateCooldown
// ============================================================

// ============================================================
// ОСТАВЛЕННЫЕ ФУНКЦИИ (специфичные для этого врага)
// ============================================================

// ============================================================
// МЕТОДЫ ДЛЯ РАБОТЫ С ПОЗИЦИЕЙ
// ============================================================

func (b *BaseEnemy) GetPosition() (float64, float64) {
	return b.X, b.Y
}

func (b *BaseEnemy) SetPosition(x, y float64) {
	b.X = x
	b.Y = y
}

func (b *BaseEnemy) GetSize() int {
	return b.Size
}
func (b *BaseEnemy) SetSize(size int) {
	b.Size = size
}

// ============================================================
// МЕТОДЫ ДЛЯ РАБОТЫ СО СКОРОСТЬЮ
// ============================================================

func (b *BaseEnemy) GetSpeed() float64 {
	return b.CurrentSpeed
}

func (b *BaseEnemy) SetSpeed(speed float64) {
	b.CurrentSpeed = speed
}

func (b *BaseEnemy) GetSpeedXY() (float64, float64) {
	return b.SpeedX, b.SpeedY
}

func (b *BaseEnemy) SetSpeedXY(vx, vy float64) {
	b.SpeedX = vx
	b.SpeedY = vy
}

// ============================================================
// МЕТОДЫ ДЛЯ РАБОТЫ С ЦЕЛЬЮ
// ============================================================

func (b *BaseEnemy) GetTarget() (float64, float64) {
	return b.TargetX, b.TargetY
}

func (b *BaseEnemy) GetTargetDistance() float64 {
	return b.TargetDistance
}

func (b *BaseEnemy) SetTarget(x, y float64) {
	b.TargetX = x
	b.TargetY = y
	dx := x - b.X
	dy := y - b.Y
	b.TargetDistance = math.Sqrt(dx*dx + dy*dy)
}

func (b *BaseEnemy) GetTargetDirecton() (targetX, targetY float64) {
	return b.TargetX, targetY
}

func (b *BaseEnemy) SetTargetDirecton(targetX, targetY float64) {
	b.TargetX = targetX
	b.TargetY = targetY
}

// ============================================================
// МЕТОДЫ ДЛЯ РАБОТЫ С НАПРАВЛЕНИЕМ
// ============================================================

// GetDirection - возвращает текущее направление движения врага
// Если враг не двигается, возвращает (0, 0)
func (b *BaseEnemy) GetDirection() (float64, float64) {
	return b.DirectionX, b.DirectionY
}

// SetDirection - устанавливает направление движения
func (b *BaseEnemy) SetDirection(x, y float64) {
	b.DirectionX = x
	b.DirectionY = y
}

// UpdateDirection - обновляет направление к цели
// Вычисляет направление от текущей позиции к целевой
func (b *BaseEnemy) UpdateDirection(targetX, targetY float64) {
	dx := targetX - b.X
	dy := targetY - b.Y
	distance := math.Sqrt(dx*dx + dy*dy)

	if distance > 0.01 {
		b.DirectionX = dx / distance
		b.DirectionY = dy / distance
	} else {
		b.DirectionX = 0
		b.DirectionY = 0
	}
}

// GetTargetDirection - возвращает направление к цели (без сохранения)
func (b *BaseEnemy) GetTargetDirection(targetX, targetY float64) (float64, float64) {
	dx := targetX - b.X
	dy := targetY - b.Y
	distance := math.Sqrt(dx*dx + dy*dy)

	if distance > 0.01 {
		return dx / distance, dy / distance
	}
	return 0, 0
}

// ============================================================
// РЕАЛИЗАЦИЯ ИНТЕРФЕЙСА LetterSender
// ============================================================

// В враге (получатель)
func (b *BaseEnemy) OnCollision(effects []hitboxes.Effect) {
	for _, effect := range effects {
		b.AddEffect(effect)
	}
}

// ============================================================
// РЕАЛИЗАЦИЯ ИНТЕРФЕЙСА LetterSender (ОТПРАВКА ПИСЕМ)
// ============================================================

func IsPlayerLegInter(obj any) bool {
	// Получаем тип объекта
	objType := reflect.TypeOf(obj)
	if objType == nil {
		return false
	}

	// Получаем тип интерфейса game.PlayerLegInter
	interfaceType := reflect.TypeOf((*game.PlayerLegInter)(nil)).Elem()

	// Проверяем, реализует ли obj этот интерфейс
	return objType.Implements(interfaceType)
}

// GetEffectsForTransfer - возвращает эффекты для передачи
func (b *BaseEnemy) GetEffectsForTransfer(object any) []hitboxes.Effect { //ДЗ у врага отправляется 0 количество эффектов хотя должен быть 1. нужно сделать кулдаун писем для каждого обьекта свой  (можно ударить одноврременно 10). нужно сделать whitelist для писем.
	var clones []hitboxes.Effect
	for _, letter := range b.Letters {

		letter.Deliver(object)

		// Возвращаем клоны эффектов для передачи
		for _, effect := range letter.Effects {
			clones = append(clones, effect.Clone())
		}
	}
	return clones
}

// CanSendEffects - можно ли отправить эффекты сейчас
func (b *BaseEnemy) CanSendEffects(object any) bool {
	if b.Letters == nil {
		return false
	}
	canSand := false
	for _, letter := range b.Letters {
		if letter.CanDeliver(object) && letter.WhiteListLetters(object) {
			canSand = true
		}
	}
	return canSand
}

// OnEffectsSent - вызывается после отправки эффектов
func (b *BaseEnemy) OnEffectsSent() {
	// После отправки очищаем эффекты (или можно оставить)
}

// ============================================================
// МЕТОДЫ ДЛЯ РАБОТЫ С ЭФФЕКТАМИ
// ============================================================

func (b *BaseEnemy) AddEffect(effect hitboxes.Effect) { //Нужно реализовать OnColision прямо в BaseEnemy чтобы всё работало.

	// Проверяем, есть ли уже такой эффект
	for _, e := range b.Effects {
		if e.GetType() == effect.GetType() && e.IsActive() && effect.CanExtend() {
			// Суммируем время
			e.SetDuration(e.GetDuration() + effect.GetDuration()*0.5)
			e.SetTimer(e.GetDuration() * 0.5)
			return
		}
	}

	b.Effects = append(b.Effects, effect)
	effect.Apply(b)
}

func (b *BaseEnemy) RemoveEffect(effectID string) {
	for i, e := range b.Effects {
		if e.GetID() == effectID {
			b.Effects = append(b.Effects[:i], b.Effects[i+1:]...)
			return
		}
	}
}

func (b *BaseEnemy) HasEffect(effectType string) bool {
	for _, e := range b.Effects {
		if e.GetType() == effectType && e.IsActive() {
			return true
		}
	}
	return false
}

// UpdateEffects - обновляет все эффекты врага
// Возвращает true, если есть активные эффекты
func (b *BaseEnemy) UpdateEffects(dt float64) bool {
	hasActive := false
	for i := 0; i < len(b.Effects); i++ {
		effect := b.Effects[i]
		if effect.Update(b, dt) || !effect.IsActive() {
			// Эффект завершён — удаляем
			b.Effects = append(b.Effects[:i], b.Effects[i+1:]...)
			i--
		} else {
			hasActive = true
		}
	}
	return hasActive
}

// ============================================================
// РЕАЛИЗАЦИЯ ИНТЕРФЕЙСА EffectUser (hitboxes.EffectUser)
// ============================================================

func (b *BaseEnemy) GetEffects() []hitboxes.Effect {
	return b.Effects
}

func (b *BaseEnemy) ClearEffects() {
	b.Effects = make([]hitboxes.Effect, 0)
}

func (b *BaseEnemy) GetMaxSpeed() float64 {
	return b.MaxSpeed
}

// ============================================================
// МЕТОДЫ ДЛЯ РАБОТЫ СО ЗДОРОВЬЕМ
// ============================================================

func (b *BaseEnemy) GetHealth() float64 {
	return b.Health
}

func (b *BaseEnemy) SetHealth(health float64) {
	b.Health = health
	if b.Health <= 0 {
		b.Active = false
	}
}

func (b *BaseEnemy) TakeDamage(damage float64) {
	b.Health -= damage
	if b.Health <= 0 {
		b.Active = false
	}
}

func (b *BaseEnemy) GetDamage() float64 {
	return float64(b.Damage)
}

func (b *BaseEnemy) IsActive() bool {
	return b.Active
}

// ============================================================
//МЕТОДЫ ДЛЯ КУЛДАУНА
// ============================================================

func (b *BaseEnemy) ActivateCooldown() {
	b.CooldownActive = true
	b.CooldownTimer = b.CooldownDuration
}

func (b *BaseEnemy) UpdateCooldown(dt float64) {
	if b.CooldownActive {
		b.CooldownTimer -= dt
		if b.CooldownTimer <= 0 {
			b.CooldownActive = false
		}
	}
}

// ============================================================
// МЕТОДЫ ДЛЯ ОТТАЛКИВАНИЯ
// ============================================================

func (b *BaseEnemy) ApplyPush(x, y float64) {
	if math.Abs(x) > 100 || math.Abs(y) > 100 {
		log.Printf("ОГРОМНЫЙ PUSH: x=%.1f, y=%.1f, позиция: (%.1f, %.1f)", x, y, b.X, b.Y)
		x = 100
		y = 100
	}
	b.X += x
	b.Y += y
}

// ============================================================
// РЕАЛИЗАЦИЯ hitboxes.HitBoxer
// ============================================================

func (b *BaseEnemy) GetAABB() (posX, posY, halfW, halfH float64) {
	halfSize := float64(b.Size) / 2
	return b.X + halfSize, b.Y + halfSize, halfSize, halfSize
}

func (b *BaseEnemy) GetHitBoxID() string {

	return b.TagName
}

func (b *BaseEnemy) IsStatic() bool {
	return false
}

// GetWeight - возвращает вес объекта
func (b *BaseEnemy) GetWeight() float64 {
	return b.Weight
}

// GetDensity - возвращает плотность объекта
func (b *BaseEnemy) GetDensity() float64 {
	return b.Density
}

func (b *BaseEnemy) HasAura() bool {
	return b.HasAuraField
}

func (b *BaseEnemy) AffectedByAura() bool {
	return b.AffectedByAuraField
}

// ============================================================
// ИНТЕРФЕЙС game.Entity
// ============================================================

func (b *BaseEnemy) Tag() string {
	return b.TagName
}

// ============================================================
// ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ
// ============================================================

// IsMoving - проверяет, движется ли враг в данный момент
// Возвращает true, если есть скорость по X, Y или общая скорость
func (b *BaseEnemy) IsMoving() bool {
	return b.SpeedX != 0 || b.SpeedY != 0 || b.CurrentSpeed != 0
}

// GetDistToTarget - вычисляет расстояние и вектор до цели (игрока)
// Возвращает:
//   - dist: расстояние до цели
//   - dx, dy: вектор от врага к цели (не нормализованный)
func (b *BaseEnemy) GetDistToTarget() (dist float64, dx float64, dy float64) {
	X, Y := b.GetTarget()

	dx = X - b.X
	dy = Y - b.Y
	dist = math.Sqrt(dx*dx + dy*dy)
	return dist, dx, dy
}

// GetTargetDir - возвращает нормализованное направление к цели (игроку)
// Возвращает:
//   - targetDirX, targetDirY: единичный вектор направления к игроку
//   - если цель не достижима, возвращает (0, 0)
func (b *BaseEnemy) GetTargetDir() (float64, float64) {
	var targetDirX, targetDirY float64

	dist, dx, dy := b.GetDistToTarget()

	if dist > 0.01 {
		targetDirX = dx / dist
		targetDirY = dy / dist
	} else {
		targetDirX, targetDirY = 0, 0
	}
	return targetDirX, targetDirY
}

// EnemySlideMovmentFunc - применяет движение со скольжением к врагу
// Параметры:
//   - friction: коэффициент трения (0.95-0.999) — чем выше, тем дольше скользит
//   - acceleration: скорость разгона (чем выше, тем быстрее разгоняется)
//   - dt: дельта времени (обычно 1/60)
//
// Возвращает:
//   - newSpeed: новая скорость врага
//   - newDirX, newDirY: новое направление движения
func (b *BaseEnemy) EnemySlideMovmentFunc(friction, acceleration, dt float64) (float64, float64, float64) {
	currentDirX, currentDirY := b.GetDirection()

	targetDirX, targetDirY := b.GetTargetDir()

	newSpeed, newDirX, newDirY := movmentcommon.SlideMovement(
		b.CurrentSpeed,
		b.Speed,
		currentDirX, currentDirY,
		targetDirX, targetDirY,
		friction,
		acceleration,
		dt,
	)
	return newSpeed, newDirX, newDirY
}

// RemoveWeaponFromCollision - удаляет оружие врага из менеджера коллизий
func (b *BaseEnemy) RemoveWeaponFromCollision(manager *hitboxes.CollisionManager) {
	if b.weapon != nil && manager != nil {
		for _, w := range b.weapon {
			manager.RemoveObject(w)
			w.RemoveParts(manager)
		}
	}
}

// ============================================================
// РЕАЛИЗАЦИЯ game.WeaponUser ДЛЯ BaseEnemy
// ============================================================

// GetWeapon - возвращает оружие игрока
func (p *BaseEnemy) GetWeapon() weapons.Weapon {
	for i := 0; i < len(p.weapon); i++ {
		if i == len(p.weapon) {
			return p.weapon[i]
		}
	}
	return nil
}

// SetWeapon - устанавливает оружие игроку
func (p *BaseEnemy) SetWeapon(weapon weapons.Weapon) {
	for i := 0; i < len(p.weapon); i++ {
		if i == len(p.weapon) {
			p.weapon[i] = weapon
		}
	}
}

func (p *BaseEnemy) AddWeapon(weapon weapons.Weapon) {
	p.weapon = append(p.weapon, weapon)
}

func (p *BaseEnemy) GetAllWeapons() []weapons.Weapon { //предаём для мэнеджера сущностей хитбоксы
	return p.weapon
}

func (p *BaseEnemy) SetAllWeapons(weapons []weapons.Weapon) {
	p.weapon = weapons
}

func (b *BaseEnemy) GetAngle() float64 {
	if b.Rotation != nil {
		return b.Rotation.GetAngle()
	}
	return 0
}

func (b *BaseEnemy) SetAngle(angle float64) {
	if b.Rotation != nil {
		b.Rotation.SetAngle(angle)
	}
}

func (b *BaseEnemy) GetRotationForce() float64 {
	return b.RotationForce
}

func (b *BaseEnemy) SetRotationForce(force float64) {
	b.RotationForce = force
}

func (b *BaseEnemy) GetRotationDirection() float64 {
	return b.RotationDirection
}

func (b *BaseEnemy) SetRotationDirection(dir float64) {
	b.RotationDirection = dir
}

// ApplyAngularPush - толчок угла при столкновении
func (b *BaseEnemy) ApplyAngularPush(push float64) {
	resistance := 1.0 / (b.Rotation.ExternalAngularVelocity + 1.0)
	effect := push * resistance

	// Если толчок слишком сильно отличается от текущей скорости вращения,
	// уменьшаем его, чтобы переход был постепенным
	currentExternal := b.Rotation.ExternalAngularVelocity
	diff := effect - currentExternal

	// Максимальный разрыв между толчком и текущей внешней скоростью
	maxDiff := 20.0 // ← предел разрыва (подбери под свою игру)
	if diff > maxDiff {
		effect = currentExternal + maxDiff
	} else if diff < -maxDiff {
		effect = currentExternal - maxDiff
	}

	// Добавляем к внешнему толчку, а не к основной скорости
	b.Rotation.ExternalAngularVelocity -= effect
}

// DeathScan - проверяет смерть врага и удаляет его из слайса
// Возвращает: (новый слайс, был ли удалён)
func DeathScan[T any](manager *hitboxes.CollisionManager, enemy *BaseEnemy, slice []*T, i int) ([]*T, bool) {
	// === ПРОВЕРКА СМЕРТИ ===
	if !enemy.IsActive() || enemy.GetHealth() <= 0 {
		if manager != nil {
			manager.RemoveObject(enemy)
			if enemy.weapon != nil {
				enemy.RemoveWeaponFromCollision(manager)
			}
		}

		// Удаляем элемент из слайса
		slice[i] = nil
		slice = append(slice[:i], slice[i+1:]...)

		common.Score++
		player.ActivateBoost()

		return slice, true
	}
	return slice, false
}

func (b *BaseEnemy) OnDeath(manager *hitboxes.CollisionManager, obj hitboxes.HitBoxer) {
	if manager != nil {
		manager.RemoveObject(obj)
		if b.weapon != nil {
			b.RemoveWeaponFromCollision(manager)
		}

	}

	common.Score++
	player.ActivateBoost()

}

func (b *BaseEnemy) StUpdateCoolDown(dt float64, worldView game.WorldView, manager *hitboxes.CollisionManager) {
	// Обновляем вращение
	b.Rotation.UpdateRotation(1.0, dt)

	// Обновляем оружие (если есть)
	if b.weapon != nil {
		for _, w := range b.weapon {
			w.Update(worldView, manager)
		}
	}

	// === ОБНОВЛЕНИЕ КУЛДАУНА ===
	b.UpdateCooldown(dt)

	for _, letter := range b.Letters {
		letter.UpdateCoolDown(dt)
	}
}

func (b *BaseEnemy) StMovment(dt float64) {
	newSpeed, newDirX, newDirY := b.EnemySlideMovmentFunc(b.Friction, b.Acceleration, dt)

	b.CurrentSpeed = newSpeed
	b.SetDirection(newDirX, newDirY)

	// === ДВИЖЕНИЕ ===
	newX, newY := MoveEnemyToTareget(b, dt)

	b.SetPosition(newX, newY)

}

func (b *BaseEnemy) StDraw(screen *ebiten.Image, camera *kamera.Camera) {
	zoom := camera.ZoomFactor

	// Центр игрока в мировых координатах
	centerX := b.X + float64(b.Size)/2
	centerY := b.Y + float64(b.Size)/2

	// Экранные координаты с учётом камеры
	screenX := (centerX - camera.X) * zoom
	screenY := (centerY - camera.Y) * zoom

	// 1. Рисуем повёрнутый квадрат
	DrawRotatedRect(
		screen,
		screenX,
		screenY,
		float64(b.Size)*zoom,
		float64(b.Size)*zoom,
		b.Rotation.Angle, // ← угол поворота
		b.Color,
	)

	for _, effect := range b.Effects {
		effect.Draw(screen, camera, b)
	}

	if b.weapon != nil {
		for _, w := range b.weapon {
			w.Draw(screen, camera)
		}
	}

}

// ============================================================
// ОТРИСОВКА ВРАГА (вместе с эффектами)
// ============================================================
