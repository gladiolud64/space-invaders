package score

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/vec2"
	"image/color"
	scoreStore "space-invaders/pkg/space-invaders/store/score"
	"space-invaders/pkg/space-invaders/ui/label"
)

type Renderer struct {
	scoreStore *scoreStore.Store
	scoreLabel *label.Label
}

func NewRenderer(
	scoreStore *scoreStore.Store,
) *Renderer {

	scoreLabel := label.NewLabel(ebiten.NewImage(576, 60), vec2.NewVector(0., 0.)).
		WithTextFont("0", scoreStore.ScoreFontFace()).
		WithTextColor(color.White)

	r := &Renderer{
		scoreStore: scoreStore,
		scoreLabel: scoreLabel,
	}

	return r
}

func (r *Renderer) Draw(screen *ebiten.Image) {
	score := r.scoreStore.Score()
	r.scoreLabel.WithText(fmt.Sprintf("SCORE: %d", score)).
		Draw(screen)

	//ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%d", score), 10, 50)
}
