package alien

import "space-invaders/pkg/space-invaders/domain/model"

type Repository interface {
	AddRow(aliens ...*model.AlienData) error
	FindAll() ([]model.AlienData, error)
	FindAllRows() ([][]model.AlienData, error)
	FindByID(alienID int) (*model.AlienData, error)
	Update(alienID int, data *model.AlienData) error
	Remove(alienID int) error
	FindLowestAliens(existingOnly bool) []*model.AlienData
}
