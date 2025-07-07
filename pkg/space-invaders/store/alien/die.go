package alien

// DieStore хранит количество умерших пришельцев в текущий тик
type DieStore struct {
	cnt int
}

func NewDieStore() *DieStore {
	ds := &DieStore{}
	return ds
}

func (ds *DieStore) Increment() {
	ds.cnt++
}

func (ds *DieStore) Decrement() {
	ds.cnt--
}

func (ds *DieStore) Count() int {
	return ds.cnt
}
