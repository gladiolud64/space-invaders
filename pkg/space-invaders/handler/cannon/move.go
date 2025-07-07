package cannon

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/input"
	cannonRepository "space-invaders/pkg/space-invaders/repository/cannon"
)

const moveDistancePX = 10

type MoveHandler struct {
	inputDriver      *input.Input
	cannonRepository cannonRepository.Repository
}

func NewMoveHandler(
	inputDriver *input.Input,
	cannonRepository cannonRepository.Repository,
) *MoveHandler {
	mh := &MoveHandler{
		cannonRepository: cannonRepository,
		inputDriver:      inputDriver,
	}
	return mh
}

func (mh *MoveHandler) Update(ctx *gamecontext.Context) {

	cannonData := mh.cannonRepository.Get()

	moveDelta := 0

	var canMoveLeft, canMoveRight bool

	if cannonData.Pos.X >= 0 {
		canMoveLeft = true
	}

	if cannonData.Pos.X+cannonData.Size.X < float64(ctx.LogicalWidth) {
		canMoveRight = true
	}

	keyState := mh.inputDriver.GetButtonState(ebiten.KeyLeft)
	if keyState == input.KeyStateHold || keyState == input.KeyStatePressed {
		if canMoveLeft {
			moveDelta -= moveDistancePX
		}
	}

	keyState = mh.inputDriver.GetButtonState(ebiten.KeyRight)
	if keyState == input.KeyStateHold || keyState == input.KeyStatePressed {
		if canMoveRight {
			moveDelta += moveDistancePX
		}
	}

	if moveDelta == 0 {
		return
	}

	cannonData.Pos.X += float64(moveDelta)
	mh.cannonRepository.Set(cannonData)
}
