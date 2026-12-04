package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/setanarut/kamera/v2"
)

// Mode - интерфейс режима игры
// Реализуется в других пакетах (editor, play и т.д.)
type Mode interface {
	Update() error
	Draw(screen *ebiten.Image, camera *kamera.Camera)
}
