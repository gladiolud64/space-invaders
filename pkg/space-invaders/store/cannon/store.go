package cannon

import "space-invaders/pkg/space-invaders/domain/model"

type Store struct {
	cannonUI *model.CannonUI
}

func NewStore(
	cannonUI *model.CannonUI,
) *Store {
	st := &Store{cannonUI: cannonUI}
	return st
}

func (st *Store) GetCannonUI() *model.CannonUI {
	return st.cannonUI
}
