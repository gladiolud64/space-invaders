package button

import "github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"

const (
	ButtonClickedKey = "button_clicked"
)

type Params struct {
	Clicked bool
}

func (p *Params) Get(ctx *gamecontext.Context) {
	if v := ctx.Get(ButtonClickedKey); v != nil {
		p.Clicked = true
	}
}

func (p *Params) Set(ctx *gamecontext.Context) {
	ctx.Put(ButtonClickedKey, struct{}{})
}
