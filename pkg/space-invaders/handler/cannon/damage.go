package cannon

import (
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"space-invaders/pkg/space-invaders/domain/model"
	"space-invaders/pkg/space-invaders/parameters/gameover"
	cannonRepository "space-invaders/pkg/space-invaders/repository/cannon"
	collisionStore "space-invaders/pkg/space-invaders/store/coliision"
)

// DamageHandler makes player receive damage on alien bullet collision.
type DamageHandler struct {
	collisionStore   *collisionStore.Store
	cannonRepository cannonRepository.Repository
}

func NewDamageHandler(
	collisionStore *collisionStore.Store,
	cannonRepository cannonRepository.Repository,
) *DamageHandler {
	dh := &DamageHandler{
		collisionStore:   collisionStore,
		cannonRepository: cannonRepository,
	}
	return dh
}

func (dh *DamageHandler) Update(ctx *gamecontext.Context) {
	_, origin := dh.collisionStore.CollidedWith()
	if origin == nil {
		return
	}

	if *origin != model.OriginAlien {
		return
	}

	//log.Println("got")

	cannonData := dh.cannonRepository.Get()

	if cannonData.Health < 2 {
		gameOverParams := &gameover.Params{}
		gameOverParams.Set(ctx)

	}
	cannonData.Health--
	dh.cannonRepository.Set(cannonData)
}
