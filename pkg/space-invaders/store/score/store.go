package score

import "golang.org/x/image/font"

const scoreDelta = 15

type Store struct {
	score         int
	scoreFontFace font.Face
}

func NewStore(scoreFontFace font.Face) *Store {
	st := &Store{
		scoreFontFace: scoreFontFace,
	}
	return st
}

func (st *Store) Score() int {
	return st.score
}

func (st *Store) ScoreFontFace() font.Face {
	return st.scoreFontFace
}

func (st *Store) AddDiedAlienScore() {
	st.score += scoreDelta
}
