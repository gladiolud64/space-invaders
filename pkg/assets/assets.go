package assets

import (
	_ "embed"
	fontManager "github.com/qiwikgames/babos2d/pkg/engine/resources/fonts"
	imageManager "github.com/qiwikgames/babos2d/pkg/engine/resources/images"
)

var (
	FontPressStart2P = &fontManager.FontSettings{
		Name:    "pressstart2p.ttf",
		Size:    24,
		DPI:     90,
		Hinting: 16,
	}

	FontLevelScore = &fontManager.FontSettings{
		Name:    "pressstart2p.ttf",
		Size:    16,
		DPI:     90,
		Hinting: 16,
	}
)

var (
	//go:embed fonts/pressstart2p.ttf
	FontPressStart2PB []byte
)

var (
	ImagesTitleBG          = &imageManager.ImageSettings{Name: "title_bg.png"}
	ImagesTitleBtnBG       = &imageManager.ImageSettings{Name: "btn_bg.png"}
	ImagesTitleBtnActiveBG = &imageManager.ImageSettings{Name: "btn_bg_active.png"}
	ImagesLevelCannon      = &imageManager.ImageSettings{Name: "level-cannon.png"}
	ImagesLevelAlien1      = &imageManager.ImageSettings{Name: "level-alien1.png"}
	ImagesLevelAlien2      = &imageManager.ImageSettings{Name: "level-alien2.png"}
	ImagesLevelAlien3      = &imageManager.ImageSettings{Name: "level-alien3.png"}
	ImagesLevelAlien4      = &imageManager.ImageSettings{Name: "level-alien4.png"}
	ImagesLevelAlien5      = &imageManager.ImageSettings{Name: "level-alien5.png"}
)
var (
	//go:embed images/title-bg.png
	ImagesTitleBGB []byte

	//go:embed images/title-btn-bg.png
	ImagesTitleBtnBGB []byte

	//go:embed images/title-btn-bg-active.png
	ImagesTitleBtnActiveBGB []byte

	//go:embed images/level-cannon.png
	ImagesLevelCannonB []byte

	//go:embed images/level-alien1.png
	ImagesLevelAlien1B []byte

	//go:embed images/level-alien2.png
	ImagesLevelAlien2B []byte

	//go:embed images/level-alien3.png
	ImagesLevelAlien3B []byte

	//go:embed images/level-alien4.png
	ImagesLevelAlien4B []byte

	//go:embed images/level-alien5.png
	ImagesLevelAlien5B []byte
)
