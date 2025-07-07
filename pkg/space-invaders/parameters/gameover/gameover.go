package gameover

import (
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
)

const Key = "gave_over"

type Params struct {
}

func (p *Params) Get(ctx *gamecontext.Context) (ok bool) {
	if v := ctx.Get(Key); v != nil {
		if _, ok := v.(struct{}); ok {
			return ok
		}
	}
	return false
}

func (p *Params) Set(ctx *gamecontext.Context) {
	ctx.Put(Key, struct{}{})
}

func (p *Params) Unset(ctx *gamecontext.Context) {
	ctx.Unset(Key)
}
