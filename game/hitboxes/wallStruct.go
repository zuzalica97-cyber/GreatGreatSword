package hitboxes

// Wall - статичная стена (непроходимая)
type Wall struct {
	X, Y          float64
	Width, Height float64
	Active        bool
}

func NewWall(x, y, width, height float64) *Wall {
	return &Wall{
		X:      x,
		Y:      y,
		Width:  width,
		Height: height,
		Active: true,
	}
}

func (w *Wall) GetAABB() (posX, posY, halfW, halfH float64) {
	return w.X + w.Width/2, w.Y + w.Height/2, w.Width / 2, w.Height / 2
}

func (w *Wall) GetHitBoxID() string        { return "wall" }
func (w *Wall) IsActive() bool             { return w.Active }
func (w *Wall) IsStatic() bool             { return true } // стена не двигается
func (w *Wall) ApplyPush(x, y float64)     {}              // стена не двигается
func (w *Wall) OnCollision(other HitBoxer) {}

func (w *Wall) GetWeight() float64   { return 9 }   // очень тяжёлая
func (w *Wall) GetDensity() float64  { return 1.0 } // полностью твёрдая
func (w *Wall) HasAura() bool        { return false }
func (w *Wall) AffectedByAura() bool { return false }
