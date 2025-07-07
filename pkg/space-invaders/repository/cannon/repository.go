package cannon

import "space-invaders/pkg/space-invaders/domain/model"

type Repository interface {
	Get() *model.CannonData
	Set(data *model.CannonData)
}
