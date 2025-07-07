package bullet

import (
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	bulletRepository "space-invaders/pkg/space-invaders/repository/bullet"
)

type MoveHandler struct {
	bulletRepository bulletRepository.Repository
}

func NewMoveHandler(
	bulletRepository bulletRepository.Repository,
) *MoveHandler {
	mh := &MoveHandler{bulletRepository: bulletRepository}
	return mh
}

func (mh *MoveHandler) Update(ctx *gamecontext.Context) {
	bullets, _ := mh.bulletRepository.FindAll()
	for _, bulletData := range bullets {
		bulletData.Pos.WithAdd(bulletData.Velocity)
		mh.bulletRepository.Update(bulletData.ID, &bulletData)
	}
}
