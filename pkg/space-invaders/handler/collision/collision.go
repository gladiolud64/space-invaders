package collision

import (
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"math"
	"space-invaders/pkg/space-invaders/domain/model"
	alienRepository "space-invaders/pkg/space-invaders/repository/alien"
	bulletRepository "space-invaders/pkg/space-invaders/repository/bullet"
	cannonRepository "space-invaders/pkg/space-invaders/repository/cannon"
	collisionStore "space-invaders/pkg/space-invaders/store/coliision"
	"time"
)

const (
	CollisionTop    string = "TOP"
	CollisionBottom string = "BOT"
	CollisionLeft   string = "LEF"
	CollisionRight  string = "RIG"
	NoCollision     string = "NOCOL"
)

type Handler struct {
	cannonRepository cannonRepository.Repository
	alienRepository  alienRepository.Repository
	bulletRepository bulletRepository.Repository
	collisionStore   *collisionStore.Store

	gameTime time.Duration
}

func NewHandler(
	cannonRepository cannonRepository.Repository,
	alienRepository alienRepository.Repository,
	bulletRepository bulletRepository.Repository,
	collisionStore *collisionStore.Store,
) *Handler {
	h := &Handler{
		cannonRepository: cannonRepository,
		alienRepository:  alienRepository,
		bulletRepository: bulletRepository,
		collisionStore:   collisionStore,
	}
	return h
}

func (h *Handler) Update(ctx *gamecontext.Context) {
	// TODO: add bullet collisions

	// check cannon's bullets collisions with aliens
	cannonBullets, _ := h.bulletRepository.FindByBulletOrigin(model.OriginPlayer)

	const collisionDelta float64 = 1

	aliens, _ := h.alienRepository.FindAll()
	for _, alienData := range aliens {
		for _, bulletData := range cannonBullets {
			// check aabb collisions

			// bottom dot
			dotPos := bulletData.Pos.Y + bulletData.Size.Y
			if val := _clamp(alienData.Pos.Y, alienData.Pos.Y+alienData.Size.Y, dotPos); !_equal_delta(val, dotPos, collisionDelta) {
				continue
			}

			// top dot
			dotPos = bulletData.Pos.Y
			if val := _clamp(alienData.Pos.Y, alienData.Pos.Y+alienData.Size.Y, dotPos); !_equal_delta(val, dotPos, collisionDelta) {
				continue
			}

			// left dot
			dotPos = bulletData.Pos.X
			if val := _clamp(alienData.Pos.X, alienData.Pos.X+alienData.Size.X, dotPos); !_equal_delta(val, dotPos, collisionDelta) {
				continue
			}

			// right dot
			dotPos = bulletData.Pos.X + bulletData.Size.X
			if val := _clamp(alienData.Pos.X, alienData.Pos.X+alienData.Size.X, dotPos); !_equal_delta(val, dotPos, collisionDelta) {
				continue
			}

			//log.Println("collided!")
			// bullet collides alien
			h.collisionStore.SetCollidedWith(&alienData.ID, &bulletData.Origin)
			//h.alienRepository.Remove(alienData.ID)
			h.bulletRepository.Remove(bulletData.ID)
			return
		}
	}

	cannonBullets, _ = h.bulletRepository.FindByBulletOrigin(model.OriginAlien)

	cannonData := h.cannonRepository.Get()
	for _, bulletData := range cannonBullets {
		// check aabb collisions

		// bottom dot
		dotPos := bulletData.Pos.Y + bulletData.Size.Y
		if val := _clamp(cannonData.Pos.Y, cannonData.Pos.Y+cannonData.Size.Y, dotPos); !_equal_delta(val, dotPos, collisionDelta) {
			continue
		}

		// top dot
		dotPos = bulletData.Pos.Y
		if val := _clamp(cannonData.Pos.Y, cannonData.Pos.Y+cannonData.Size.Y, dotPos); !_equal_delta(val, dotPos, collisionDelta) {
			continue
		}

		// left dot
		dotPos = bulletData.Pos.X
		if val := _clamp(cannonData.Pos.X, cannonData.Pos.X+cannonData.Size.X, dotPos); !_equal_delta(val, dotPos, collisionDelta) {
			continue
		}

		dotPos = bulletData.Pos.X + bulletData.Size.X
		if val := _clamp(cannonData.Pos.X, cannonData.Pos.X+cannonData.Size.X, dotPos); !_equal_delta(val, dotPos, collisionDelta) {
			continue
		}

		h.collisionStore.SetCollidedWith(nil, &bulletData.Origin)
		h.bulletRepository.Remove(bulletData.ID)
		return
	}

	h.collisionStore.SetCollidedWith(nil, nil)

}

// Clamp function.
//
// https://en.wikipedia.org/wiki/Clamping_(graphics)
func _clamp(min, max, value float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// Compares two floats with given delta.
func _equal_delta(v1, v2, delta float64) bool {
	return math.Abs(v1-v2) < delta
}
