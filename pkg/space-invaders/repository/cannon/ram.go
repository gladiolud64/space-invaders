package cannon

import (
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/vec2"
	"space-invaders/pkg/space-invaders/domain/model"
)

type RAMRepository struct {
	cannonData *model.CannonData
}

func NewRAMRepository() *RAMRepository {
	r := &RAMRepository{cannonData: &model.CannonData{
		Pos:    vec2.NewVector(0., 0.),
		Size:   vec2.NewVector(0., 0.),
		Health: 0,
	}}
	return r
}

func (r *RAMRepository) Get() *model.CannonData {
	return &*r.cannonData
}

func (r *RAMRepository) Set(data *model.CannonData) {
	r.cannonData.Size.WithXY(data.Size.X, data.Size.Y)
	r.cannonData.Pos.WithXY(data.Pos.X, data.Pos.Y)
	r.cannonData.Health = data.Health
}
