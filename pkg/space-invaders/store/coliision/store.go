package coliision

// Store keeps track of the most recent collision between objects
type Store struct {
	entityID *int // ID of the most recently collided object
	origin   *int // Type of the entity that sent the collidable object (e.g., player or alien)
}

func NewStore() *Store {
	return &Store{}
}

func (s *Store) SetCollidedWith(entityID, origin *int) {
	s.origin = origin
	s.entityID = entityID
}

// CollidedWith возвращает nil, если мяч ни с чем не сталкивается
func (s *Store) CollidedWith() (entityID *int, origin *int) {
	return s.entityID, s.origin
}
