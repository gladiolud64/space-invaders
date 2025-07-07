package btn

// SelectHandlerStore слой ViewModel для обработчика и кнопок
type SelectHandlerStore struct {
	activeButtonIdx int
}

func NewSelectHandlerStore() *SelectHandlerStore {
	return &SelectHandlerStore{}
}

func (hs *SelectHandlerStore) GetActiveButtonIdx() int {
	return hs.activeButtonIdx
}

func (hs *SelectHandlerStore) SetActiveButtonIdx(idx int) {
	hs.activeButtonIdx = idx
}
