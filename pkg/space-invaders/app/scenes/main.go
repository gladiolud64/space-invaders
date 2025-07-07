package scenes

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/scene"
)

type MainScene struct {
}

func (m *MainScene) Update(ctx *gamecontext.Context) error {
	return nil
}

func (m *MainScene) Draw(screen *ebiten.Image) error {
	return nil
}

func (m *MainScene) OnLoad(ctx *gamecontext.Context) error {
	ctx.LogicalHeight = 720
	ctx.LogicalWidth = 1280

	var sceneParams scene.Params
	sceneParams.Scene = &TitleScene{}
	sceneParams.Set(ctx)
	return nil
}

func (m *MainScene) OnDestroy(ctx *gamecontext.Context) error {
	return nil
}
