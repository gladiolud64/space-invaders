package alien

import (
	"fmt"
	"space-invaders/pkg/space-invaders/domain/model"
)

type RAMRepository struct {
	aliensMatrix     [][]*model.AlienData
	lowestAlienSlice []int
}

func NewRAMRepository() *RAMRepository {
	r := &RAMRepository{
		aliensMatrix: make([][]*model.AlienData, 0),
		// Индексы самых нижних пришельцев, от которых спавнятся пули, для каждой колонки
		lowestAlienSlice: make([]int, 0),
	}
	return r
}

func (r *RAMRepository) AddRow(aliens ...*model.AlienData) error {
	r.aliensMatrix = append(r.aliensMatrix, aliens)
	if len(r.lowestAlienSlice) == 0 {
		for i := 0; i < len(aliens); i++ {
			r.lowestAlienSlice = append(r.lowestAlienSlice, 0)
		}
	}
	for i := 0; i < len(aliens); i++ {
		r.lowestAlienSlice[i] += 1
	}

	return nil
}

func (r *RAMRepository) FindAll() ([]model.AlienData, error) {
	res := make([]model.AlienData, 0)
	for _, aliensRow := range r.aliensMatrix {
		for _, alienData := range aliensRow {
			if alienData == nil {
				continue
			}
			res = append(res, *alienData)
		}
	}
	return res, nil
}

func (r *RAMRepository) FindAllRows() ([][]model.AlienData, error) {
	res := make([][]model.AlienData, 0)
	for _, aliensRow := range r.aliensMatrix {
		subRes := make([]model.AlienData, 0, len(aliensRow))
		for _, alienData := range aliensRow {
			if alienData == nil {
				continue
			}
			subRes = append(subRes, *alienData)
		}
		res = append(res, subRes)
	}
	return res, nil
}

func (r *RAMRepository) FindByID(alienID int) (*model.AlienData, error) {
	var (
		row int
		col int
	)

	for alienRow, aliensRow := range r.aliensMatrix {
		for alienCol, alienData := range aliensRow {
			if alienData.ID == alienID {
				row = alienRow
				col = alienCol
				break
			}
		}
	}
	if col == -1 {
		return nil, fmt.Errorf("search: alient with id=%d not found", alienID)
	}

	return &*r.aliensMatrix[row][col], nil
}

func (r *RAMRepository) Update(alienID int, data *model.AlienData) error {
	var (
		row int
		col int
	)

	for alienRow, aliensRow := range r.aliensMatrix {
		for alienCol, alienData := range aliensRow {
			if alienData == nil {
				continue
			}
			if alienData.ID == alienID {
				row = alienRow
				col = alienCol
				break
			}
		}
	}
	if col == -1 {
		return fmt.Errorf("search: alient with id=%d not found", alienID)
	}

	r.aliensMatrix[row][col].Pos.WithXY(data.Pos.X, data.Pos.Y)
	r.aliensMatrix[row][col].Size.WithXY(data.Size.X, data.Size.Y)

	return nil
}

func (r *RAMRepository) Remove(alienID int) error {
	var (
		row int
		col int
	)

	for alienRow, aliensRow := range r.aliensMatrix {
		for alienCol, alienData := range aliensRow {
			if alienData == nil {
				continue
			}

			if alienData.ID == alienID {
				row = alienRow
				col = alienCol
				break
			}
		}
	}
	if col == -1 {
		return fmt.Errorf("search: alient with id=%d not found", alienID)
	}

	//log.Printf("before col=%d, r.lowestAlienSlice[col]=%d", col, r.lowestAlienSlice[col])
	r.lowestAlienSlice[col]--
	//log.Printf("after col=%d, r.lowestAlienSlice[col]=%d", col, r.lowestAlienSlice[col])

	//r.aliensMatrix[row] = append(r.aliensMatrix[row][:col], r.aliensMatrix[row][col+1:]...)
	r.aliensMatrix[row][col] = nil
	return nil
}

func (r *RAMRepository) FindLowestAliens(existingOnly bool) []*model.AlienData {
	// TODO: fix bug

	//defer func() {
	//	if r := recover(); r != nil {
	//		time.Sleep(math.MaxInt)
	//	}
	//}()

	res := make([]*model.AlienData, 0)

	alienColsLen := len(r.aliensMatrix)   // 5
	alienRowLen := len(r.aliensMatrix[0]) // 11
	for i := 0; i < alienRowLen; i++ {
		for j := alienColsLen; j > 0; j-- {
			alienData := r.aliensMatrix[j-1][i]
			if alienData == nil {
				continue
			}

			res = append(res, &*alienData)
			break

		}
	}

	//for row, lowestAlienIdx := range r.lowestAlienSlice {
	//	//log.Println(row, lowestAlienIdx)
	//	if lowestAlienIdx < 1 {
	//		if !existingOnly {
	//			res = append(res, nil)
	//		}
	//		continue
	//	}
	//	log.Println(lowestAlienIdx-1, row)
	//	res = append(res, &*r.aliensMatrix[lowestAlienIdx-1][row])
	//}

	return res
}
