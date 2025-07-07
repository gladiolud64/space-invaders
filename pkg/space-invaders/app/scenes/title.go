package scenes

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/input"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/scene"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/vec2"
	resourceManager "github.com/qiwikgames/babos2d/pkg/engine/resources"
	"golang.org/x/image/font"
	"image/color"
	"log"
	"os"
	"space-invaders/pkg/assets"
	btnHandlers "space-invaders/pkg/space-invaders/handler/btn"
	"space-invaders/pkg/space-invaders/parameters/gametime"
	btnStore "space-invaders/pkg/space-invaders/store/btn"
	"space-invaders/pkg/space-invaders/ui/button"
	"time"
)

type TitleScene struct {
	bgImage     *ebiten.Image
	textFont    font.Face
	newGameBtn  *button.Button
	exitGameBtn *button.Button

	btnBg       *ebiten.Image
	btnBgActive *ebiten.Image

	inputDriver *input.Input

	selectHandler *btnHandlers.SelectHandler

	gameTime time.Duration

	store    *btnStore.SelectHandlerStore
	btnSlice []*button.Button
}

func (t *TitleScene) Update(ctx *gamecontext.Context) error {
	gameTimeParams := &gametime.Params{GameTime: t.gameTime}
	gameTimeParams.Set(ctx)

	t.newGameBtn.Update(ctx)
	t.exitGameBtn.Update(ctx)
	t.selectHandler.Update(ctx)

	enterState := t.inputDriver.GetButtonState(ebiten.KeyEnter)
	if enterState == input.KeyStatePressed || enterState == input.KeyStateHold {
		activeBtnIdx := t.store.GetActiveButtonIdx()
		t.btnSlice[activeBtnIdx].TriggerOnClick(ctx)
	}

	t.gameTime++
	return nil
}

func (t *TitleScene) Draw(screen *ebiten.Image) error {
	bgOpt := &ebiten.DrawImageOptions{}
	screen.DrawImage(t.bgImage, bgOpt)

	t.newGameBtn.Draw(screen)
	t.exitGameBtn.Draw(screen)

	return nil
}

func (t *TitleScene) OnLoad(ctx *gamecontext.Context) error {
	var resourceManagerParams resourceManager.Params
	if !resourceManagerParams.Get(ctx) {
		log.Fatalf("no resource manager param in game context")
	}

	var font2p font.Face
	// fonts
	{
		ff, ok := resourceManagerParams.ResourceManager.FontManager.Get(assets.FontPressStart2P)
		if !ok {
			log.Fatalf("no font attached to font manager")
		}
		font2p = ff
	}

	// images
	{
		var img *ebiten.Image
		img, ok := resourceManagerParams.ResourceManager.ImageManager.Get(assets.ImagesTitleBG)
		if !ok {
			log.Fatalf("image with key=%s not found", assets.ImagesTitleBG.Name)
		}
		t.bgImage = img

		img, ok = resourceManagerParams.ResourceManager.ImageManager.Get(assets.ImagesTitleBtnBG)
		if !ok {
			log.Fatalf("image with key=%s not found", assets.ImagesTitleBtnBG.Name)
		}
		t.btnBg = img

		img, ok = resourceManagerParams.ResourceManager.ImageManager.Get(assets.ImagesTitleBtnActiveBG)
		if !ok {
			log.Fatalf("image with key=%s not found", assets.ImagesTitleBtnActiveBG.Name)
		}
		t.btnBgActive = img
	}

	// layout
	{
		t.newGameBtn = button.NewButton(t.btnBg, vec2.NewVector(500., 450.)).
			WithText("New game", font2p).WithTextColor(color.White)

		t.newGameBtn.SetOnClickListener(func(ctx *gamecontext.Context, b *button.Button) {
			params := &scene.Params{Scene: &LevelScene{}}
			params.Set(ctx)
		})

		t.exitGameBtn = button.NewButton(t.btnBg, vec2.NewVector(500., 550.)).
			WithText("Exit", font2p).WithTextColor(color.White)

		t.exitGameBtn.SetOnClickListener(func(ctx *gamecontext.Context, b *button.Button) {
			os.Exit(1)
		})

		t.btnSlice = append(t.btnSlice, t.newGameBtn, t.exitGameBtn)
	}

	t.inputDriver = input.NewInput(&input.EbitenKeyboardAdapter{})
	t.store = btnStore.NewSelectHandlerStore()
	// handlers
	{
		t.selectHandler = btnHandlers.NewSelectHandler(
			t.inputDriver,
			t.store,
			func(activeBtn *button.Button) {
				activeBtn.WithBgImage(t.btnBgActive)
			},
			t.newGameBtn, t.exitGameBtn)
	}
	return nil
}

func (t *TitleScene) OnDestroy(ctx *gamecontext.Context) error {
	return nil
}
