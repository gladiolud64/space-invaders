package bullet

import (
	"fmt"
	"github.com/google/uuid"
	"space-invaders/pkg/items"
	"space-invaders/pkg/space-invaders/domain/model"
)

type RAMRepository struct {
	bulletSlice items.List[*model.BulletData]
}

func NewRAMRepository() *RAMRepository {
	r := &RAMRepository{bulletSlice: []*model.BulletData{}}
	return r
}

func (r *RAMRepository) Create(data *model.BulletData) (id int, err error) {
	data.ID = int(uuid.New().ID())
	r.bulletSlice = append(r.bulletSlice, &*data)
	id = data.ID
	return
}

func (r *RAMRepository) FindAll() ([]model.BulletData, error) {
	res := make([]model.BulletData, 0, len(r.bulletSlice))
	for _, bullet := range r.bulletSlice {
		res = append(res, *bullet)
	}
	return res, nil
}

func (r *RAMRepository) FindByBulletOrigin(bulletOrigin int) ([]model.BulletData, error) {
	res := make([]model.BulletData, 0, len(r.bulletSlice))
	for _, bullet := range r.bulletSlice {
		if bullet.Origin != bulletOrigin {
			continue
		}
		res = append(res, *bullet)
	}
	return res, nil
}

func (r *RAMRepository) FindByID(bulletID int) (*model.BulletData, error) {
	cursor := -1
	for bulletIdx, bulletData := range r.bulletSlice {
		if bulletData.ID == bulletIdx {
			cursor = bulletIdx
			break
		}
	}
	if cursor == -1 {
		return nil, fmt.Errorf("search: bullet with id=%d not found", bulletID)
	}

	return &*r.bulletSlice[cursor], nil
}

func (r *RAMRepository) Update(bulletID int, data *model.BulletData) error {
	cursor := -1
	for bulletIdx, bulletData := range r.bulletSlice {
		if bulletData.ID == bulletIdx {
			cursor = bulletIdx
			break
		}
	}
	if cursor == -1 {
		return fmt.Errorf("search: bullet with id=%d not found", bulletID)
	}

	r.bulletSlice[cursor].Size.WithXY(data.Size.X, data.Size.Y)
	r.bulletSlice[cursor].Pos.WithXY(data.Size.X, data.Size.Y)
	r.bulletSlice[cursor].Velocity.WithXY(data.Size.X, data.Size.Y)
	return nil
}

func (r *RAMRepository) Remove(bulletID int) error {
	cursor := -1
	for bulletIdx, bulletData := range r.bulletSlice {
		if bulletData.ID == bulletID {
			cursor = bulletIdx
			break
		}
	}
	if cursor == -1 {
		return fmt.Errorf("search: bullet with id=%d not found", bulletID)
	}

	r.bulletSlice = append(r.bulletSlice[:cursor], r.bulletSlice[cursor+1:]...)
	return nil
}
