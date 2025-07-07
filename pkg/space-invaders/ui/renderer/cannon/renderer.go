package cannon

import (
	"github.com/hajimehoshi/ebiten/v2"
	cannonRepository "space-invaders/pkg/space-invaders/repository/cannon"
	cannonStore "space-invaders/pkg/space-invaders/store/cannon"
)

type Renderer struct {
	cannonRepository cannonRepository.Repository
	cannonStore      *cannonStore.Store
}

func NewRenderer(
	cannonRepository cannonRepository.Repository,
	cannonStore *cannonStore.Store,
) *Renderer {
	r := &Renderer{
		cannonRepository: cannonRepository,
		cannonStore:      cannonStore,
	}
	return r
}

func (r *Renderer) Draw(screen *ebiten.Image) error {
	opt := &ebiten.DrawImageOptions{}

	cannonData := r.cannonRepository.Get()
	opt.GeoM.Translate(cannonData.Pos.X, cannonData.Pos.Y)

	screen.DrawImage(r.cannonStore.GetCannonUI().Image, opt)
	return nil
}
