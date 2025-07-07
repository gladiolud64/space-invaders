package bullet

import (
	"github.com/hajimehoshi/ebiten/v2"
	"space-invaders/pkg/space-invaders/domain/model"
	bulletRepository "space-invaders/pkg/space-invaders/repository/bullet"
	bulletStore "space-invaders/pkg/space-invaders/store/bullet"
)

type Renderer struct {
	bulletStore      *bulletStore.Store
	bulletRepository bulletRepository.Repository
}

func NewRenderer(
	bulletStore *bulletStore.Store,
	bulletRepository bulletRepository.Repository,
) *Renderer {
	r := &Renderer{
		bulletStore:      bulletStore,
		bulletRepository: bulletRepository,
	}
	return r
}

func (r *Renderer) Draw(screen *ebiten.Image) {
	bullets, _ := r.bulletRepository.FindAll()
	for _, bulletData := range bullets {
		var bulletUI *model.BulletUI

		switch bulletData.Origin {
		case model.OriginPlayer:
			bulletUI = r.bulletStore.GetCannonBulletUI()
		case model.OriginAlien:
			bulletUI = r.bulletStore.GetAlienBulletUI()
		}

		opt := &ebiten.DrawImageOptions{}
		opt.GeoM.Translate(bulletData.Pos.X, bulletData.Pos.Y)

		screen.DrawImage(bulletUI.Image, opt)
	}
}
