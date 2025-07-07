package cannon

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/input"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/vec2"
	bulletCommands "space-invaders/pkg/space-invaders/command/bullet"
	"space-invaders/pkg/space-invaders/domain/model"
	cannonRepository "space-invaders/pkg/space-invaders/repository/cannon"
)

type ShootHandler struct {
	inputDriver        *input.Input
	bulletSpawnCommand *bulletCommands.SpawnCommand
	cannonRepository   cannonRepository.Repository
}

func NewShootHandler(
	inputDriver *input.Input,
	bulletSpawnCommand *bulletCommands.SpawnCommand,
	cannonRepository cannonRepository.Repository,
) *ShootHandler {
	sh := &ShootHandler{
		inputDriver:        inputDriver,
		bulletSpawnCommand: bulletSpawnCommand,
		cannonRepository:   cannonRepository,
	}
	return sh
}

func (sh *ShootHandler) Update(ctx *gamecontext.Context) {
	if !sh.inputDriver.IsButtonPressed(ebiten.KeyZ) {
		return
	}

	cannonData := sh.cannonRepository.Get()
	bulletSize := vec2.NewVector(4., 8.)
	bulletPos := vec2.NewVector(cannonData.Pos.X, cannonData.Pos.Y)

	// align bullet position to the center of the cannon on x-axis
	bulletPos.X += cannonData.Size.X/2 - bulletSize.X/2

	// align bullet position slightly up for better visuals
	bulletPos.Y -= 10

	bulletVelocity := vec2.NewVector(0., -8.)

	sh.bulletSpawnCommand.
		WithPrototype(
			&model.BulletData{
				Pos:      bulletPos,
				Size:     bulletSize,
				Velocity: bulletVelocity,
				Origin:   model.OriginPlayer,
			}).
		Do(ctx)
}
