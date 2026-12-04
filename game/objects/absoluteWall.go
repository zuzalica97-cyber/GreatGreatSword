package objects

import (
	"great-sword/game"
	"great-sword/game/hitboxes"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/setanarut/kamera/v2"
)

var _ game.Object = (*OneWall)(nil)

type OneWall struct {
	Box
}

func SpawnOneWall(x, y float64, manager *hitboxes.CollisionManager) *OneWall {
	object := &OneWall{
		*NewBox(
			x, y,
			100,
			100,
			"oneWall",
			color.RGBA{200, 50, 0, 255},
			true,
		),
	}
	if manager != nil {
		manager.AddObject(object)
	}
	return object
}

func SpawnOnePiceWall(x, y float64, manager *hitboxes.CollisionManager, id string) *OneWall {
	object := &OneWall{
		*NewBox(
			x, y,
			100,
			100,
			"wall"+id,
			color.RGBA{200, 100, 0, 255},
			true,
		),
	}
	if manager != nil {
		manager.AddObject(object)
	}
	return object
}

func (r *OneWall) Update(worldView game.WorldView, manager *hitboxes.CollisionManager) bool {
	return false
}

func (r *OneWall) Draw(screen *ebiten.Image, camera *kamera.Camera) {
	r.StDraw(screen, camera)
}

func (r *OneWall) Tag() string {
	return r.tag
}
