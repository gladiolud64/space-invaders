package score

import (
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	alienStore "space-invaders/pkg/space-invaders/store/alien"
	scoreStore "space-invaders/pkg/space-invaders/store/score"
)

type Handler struct {
	scoreStore    *scoreStore.Store
	alienDieStore *alienStore.DieStore
}

func NewHandler(
	scoreStore *scoreStore.Store,
	alienDieStore *alienStore.DieStore,
) *Handler {
	h := &Handler{
		scoreStore:    scoreStore,
		alienDieStore: alienDieStore,
	}
	return h
}

func (h *Handler) Update(ctx *gamecontext.Context) {
	cnt := h.alienDieStore.Count()
	for i := 0; i < cnt; i++ {
		h.scoreStore.AddDiedAlienScore()
		h.alienDieStore.Decrement()
	}
}
