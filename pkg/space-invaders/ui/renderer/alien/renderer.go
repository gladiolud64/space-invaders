package alien

import (
	"github.com/hajimehoshi/ebiten/v2"
	alienRepository "space-invaders/pkg/space-invaders/repository/alien"
	alienStore "space-invaders/pkg/space-invaders/store/alien"
)

type Renderer struct {
	alienRepository alienRepository.Repository
	alienStore      *alienStore.Store
}

func NewRenderer(
	alienRepository alienRepository.Repository,
	alienStore *alienStore.Store,
) *Renderer {
	r := &Renderer{
		alienRepository: alienRepository,
		alienStore:      alienStore,
	}
	return r
}

func (r *Renderer) Draw(screen *ebiten.Image) error {
	alienRows, err := r.alienRepository.FindAllRows()
	if err != nil {
		return err
	}

	var opt *ebiten.DrawImageOptions
	for alienRowIdx, alienRow := range alienRows {
		for _, alienData := range alienRow {
			opt = &ebiten.DrawImageOptions{}
			opt.GeoM.Translate(alienData.Pos.X, alienData.Pos.Y)
			screen.DrawImage(r.alienStore.GetAlienUI(alienRowIdx+1).Image, opt)
		}
	}
	return nil

}
