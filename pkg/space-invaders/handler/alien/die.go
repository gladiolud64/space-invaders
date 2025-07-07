package alien

import (
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"space-invaders/pkg/space-invaders/domain/model"
	alienRepository "space-invaders/pkg/space-invaders/repository/alien"
	alienStore "space-invaders/pkg/space-invaders/store/alien"
	collisionStore "space-invaders/pkg/space-invaders/store/coliision"
)

type DieHandler struct {
	collisionStore  *collisionStore.Store
	alienRepository alienRepository.Repository
	alienDieStore   *alienStore.DieStore
}

func NewDieHandler(
	collisionStore *collisionStore.Store,
	alienRepository alienRepository.Repository,
	alienDieStore *alienStore.DieStore,
) *DieHandler {
	dh := &DieHandler{
		collisionStore:  collisionStore,
		alienRepository: alienRepository,
		alienDieStore:   alienDieStore}
	return dh
}

func (dh *DieHandler) Update(ctx *gamecontext.Context) {
	entityId, origin := dh.collisionStore.CollidedWith()
	if origin == nil {
		return
	}

	if *origin != model.OriginPlayer {
		return
	}

	dh.alienDieStore.Increment()
	dh.alienRepository.Remove(*entityId)
}
