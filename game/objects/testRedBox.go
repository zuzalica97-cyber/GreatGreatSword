package objects

import (
	"great-sword/game"
	"great-sword/game/hitboxes"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/setanarut/kamera/v2"
)

var _ game.Object = (*RedBox)(nil)

type RedBox struct {
	Box
}

func SpawnRedBox(x, y float64, manager *hitboxes.CollisionManager) *RedBox {
	object := &RedBox{
		*NewBox(
			x, y,
			100,
			100,
			"redBox",
			color.RGBA{0, 200, 0, 255},
			false,
		),
	}
	if manager != nil {
		manager.AddObject(object)
	}
	return object
}

func (r *RedBox) Update(worldView game.WorldView, manager *hitboxes.CollisionManager) bool {
	return false
}

func (r *RedBox) Draw(screen *ebiten.Image, camera *kamera.Camera) {
	r.StDraw(screen, camera)
}

func (r *RedBox) Tag() string {
	return r.tag
}
