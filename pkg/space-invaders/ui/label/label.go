package label

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/vec2"
	"golang.org/x/image/font"
	"image/color"
	"math"
)

type Label struct {
	text      string
	textColor color.Color
	pos       *vec2.Vector[float64] // has embed X, Y

	textFF  font.Face
	bgImage *ebiten.Image
}

func NewLabel(
	bg *ebiten.Image,
	pos *vec2.Vector[float64],
) *Label {

	b := &Label{
		pos:     pos,
		bgImage: bg,
	}
	if b.textColor == nil {
		b.textColor = color.Black
	}

	return b
}

func (l *Label) WithText(text string) *Label {
	l.text = text
	return l
}

func (l *Label) WithTextFont(text string, ff font.Face) *Label {
	l.text = text
	l.textFF = ff
	return l
}

func (l *Label) WithTextColor(clr color.Color) *Label {
	l.textColor = clr
	return l
}

func (l *Label) WithBgImage(bgImage *ebiten.Image) *Label {
	l.bgImage = bgImage
	return l
}

// READ ONLY
func (l *Label) BgImage() *ebiten.Image {
	return l.bgImage
}

func (l *Label) Draw(screen *ebiten.Image) error {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(l.pos.X, l.pos.Y)
	screen.DrawImage(l.bgImage, op)
	if l.textFF == nil {
		return nil
	}

	op = &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleWithColor(l.textColor)
	textPosX := l.pos.X
	textPosY := l.pos.Y

	bgImageBounds := l.bgImage.Bounds()

	_, advance := font.BoundString(l.textFF, l.text)
	//log.Printf("%#v", advance.Floor())
	textPosY += math.Abs(float64(l.textFF.Metrics().Descent.Floor())) + float64(bgImageBounds.Max.Y/2)
	textPosX += float64(bgImageBounds.Max.X/2) - float64(advance.Floor()/2)
	op.GeoM.Translate(textPosX, textPosY)

	text.DrawWithOptions(screen, l.text, l.textFF, op)
	return nil
}
