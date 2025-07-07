package button

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/vec2"
	"golang.org/x/image/font"
	"image/color"
	"math"
)

type Button struct {
	text      string
	textColor color.Color
	pos       *vec2.Vector[float64] // has embed X, Y

	textFF  font.Face
	bgImage *ebiten.Image

	onClickFunc func(ctx *gamecontext.Context, b *Button)
}

func NewButton(
	bg *ebiten.Image,
	pos *vec2.Vector[float64],
) *Button {

	b := &Button{
		pos:     pos,
		bgImage: bg,
	}
	if b.textColor == nil {
		b.textColor = color.Black
	}

	return b
}

func (b *Button) WithText(text string, ff font.Face) *Button {
	b.text = text
	b.textFF = ff
	return b
}

func (b *Button) WithTextColor(clr color.Color) *Button {
	b.textColor = clr
	return b
}

func (b *Button) WithBgImage(bgImage *ebiten.Image) *Button {
	b.bgImage = bgImage
	return b
}

func (b *Button) SetOnClickListener(fn func(ctx *gamecontext.Context, b *Button)) {
	b.onClickFunc = fn
}

// READ ONLY
func (b *Button) BgImage() *ebiten.Image {
	return b.bgImage
}

func (b *Button) TriggerOnClick(ctx *gamecontext.Context) {
	b.onClickFunc(ctx, b)
}

func (b *Button) Update(ctx *gamecontext.Context) error {
	_x, _y := ebiten.CursorPosition()
	x := float64(_x)
	y := float64(_y)

	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		return nil
	}

	bgImageBounds := b.bgImage.Bounds()

	// Check if the cursor is within the button boundaries
	if x > b.pos.X && x < b.pos.X+float64(bgImageBounds.Max.X) &&
		y > b.pos.Y && y < b.pos.Y+float64(bgImageBounds.Max.Y) {
		// Cursor is within the button, invoke onClickFunc
		if b.onClickFunc != nil {
			b.TriggerOnClick(ctx)
		}
	}

	return nil
}

func (b *Button) Draw(screen *ebiten.Image) error {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(b.pos.X, b.pos.Y)
	screen.DrawImage(b.bgImage, op)
	if b.textFF == nil {
		return nil
	}

	op = &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleWithColor(b.textColor)
	textPosX := b.pos.X
	textPosY := b.pos.Y

	bgImageBounds := b.bgImage.Bounds()

	_, advance := font.BoundString(b.textFF, b.text)
	//log.Printf("%#v", advance.Floor())
	textPosY += math.Abs(float64(b.textFF.Metrics().Descent.Floor())) + float64(bgImageBounds.Max.Y/2)
	textPosX += float64(bgImageBounds.Max.X/2) - float64(advance.Floor()/2)
	op.GeoM.Translate(textPosX, textPosY)

	text.DrawWithOptions(screen, b.text, b.textFF, op)
	return nil
}
