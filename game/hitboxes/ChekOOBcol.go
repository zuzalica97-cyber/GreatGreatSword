package hitboxes

import (
	"math"

	"github.com/setanarut/coll"
	v "github.com/setanarut/v"
)

type PartRot interface {
	GetRotWeapon() RotatableHitBoxer
}

// / checkOBBvsOBB - проверка столкновения двух вращающихся объектов (SAT)
func (cm *CollisionManager) checkOBBvsOBB(a, b any) {

	rot1, okA := a.(RotatableHitBoxer)
	rot2, okB := b.(RotatableHitBoxer)

	if !okA || !okB {
		return
	}

	part1, ok1 := rot1.(PartRot)
	part2, ok2 := rot2.(PartRot)

	if ok1 || ok2 {

		if ok1 && part1.GetRotWeapon().GetHitBoxID() == rot2.GetHitBoxID() {
			return
		} else if ok2 && part2.GetRotWeapon().GetHitBoxID() == rot1.GetHitBoxID() {
			return
		} else if ok1 && ok2 && part1.GetRotWeapon().GetHitBoxID() == part2.GetRotWeapon().GetHitBoxID() {
			return
		}
	}

	cx1, cy1, hw1, hh1, angle1 := rot1.GetOBB()
	cx2, cy2, hw2, hh2, angle2 := rot2.GetOBB()

	overlap, normal, penetration := SAT_OBBvsOBB(cx1, cy1, hw1, hh1, angle1, cx2, cy2, hw2, hh2, angle2)

	if !overlap {
		return
	}

	hit := &coll.Hit{
		Normal: normal,
		Data:   penetration,
	}

	cm.resolveOBBvsOBB(rot1, rot2, hit)
}

func SAT_OBBvsOBB(
	cx1, cy1, hw1, hh1, angle1 float64,
	cx2, cy2, hw2, hh2, angle2 float64,
) (bool, v.Vec, float64) {

	rad1 := angle1 * math.Pi / 180
	rad2 := angle2 * math.Pi / 180

	// 4 оси для проверки
	axes := []v.Vec{
		{X: math.Cos(rad1), Y: math.Sin(rad1)},  // ось X OBB1
		{X: -math.Sin(rad1), Y: math.Cos(rad1)}, // ось Y OBB1
		{X: math.Cos(rad2), Y: math.Sin(rad2)},  // ось X OBB2
		{X: -math.Sin(rad2), Y: math.Cos(rad2)}, // ось Y OBB2
	}

	dx := cx2 - cx1
	dy := cy2 - cy1

	minOverlap := math.MaxFloat64
	var minAxis v.Vec

	for _, axis := range axes {
		// Проекция расстояния между центрами
		distProj := math.Abs(dx*axis.X + dy*axis.Y)

		// Проекция первого OBB
		proj1 := hw1*math.Abs(axis.X*math.Cos(rad1)+axis.Y*math.Sin(rad1)) +
			hh1*math.Abs(-axis.X*math.Sin(rad1)+axis.Y*math.Cos(rad1))

		// Проекция второго OBB
		proj2 := hw2*math.Abs(axis.X*math.Cos(rad2)+axis.Y*math.Sin(rad2)) +
			hh2*math.Abs(-axis.X*math.Sin(rad2)+axis.Y*math.Cos(rad2))

		// Перекрытие
		overlap := proj1 + proj2 - distProj

		// Если нет перекрытия — нет столкновения
		if overlap < 0 {
			return false, v.Vec{}, 0
		}

		// Ищем минимальное перекрытие
		if overlap < minOverlap {
			minOverlap = overlap
			minAxis = axis
		}
	}

	// Нормаль — от первого ко второму
	if dx*minAxis.X+dy*minAxis.Y < 0 {
		minAxis.X = -minAxis.X
		minAxis.Y = -minAxis.Y
	}

	return true, minAxis, minOverlap
}

func (cm *CollisionManager) resolveOBBvsOBB(rot1, rot2 RotatableHitBoxer, hit *coll.Hit) {

	// ===== ОБРАБОТКА СТОЛКНОВЕНИЯ =====
	normal := hit.Normal
	penetration := hit.Data

	// ===== 1. ОТТАЛКИВАНИЕ ОТ СТОЛКНОВЕНИЯ =====
	weight1 := rot1.GetWeight()
	weight2 := rot2.GetWeight()
	totalWeight := weight1 + weight2
	if totalWeight == 0 {
		totalWeight = 1
	}

	// Сила отталкивания (базовая)
	pushStrength := 0.8

	// Коэффициенты отталкивания (чем больше вес, тем меньше отталкивание)
	pushFactor1 := weight2 / totalWeight
	pushFactor2 := weight1 / totalWeight

	if !rot1.IsStatic() {
		pushX := -normal.X * penetration * pushStrength * pushFactor1
		pushY := -normal.Y * penetration * pushStrength * pushFactor1
		rot1.ApplyPush(pushX, pushY)
	}
	if !rot2.IsStatic() {
		pushX := normal.X * penetration * pushStrength * pushFactor2
		pushY := normal.Y * penetration * pushStrength * pushFactor2
		rot2.ApplyPush(pushX, pushY)
	}

	// ===== ЛОГИКА ИЗМЕНЕНИЯ УГЛА =====
	resolveAngleCollision(rot1, rot2, hit.Normal, hit.Data, 1.0/60.0)

}

// ============================================================
// ЛОГИКА ИЗМЕНЕНИЯ УГЛА ПРИ СТОЛКНОВЕНИИ ОРУЖИЙ (с ограничением скорости)
// ============================================================

// resolveAngleCollision - изменяет угол оружия и пользователя при столкновении
// Параметры:
//   - weapon1, weapon2: сталкивающиеся оружия
//   - normal: нормаль столкновения
//   - penetration: глубина проникновения
//   - dt: дельта времени
//
// resolveAngleCollision - изменяет угол оружия и пользователя при столкновении
func resolveAngleCollision(weapon1, weapon2 RotatableHitBoxer, normal v.Vec, penetration float64, dt float64) {
	if weapon1 == nil || weapon2 == nil {
		return
	}

	user1 := weapon1.GetWeaponUser()
	user2 := weapon2.GetWeaponUser()
	if user1 == nil || user2 == nil {
		return
	}

	// ===== 1. СРАВНИВАЕМ СИЛЫ ВРАЩЕНИЯ =====
	force1 := user1.GetRotationForce()
	force2 := user2.GetRotationForce()
	forceDiff := force1 - force2

	// ===== 2. НАПРАВЛЕНИЕ ТОЛЧКА =====
	anglePush1 := math.Atan2(-normal.Y, -normal.X) * 180 / math.Pi
	anglePush2 := math.Atan2(normal.Y, normal.X) * 180 / math.Pi

	// ===== 3. СИЛА ТОЛЧКА =====
	pushForce := 3 * penetration

	// ===== 4. ПОРОГ ОТКЛОНЕНИЯ ОРУЖИЯ =====
	// Если оружие отклонено от цели больше этого порога — толчок идёт на пользователя
	maxWeaponDeviation := 90.0 // градусов

	// ===== 5. ВЫЧИСЛЯЕМ ОТКЛОНЕНИЕ ОРУЖИЯ ОТ ЦЕЛИ =====
	deviation1 := math.Abs(normalizeAngle(weapon1.GetAngle() - weapon1.GetTargetAngle()))
	deviation2 := math.Abs(normalizeAngle(weapon2.GetAngle() - weapon2.GetTargetAngle()))

	// Коэффициент переноса толчка на пользователя (0 = оружие, 1 = пользователь)
	transfer1 := 0.5
	transfer2 := 0.5

	if deviation1 > maxWeaponDeviation {
		// Оружие уже сильно отклонено — толчок идёт на пользователя
		transfer1 = math.Min(1.0, (deviation1-maxWeaponDeviation)/maxWeaponDeviation)
	}
	if deviation2 > maxWeaponDeviation {
		transfer2 = math.Min(1.0, (deviation2-maxWeaponDeviation)/maxWeaponDeviation)
	}

	// ===== 6. КОЭФФИЦИЕНТЫ С УЧЁТОМ ВЕСА =====
	weight1 := weapon1.GetWeight()
	weight2 := weapon2.GetWeight()

	// Чем тяжелее оружие, тем меньше толчок на оружие и больше на пользователя
	weaponFactor1 := 1.0 / (weight1 + 1.0)
	weaponFactor2 := 1.0 / (weight2 + 1.0)

	// ===== 7. ПРИМЕНЯЕМ ТОЛЧОК =====
	if forceDiff > 0 {
		// Первый доминирует
		// Оружие 1 (доминирующее) — слабый толчок
		weapon1.ApplyAngularPush(anglePush1 * pushForce * 0.013 * weaponFactor1)
		// Оружие 2 (слабое) — сильный толчок
		weapon2.ApplyAngularPush(anglePush2 * pushForce * 0.15 * weaponFactor2)

		// Пользователи получают толчок только если оружие сильно отклонено
		if transfer1 > 0 {
			user1.ApplyAngularPush(anglePush1 * pushForce * 0.23 * transfer1)
		}
		if transfer2 > 0 {
			user2.ApplyAngularPush(anglePush2 * pushForce * 0.45 * transfer2)
		}
	} else if forceDiff < 0 {
		// Второй доминирует
		weapon1.ApplyAngularPush(anglePush1 * pushForce * 0.15 * weaponFactor1)
		weapon2.ApplyAngularPush(anglePush2 * pushForce * 0.013 * weaponFactor2)

		if transfer1 > 0 {
			user1.ApplyAngularPush(anglePush1 * pushForce * 0.45 * transfer1)
		}
		if transfer2 > 0 {
			user2.ApplyAngularPush(anglePush2 * pushForce * 0.23 * transfer2)
		}
	} else {
		// Равные силы
		weapon1.ApplyAngularPush(anglePush1 * pushForce * 0.08 * weaponFactor1)
		weapon2.ApplyAngularPush(anglePush2 * pushForce * 0.08 * weaponFactor2)

		if transfer1 > 0 {
			user1.ApplyAngularPush(anglePush1 * pushForce * 0.50 * transfer1)
		}
		if transfer2 > 0 {
			user2.ApplyAngularPush(anglePush2 * pushForce * 0.50 * transfer2)
		}
	}
}

// normalizeAngle - нормализует угол в диапазон [-180, 180]
func normalizeAngle(angle float64) float64 {
	for angle > 180 {
		angle -= 360
	}
	for angle < -180 {
		angle += 360
	}
	return angle
}

// SAT_OBBvsAABB - SAT для OBB vs AABB
func SAT_OBBvsAABB(
	cx, cy, hw, hh, angle float64,
	px, py, hw2, hh2 float64,
) (bool, v.Vec, float64) {

	rad := angle * math.Pi / 180

	// Оси OBB
	axisOBB_X := v.Vec{X: math.Cos(rad), Y: math.Sin(rad)}
	axisOBB_Y := v.Vec{X: -math.Sin(rad), Y: math.Cos(rad)}

	// Оси AABB
	axisAABB_X := v.Vec{X: 1, Y: 0}
	axisAABB_Y := v.Vec{X: 0, Y: 1}

	axes := []v.Vec{axisOBB_X, axisOBB_Y, axisAABB_X, axisAABB_Y}

	dx := px - cx
	dy := py - cy

	minOverlap := math.MaxFloat64
	var minAxis v.Vec

	for _, axis := range axes {
		// Проекция расстояния
		distProj := math.Abs(dx*axis.X + dy*axis.Y)

		// Проекция OBB
		projOBB := hw*math.Abs(axis.X*math.Cos(rad)+axis.Y*math.Sin(rad)) +
			hh*math.Abs(-axis.X*math.Sin(rad)+axis.Y*math.Cos(rad))

		// Проекция AABB
		projAABB := hw2*math.Abs(axis.X) + hh2*math.Abs(axis.Y)

		overlap := projOBB + projAABB - distProj

		if overlap < 0 {
			return false, v.Vec{}, 0
		}

		if overlap < minOverlap {
			minOverlap = overlap
			minAxis = axis
		}
	}

	// Нормаль — от OBB к AABB
	if dx*minAxis.X+dy*minAxis.Y < 0 {
		minAxis.X = -minAxis.X
		minAxis.Y = -minAxis.Y
	}

	return true, minAxis, minOverlap
}
