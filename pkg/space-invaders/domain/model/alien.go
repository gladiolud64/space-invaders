package model

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/vec2"
)

type AlienData struct {
	ID int
	// Box collider position
	Pos *vec2.Vector[float64]
	// Box collider size
	Size *vec2.Vector[float64]
}

type AlienUI struct {
	Image *ebiten.Image
}
