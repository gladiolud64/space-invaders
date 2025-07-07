package bullet

import "space-invaders/pkg/space-invaders/domain/model"

type Store struct {
	alienBulletUI  *model.BulletUI
	cannonBulletUI *model.BulletUI
}

func NewStore(
	alienBulletUI *model.BulletUI,
	cannonBulletUI *model.BulletUI,
) *Store {
	st := &Store{
		alienBulletUI:  alienBulletUI,
		cannonBulletUI: cannonBulletUI,
	}
	return st
}

func (st *Store) GetAlienBulletUI() *model.BulletUI {
	return st.alienBulletUI
}

func (st *Store) GetCannonBulletUI() *model.BulletUI {
	return st.cannonBulletUI
}
