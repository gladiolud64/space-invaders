package alien

import (
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/vec2"
	"log"
	"math/rand"
	bulletCommands "space-invaders/pkg/space-invaders/command/bullet"
	"space-invaders/pkg/space-invaders/domain/model"
	"space-invaders/pkg/space-invaders/parameters/gametime"
	alienRepository "space-invaders/pkg/space-invaders/repository/alien"
)

type ShootHandler struct {
	alienRepository    alienRepository.Repository
	spawnBulletCommand *bulletCommands.SpawnCommand
}

func NewShootHandler(
	alienRepository alienRepository.Repository,
	spawnBulletCommand *bulletCommands.SpawnCommand,
) *ShootHandler {
	sh := &ShootHandler{
		alienRepository:    alienRepository,
		spawnBulletCommand: spawnBulletCommand,
	}
	return sh
}

func (sh *ShootHandler) Update(ctx *gamecontext.Context) {
	var gameTimeParam gametime.Params
	if !gameTimeParam.Get(ctx) {
		log.Fatalf("game time null reference")
	}

	if gameTimeParam.GameTime%60 != 0 {
		return
	}

	alienSlice := sh.alienRepository.FindLowestAliens(true)
	alienLen := len(alienSlice)

	// Проверяем количество пришельцев, чтобы не получить панику с rand.Intn(0)
	if alienLen == 0 {
		return
	}

	shootingAlienIdx := rand.Intn(alienLen) % alienLen
	shootingAlien := alienSlice[shootingAlienIdx]

	bulletSize := vec2.NewVector(4., 8.)
	bulletPos := vec2.NewVector(shootingAlien.Pos.X, shootingAlien.Pos.Y)

	bulletPos.X += shootingAlien.Size.X/2 - bulletSize.X/2

	// align bullet position slightly up for better visuals
	bulletPos.Y += 10 + shootingAlien.Size.Y

	bulletVelocity := vec2.NewVector(0., 8.)

	sh.spawnBulletCommand.
		WithPrototype(&model.BulletData{
			Pos:      bulletPos,
			Size:     bulletSize,
			Velocity: bulletVelocity,
			Origin:   model.OriginAlien,
		}).
		Do(ctx)
}
