package gametime

import (
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"time"
)

const GameTimeKey = "game_time"

type Params struct {
	GameTime time.Duration
}

func (p *Params) Get(ctx *gamecontext.Context) (ok bool) {
	if v := ctx.Get(GameTimeKey); v != nil {
		if casted, ok := v.(time.Duration); ok {
			p.GameTime = casted
			return ok
		}
	}
	return false
}

func (p *Params) Set(ctx *gamecontext.Context) {
	ctx.Put(GameTimeKey, p.GameTime)
}

func (p *Params) Unset(ctx *gamecontext.Context) {
	ctx.Unset(GameTimeKey)
}
