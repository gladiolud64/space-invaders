package health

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

func (r *Renderer) Draw(screen *ebiten.Image) {
	cannonData := r.cannonRepository.Get()
	cannonUI := r.cannonStore.GetCannonUI()
	opt := &ebiten.DrawImageOptions{}
	opt.GeoM.Translate(0, 800)
	for i := 0; i < cannonData.Health; i++ {

		screen.DrawImage(cannonUI.Image, opt)
		shiftX := float64(cannonUI.Image.Bounds().Dx())

		opt.GeoM.Translate(shiftX+15, 0)
	}

}
