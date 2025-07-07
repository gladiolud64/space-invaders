package model

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/vec2"
)

const (
	OriginPlayer int = iota
	OriginAlien
)

type BulletData struct {
	ID int
	// Box collider position
	Pos *vec2.Vector[float64]
	// Box collider size
	Size     *vec2.Vector[float64]
	Velocity *vec2.Vector[float64]
	// Bullet sender
	Origin int
}

type BulletUI struct {
	Image *ebiten.Image
}
