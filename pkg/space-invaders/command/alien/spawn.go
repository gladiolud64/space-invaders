package alien

import (
	"github.com/google/uuid"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/vec2"
	"space-invaders/pkg/space-invaders/domain/model"
	alienRepository "space-invaders/pkg/space-invaders/repository/alien"
)

type SpawnCommand struct {
	alienRepository alienRepository.Repository
}

func NewSpawnCommand(
	alienRepository alienRepository.Repository,
) *SpawnCommand {
	sh := &SpawnCommand{alienRepository: alienRepository}
	return sh
}

func (sh *SpawnCommand) Do(ctx *gamecontext.Context) error {
	sh.spawnAliensRowI(1)
	sh.spawnAliensRowI(2)
	sh.spawnAliensRowI(3)
	sh.spawnAliensRowI(4)
	sh.spawnAliensRowI(5)
	return nil
}

func (sh *SpawnCommand) spawnAliensRow1() {
	aliens := 10
	alienRow := make([]*model.AlienData, 0, aliens)
	leftMargin := 50.
	itemsOffset := 20.
	for i := 0; i < aliens; i++ {
		alienData := &model.AlienData{
			ID:   int(uuid.New().ID()),
			Pos:  vec2.NewVector(leftMargin+float64(i)*100.+float64(i)*itemsOffset, 100.),
			Size: vec2.NewVector(32., 32.),
		}
		alienRow = append(alienRow, alienData)
	}

	sh.alienRepository.AddRow(alienRow...)
}

func (sh *SpawnCommand) spawnAliensRowI(rowI int) {
	aliens := 11
	alienRow := make([]*model.AlienData, 0, aliens)
	leftMargin := 50.
	itemsOffset := 12.
	for i := 0; i < aliens; i++ {
		alienData := &model.AlienData{
			ID: int(uuid.New().ID()),
			Pos: vec2.NewVector(
				leftMargin+float64(i)*(32+itemsOffset),
				float64(rowI)*42),
			Size: vec2.NewVector(32., 32.),
		}
		alienRow = append(alienRow, alienData)
	}

	sh.alienRepository.AddRow(alienRow...)
}
