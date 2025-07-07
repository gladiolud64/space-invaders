package bullet

import (
	"github.com/google/uuid"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/vec2"
	"space-invaders/pkg/space-invaders/domain/model"
	bulletRepository "space-invaders/pkg/space-invaders/repository/bullet"
)

type SpawnCommand struct {
	bulletRepository bulletRepository.Repository
	prototype        *model.BulletData
}

func NewSpawnCommand(
	bulletRepository bulletRepository.Repository,
) *SpawnCommand {
	sc := &SpawnCommand{
		bulletRepository: bulletRepository,
		prototype: &model.BulletData{
			Pos:      vec2.NewVector(0., 0.),
			Size:     vec2.NewVector(0., 0.),
			Velocity: vec2.NewVector(0., 0.),
		},
	}
	return sc
}

// WithPrototype sets proto as a bullet prototype for creation.
//
// proto.ID value is not being used
func (sc *SpawnCommand) WithPrototype(proto *model.BulletData) *SpawnCommand {
	sc.prototype.Pos.WithXY(proto.Pos.X, proto.Pos.Y)
	sc.prototype.Size.WithXY(proto.Size.X, proto.Size.Y)
	sc.prototype.Velocity.WithXY(proto.Velocity.X, proto.Velocity.Y)
	sc.prototype.Origin = proto.Origin
	return sc
}

func (sc *SpawnCommand) Do(ctx *gamecontext.Context) {
	bulletData := &model.BulletData{
		ID:       int(uuid.New().ID()),
		Pos:      vec2.NewVector(sc.prototype.Pos.X, sc.prototype.Pos.Y),
		Size:     vec2.NewVector(sc.prototype.Size.X, sc.prototype.Size.Y),
		Velocity: vec2.NewVector(sc.prototype.Velocity.X, sc.prototype.Velocity.Y),
		Origin:   sc.prototype.Origin,
	}
	sc.bulletRepository.Create(bulletData)
}
