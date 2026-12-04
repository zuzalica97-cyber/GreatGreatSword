package objects

//НУЖНО ДОДЕЛАТЬ ЭТУ ХУЙНЮ

import (
	"great-sword/game/hitboxes"
	"image/color"
	"math"
	"math/rand"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/setanarut/kamera/v2"
)

var _ hitboxes.HitBoxer = (*Box)(nil)       // для коллизий
var _ hitboxes.LetterSender = (*Box)(nil)   // для передачи эффектов
var _ hitboxes.LetterReceiver = (*Box)(nil) // для получения эффектов
var _ hitboxes.EffectUser = (*Box)(nil)     // для работы с эффектами

// ============================================================
// BOX - статичный объект (коробка)
// ============================================================

type Box struct {
	X, Y          float64
	Width, Height float64
	Active        bool
	Color         color.RGBA
	isStatic      bool
	tag           string

	// Для эффектов
	Letters []*hitboxes.Letter
	Effects []hitboxes.Effect
	Health  float64 // ← новое
}

func NewBox(x, y, width, height float64, tag string, color color.RGBA, isStatic bool) *Box {
	return &Box{
		X:        x,
		Y:        y,
		Width:    width,
		Height:   height,
		tag:      tag + strconv.Itoa(rand.Intn(1000)),
		Active:   true,
		isStatic: isStatic,
		Color:    color,
		Health:   100, // ← начальное здоровье
		Effects:  make([]hitboxes.Effect, 0),
	}
}

// ============================================================
// game.Entity
// ============================================================

func (b *Box) StDraw(screen *ebiten.Image, camera *kamera.Camera) {
	if !b.Active {
		return
	}

	var zoom float32 = float32(camera.ZoomFactor)

	vector.FillRect(
		screen,
		float32(b.X-camera.X)*zoom,
		float32(b.Y-camera.Y)*zoom,
		float32(b.Width)*zoom,
		float32(b.Height)*zoom,
		b.Color,
		true,
	)

	if b.Effects != nil {
		for _, effect := range b.Effects {
			effect.Draw(screen, camera, b)
		}
	}
}

func (b *Box) IsActive() bool {
	return b.Active
}

// ============================================================
// hitboxes.HitBoxer
// ============================================================

func (b *Box) GetAABB() (posX, posY, halfW, halfH float64) {
	return b.X + b.Width/2, b.Y + b.Height/2, b.Width / 2, b.Height / 2
}

func (b *Box) GetHitBoxID() string { return "box" }
func (b *Box) IsStatic() bool      { return b.isStatic }
func (b *Box) ApplyPush(x, y float64) {
	if !b.isStatic {
		b.X += x
		b.Y += y
	}
} // статичный

func (b *Box) GetWeight() float64   { return 10.0 }
func (b *Box) GetDensity() float64  { return 1.0 }
func (b *Box) HasAura() bool        { return false }
func (b *Box) AffectedByAura() bool { return false }
func (b *Box) GetHealth() float64   { return b.Health }
func (b *Box) GetMaxSpeed() float64 { return 0 }

// ============================================================
// hitboxes.LetterSender
// ============================================================

func (b *Box) GetEffectsForTransfer(target any) []hitboxes.Effect {
	var effects []hitboxes.Effect
	for _, letter := range b.Letters {
		if !letter.WhiteListLetters(target) || !letter.CanDeliver(target) {
			continue
		}
		letter.Deliver(target)
		for _, effect := range letter.Effects {
			effects = append(effects, effect.Clone())
		}
	}
	return effects
}

func (b *Box) CanSendEffects(target any) bool {
	for _, letter := range b.Letters {
		if letter.CanDeliver(target) && letter.WhiteListLetters(target) {
			return true
		}
	}
	return false
}

func (b *Box) GetPosition() (float64, float64) {
	return b.X, b.Y
}

func (b *Box) SetPosition(x, y float64) {
	b.X = x
	b.Y = y
}

func (b *Box) GetWightHeight() (width, height float64) {
	return b.Width, b.Height
}

func (b *Box) OnDestroy(manager *hitboxes.CollisionManager) {
	manager.RemoveObject(b)
}

// LetterReceiver
func (b *Box) OnCollision(effects []hitboxes.Effect) {
	for _, effect := range effects {
		b.AddEffect(effect)
	}
}

// ============================================================
// РЕАЛИЗАЦИЯ hitboxes.EffectUser ДЛЯ Box
// ============================================================

// AddEffect - добавляет эффект к коробке
func (b *Box) AddEffect(effect hitboxes.Effect) {
	// Проверяем, есть ли уже такой эффект
	for _, e := range b.Effects {
		if e.GetType() == effect.GetType() && e.IsActive() && effect.CanExtend() {
			e.SetDuration(e.GetDuration() + effect.GetDuration()*0.5)
			e.SetTimer(e.GetDuration() * 0.5)
			return
		}
	}
	b.Effects = append(b.Effects, effect)
	effect.Apply(b)
}

// RemoveEffect - удаляет эффект по ID
func (b *Box) RemoveEffect(effectID string) {
	for i, e := range b.Effects {
		if e.GetID() == effectID {
			b.Effects = append(b.Effects[:i], b.Effects[i+1:]...)
			return
		}
	}
}

// GetEffects - возвращает все эффекты
func (b *Box) GetEffects() []hitboxes.Effect {
	return b.Effects
}

// HasEffect - проверяет наличие эффекта по типу
func (b *Box) HasEffect(effectType string) bool {
	for _, e := range b.Effects {
		if e.GetType() == effectType && e.IsActive() {
			return true
		}
	}
	return false
}

// ClearEffects - очищает все эффекты
func (b *Box) ClearEffects() {
	b.Effects = make([]hitboxes.Effect, 0)
}

// GetSpeed - коробка статична, скорость = 0
func (b *Box) GetSpeed() float64 {
	return 0
}

// SetSpeed - коробка статична, ничего не делает
func (b *Box) SetSpeed(speed float64) {
	// статичный объект
}

// TakeDamage - наносит урон коробке
func (b *Box) TakeDamage(damage float64) {
	b.Health -= damage
	if b.Health <= 0 {
		b.Active = false
	}
}

// SetHealth - устанавливает здоровье
func (b *Box) SetHealth(health float64) {
	b.Health = health
	if b.Health <= 0 {
		b.Active = false
	}
}

// GetSize - возвращает размер (для интерфейса EffectUser нужен int)
// Используем среднее или максимальное значение
func (b *Box) GetSize() int {
	return int(math.Max(b.Width, b.Height))
}

// SetSize - устанавливает размер
func (b *Box) SetSize(size int) {
	b.Width = float64(size)
	b.Height = float64(size)
}
