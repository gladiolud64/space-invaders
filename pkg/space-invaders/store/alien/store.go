package alien

import "space-invaders/pkg/space-invaders/domain/model"

type Store struct {
	alien1UI *model.AlienUI
	alien2UI *model.AlienUI
	alien3UI *model.AlienUI
	alien4UI *model.AlienUI
	alien5UI *model.AlienUI
}

func NewStore(
	alien1UI *model.AlienUI,
	alien2UI *model.AlienUI,
	alien3UI *model.AlienUI,
	alien4UI *model.AlienUI,
	alien5UI *model.AlienUI,
) *Store {
	st := &Store{
		alien1UI: alien1UI,
		alien2UI: alien2UI,
		alien3UI: alien3UI,
		alien4UI: alien4UI,
		alien5UI: alien5UI,
	}
	return st
}

func (st *Store) GetAlienUI(varIdx int) *model.AlienUI {
	switch varIdx {
	case 1:
		return st.alien1UI
	case 2:
		return st.alien2UI
	case 3:
		return st.alien3UI
	case 4:
		return st.alien4UI
	case 5:
		return st.alien5UI
	default:
		return nil
	}
}
