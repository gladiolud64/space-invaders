package btn

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/input"
	btnStore "space-invaders/pkg/space-invaders/store/btn"
	"space-invaders/pkg/space-invaders/ui/button"
)

type SelectHandler struct {
	inputDriver *input.Input
	btns        []*button.Button
	savedState  *ebiten.Image
	selectFn    func(activeBtn *button.Button)

	store *btnStore.SelectHandlerStore
}

func NewSelectHandler(
	inputDriver *input.Input,
	store *btnStore.SelectHandlerStore,
	selectFn func(activeBtn *button.Button), btns ...*button.Button) *SelectHandler {
	sh := &SelectHandler{
		inputDriver: inputDriver,
		btns:        btns,
		selectFn:    selectFn,
		savedState:  btns[0].BgImage(),
		store:       store,
	}
	sh.selectFn(sh.btns[sh.store.GetActiveButtonIdx()])
	return sh
}

func (h *SelectHandler) Update(ctx *gamecontext.Context) {
	curActiveBtnIdx := h.store.GetActiveButtonIdx()
	prevActiveBtnIdx := curActiveBtnIdx

	keyState := h.inputDriver.GetButtonState(ebiten.KeyUp)
	if keyState == input.KeyStatePressed || keyState == input.KeyStateHold {
		if curActiveBtnIdx-1 < 0 {
			return
		}
		h.store.SetActiveButtonIdx(curActiveBtnIdx - 1)
	}

	keyState = h.inputDriver.GetButtonState(ebiten.KeyDown)
	if keyState == input.KeyStatePressed || keyState == input.KeyStateHold {
		if curActiveBtnIdx+2 > len(h.btns) {
			return
		}
		h.store.SetActiveButtonIdx(curActiveBtnIdx + 1)
	}

	curActiveBtnIdx = h.store.GetActiveButtonIdx()
	if prevActiveBtnIdx == curActiveBtnIdx {
		return
	}

	h.btns[prevActiveBtnIdx].WithBgImage(h.savedState)
	h.savedState = h.btns[curActiveBtnIdx].BgImage()
	h.selectFn(h.btns[curActiveBtnIdx])
}
