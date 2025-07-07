package bullet

import "space-invaders/pkg/space-invaders/domain/model"

type Repository interface {
	Create(data *model.BulletData) (id int, err error)
	FindAll() ([]model.BulletData, error)
	FindByBulletOrigin(bulletOrigin int) ([]model.BulletData, error)
	FindByID(bulletID int) (*model.BulletData, error)
	Update(bulletID int, data *model.BulletData) error
	Remove(bulletID int) error
}
