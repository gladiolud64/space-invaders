package alien

import (
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"log"
	"space-invaders/pkg/space-invaders/parameters/gametime"
	alienRepository "space-invaders/pkg/space-invaders/repository/alien"
)

const (
	_dirLeft  = "L"
	_dirRight = "R"
)

const (
	_moveDeltaX = 10.
	_moveDeltaY = 32.
)

type MoveHandler struct {
	alienRepository alienRepository.Repository
	moveDir         string
	rightBoundary   float64
	leftBoundary    float64

	boundariesSet bool
}

func NewMoveHandler(
	alienRepository alienRepository.Repository,
) *MoveHandler {
	mh := &MoveHandler{
		alienRepository: alienRepository,
		moveDir:         _dirRight,
	}

	return mh
}

func (mh *MoveHandler) Update(ctx *gamecontext.Context) {
	var gameTimeParam gametime.Params
	if !gameTimeParam.Get(ctx) {
		log.Fatalf("game time null reference")
	}

	if !mh.boundariesSet {
		alienRows, _ := mh.alienRepository.FindAllRows()
		rowLen := len(alienRows[0])
		mh.leftBoundary = alienRows[0][0].Pos.X
		mh.rightBoundary = alienRows[0][rowLen-1].Pos.X + alienRows[0][rowLen-1].Size.X
		mh.boundariesSet = true
	}
	if gameTimeParam.GameTime%60 != 0 {
		return
	}

	// handle case when aliens get to the right screen boundary

	touchedBoundaries := false

	if mh.rightBoundary+_moveDeltaX > float64(ctx.LogicalWidth) && mh.moveDir == _dirRight {
		touchedBoundaries = true
		mh.moveDir = _dirLeft
	}
	if mh.leftBoundary < _moveDeltaX && mh.moveDir == _dirLeft {
		touchedBoundaries = true
		mh.moveDir = _dirRight
	}

	alienRows, _ := mh.alienRepository.FindAllRows()
	if touchedBoundaries {
		for i, alienRow := range alienRows {
			for j, alienData := range alienRow {
				alienRows[i][j].Pos.WithY(alienRows[i][j].Pos.Y + _moveDeltaY)
				mh.alienRepository.Update(alienData.ID, &alienRows[i][j])
			}
		}
		return
	}

	if mh.moveDir == _dirRight {
		for i, alienRow := range alienRows {
			for j, alienData := range alienRow {
				alienRows[i][j].Pos.WithX(alienRows[i][j].Pos.X + _moveDeltaX)
				mh.alienRepository.Update(alienData.ID, &alienRows[i][j])
			}
		}
		mh.rightBoundary += _moveDeltaX
		mh.leftBoundary += _moveDeltaX
	}

	if mh.moveDir == _dirLeft {
		for i, alienRow := range alienRows {
			for j, alienData := range alienRow {
				alienRows[i][j].Pos.WithX(alienRows[i][j].Pos.X - _moveDeltaX)
				mh.alienRepository.Update(alienData.ID, &alienRows[i][j])
			}
		}
		mh.rightBoundary -= _moveDeltaX
		mh.leftBoundary -= _moveDeltaX
	}

}
