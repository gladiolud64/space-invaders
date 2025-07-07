package pkg

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp"
	resourceManager "github.com/qiwikgames/babos2d/pkg/engine/resources"
	fontManager "github.com/qiwikgames/babos2d/pkg/engine/resources/fonts"
	imageManager "github.com/qiwikgames/babos2d/pkg/engine/resources/images"
	"space-invaders/pkg/assets"
	"space-invaders/pkg/space-invaders/app/scenes"
)

func NewGame() {
	ebiten.SetWindowSize(576, 1024)
	resourceManager := resourceManager.NewResourceManager(
		fontManager.NewFontManager(),
		imageManager.NewImageManager())

	// attaching fonts
	{
		resourceManager.FontManager.Set(assets.FontPressStart2P, assets.FontPressStart2PB)
		resourceManager.FontManager.Set(assets.FontLevelScore, assets.FontPressStart2PB)
	}

	// attaching images
	{
		resourceManager.ImageManager.Set(assets.ImagesTitleBG, assets.ImagesTitleBGB)
		resourceManager.ImageManager.Set(assets.ImagesTitleBtnBG, assets.ImagesTitleBtnBGB)
		resourceManager.ImageManager.Set(assets.ImagesTitleBtnActiveBG, assets.ImagesTitleBtnActiveBGB)
		resourceManager.ImageManager.Set(assets.ImagesLevelCannon, assets.ImagesLevelCannonB)
		resourceManager.ImageManager.Set(assets.ImagesLevelAlien1, assets.ImagesLevelAlien1B)
		resourceManager.ImageManager.Set(assets.ImagesLevelAlien2, assets.ImagesLevelAlien2B)
		resourceManager.ImageManager.Set(assets.ImagesLevelAlien3, assets.ImagesLevelAlien3B)
		resourceManager.ImageManager.Set(assets.ImagesLevelAlien4, assets.ImagesLevelAlien4B)
		resourceManager.ImageManager.Set(assets.ImagesLevelAlien5, assets.ImagesLevelAlien5B)
	}

	resourceManager.Load()

	gameApp := gameapp.NewGameApp(&scenes.MainScene{}, resourceManager)

	gameApp.Run()
}
