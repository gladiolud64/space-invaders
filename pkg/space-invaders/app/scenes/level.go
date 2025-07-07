package scenes

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/gamecontext"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/input"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/scene"
	"github.com/qiwikgames/babos2d/pkg/engine/gameapp/vec2"
	resourceManager "github.com/qiwikgames/babos2d/pkg/engine/resources"
	"golang.org/x/image/font"
	"image/color"
	"log"
	"space-invaders/pkg/assets"
	alienCommands "space-invaders/pkg/space-invaders/command/alien"
	bulletCommands "space-invaders/pkg/space-invaders/command/bullet"
	"space-invaders/pkg/space-invaders/domain/model"
	alienHandlers "space-invaders/pkg/space-invaders/handler/alien"
	bulletHandlers "space-invaders/pkg/space-invaders/handler/bullet"
	cannonHandlers "space-invaders/pkg/space-invaders/handler/cannon"
	collisionHandler "space-invaders/pkg/space-invaders/handler/collision"
	scoreHandler "space-invaders/pkg/space-invaders/handler/score"
	"space-invaders/pkg/space-invaders/parameters/gameover"
	"space-invaders/pkg/space-invaders/parameters/gametime"
	alienRepository "space-invaders/pkg/space-invaders/repository/alien"
	bulletRepository "space-invaders/pkg/space-invaders/repository/bullet"
	cannonRepository "space-invaders/pkg/space-invaders/repository/cannon"
	alienStore "space-invaders/pkg/space-invaders/store/alien"
	bulletStore "space-invaders/pkg/space-invaders/store/bullet"
	cannonStore "space-invaders/pkg/space-invaders/store/cannon"
	collisionStore "space-invaders/pkg/space-invaders/store/coliision"
	scoreStore "space-invaders/pkg/space-invaders/store/score"
	alienRenderer "space-invaders/pkg/space-invaders/ui/renderer/alien"
	bulletRenderer "space-invaders/pkg/space-invaders/ui/renderer/bullet"
	cannonRenderer "space-invaders/pkg/space-invaders/ui/renderer/cannon"
	healthRenderer "space-invaders/pkg/space-invaders/ui/renderer/health"
	scoreRenderer "space-invaders/pkg/space-invaders/ui/renderer/score"
	"time"
)

type LevelScene struct {
	gameTime            time.Duration
	cannonMoveHandler   *cannonHandlers.MoveHandler
	cannonShootHandler  *cannonHandlers.ShootHandler
	bulletMoveHandler   *bulletHandlers.MoveHandler
	collisionHandler    *collisionHandler.Handler
	alienDieHandler     *alienHandlers.DieHandler
	alienMoveHandler    *alienHandlers.MoveHandler
	alienShootHandler   *alienHandlers.ShootHandler
	cannonDamageHandler *cannonHandlers.DamageHandler
	scoreHandler        *scoreHandler.Handler

	cannonRenderer *cannonRenderer.Renderer
	alienRenderer  *alienRenderer.Renderer
	bulletRenderer *bulletRenderer.Renderer
	healthRenderer *healthRenderer.Renderer
	scoreRenderer  *scoreRenderer.Renderer
}

func (l *LevelScene) Update(ctx *gamecontext.Context) error {
	gameTimeParams := &gametime.Params{GameTime: l.gameTime}
	gameTimeParams.Set(ctx)

	var gameOverParams gameover.Params
	if gameOverParams.Get(ctx) {

		var sceneParams scene.Params
		sceneParams.Scene = &LevelScene{}
		sceneParams.Set(ctx)

	}

	l.cannonShootHandler.Update(ctx)
	l.cannonMoveHandler.Update(ctx)
	l.bulletMoveHandler.Update(ctx)
	l.collisionHandler.Update(ctx)
	l.alienDieHandler.Update(ctx)
	l.alienMoveHandler.Update(ctx)
	l.alienShootHandler.Update(ctx)
	l.cannonDamageHandler.Update(ctx)
	l.scoreHandler.Update(ctx)

	l.gameTime++
	return nil
}

func (l *LevelScene) Draw(screen *ebiten.Image) error {

	l.healthRenderer.Draw(screen)
	l.bulletRenderer.Draw(screen)
	l.alienRenderer.Draw(screen)
	l.cannonRenderer.Draw(screen)
	l.scoreRenderer.Draw(screen)

	return nil
}

func (l *LevelScene) OnLoad(ctx *gamecontext.Context) error {
	ctx.LogicalHeight = 1024
	ctx.LogicalWidth = 576

	ctx.Unset(gameover.Key)

	var resourceManagerParams resourceManager.Params
	if !resourceManagerParams.Get(ctx) {
		log.Fatalf("no resource manager param in game context")
	}

	var initFont2p font.Face
	// fonts
	{
		ff, ok := resourceManagerParams.ResourceManager.FontManager.Get(assets.FontLevelScore)
		if !ok {
			log.Fatalf("no font attached to font manager")
		}
		initFont2p = ff
	}

	// models
	var (
		initCannonData *model.CannonData
	)
	{
		initCannonData = &model.CannonData{
			Pos:    vec2.NewVector(150., 660.),
			Size:   vec2.NewVector(64., 32.),
			Health: 3,
		}
	}

	// ui models
	var (
		initCannonUI       *model.CannonUI
		initAlien1UI       *model.AlienUI
		initAlien2UI       *model.AlienUI
		initAlien3UI       *model.AlienUI
		initAlien4UI       *model.AlienUI
		initAlien5UI       *model.AlienUI
		initCannonBulletUI *model.BulletUI
		initAlienBulletUI  *model.BulletUI
	)
	{

		cannonImage, ok := resourceManagerParams.ResourceManager.ImageManager.Get(assets.ImagesLevelCannon)
		if !ok {
			panic(fmt.Sprintf("image is missing: %s", assets.ImagesLevelCannon.Name))
		}
		initCannonUI = &model.CannonUI{Image: cannonImage}

		alien1Image, ok := resourceManagerParams.ResourceManager.ImageManager.Get(assets.ImagesLevelAlien1)
		if !ok {
			panic(fmt.Sprintf("image is missing: %s", assets.ImagesLevelAlien1.Name))
		}
		initAlien1UI = &model.AlienUI{Image: alien1Image}

		alien2Image, ok := resourceManagerParams.ResourceManager.ImageManager.Get(assets.ImagesLevelAlien2)
		if !ok {
			panic(fmt.Sprintf("image is missing: %s", assets.ImagesLevelAlien2.Name))
		}
		initAlien2UI = &model.AlienUI{Image: alien2Image}

		alien3Image, ok := resourceManagerParams.ResourceManager.ImageManager.Get(assets.ImagesLevelAlien3)
		if !ok {
			panic(fmt.Sprintf("image is missing: %s", assets.ImagesLevelAlien3.Name))
		}
		initAlien3UI = &model.AlienUI{Image: alien3Image}

		alien4Image, ok := resourceManagerParams.ResourceManager.ImageManager.Get(assets.ImagesLevelAlien4)
		if !ok {
			panic(fmt.Sprintf("image is missing: %s", assets.ImagesLevelAlien4.Name))
		}
		initAlien4UI = &model.AlienUI{Image: alien4Image}

		alien5Image, ok := resourceManagerParams.ResourceManager.ImageManager.Get(assets.ImagesLevelAlien5)
		if !ok {
			panic(fmt.Sprintf("image is missing: %s", assets.ImagesLevelAlien5.Name))
		}
		initAlien5UI = &model.AlienUI{Image: alien5Image}

		cannonBulletImage := ebiten.NewImage(4, 8)
		cannonBulletImage.Fill(color.RGBA{
			R: 106,
			G: 190,
			B: 48,
			A: 255,
		})
		initCannonBulletUI = &model.BulletUI{Image: cannonBulletImage}

		alienBulletImage := ebiten.NewImage(4, 8)
		alienBulletImage.Fill(color.RGBA{
			R: 203,
			G: 219,
			B: 252,
			A: 255,
		})
		initAlienBulletUI = &model.BulletUI{Image: alienBulletImage}

	}

	// repository
	var (
		initCannonRepository cannonRepository.Repository
		initAlienRepository  alienRepository.Repository
		initBulletRepository bulletRepository.Repository
	)
	{
		initCannonRepository = cannonRepository.NewRAMRepository()
		initCannonRepository.Set(initCannonData)

		initAlienRepository = alienRepository.NewRAMRepository()

		initBulletRepository = bulletRepository.NewRAMRepository()
	}

	// commands
	var (
		initSpawnCommand       *alienCommands.SpawnCommand
		initBulletSpawnCommand *bulletCommands.SpawnCommand
	)
	{
		initSpawnCommand = alienCommands.NewSpawnCommand(initAlienRepository)
		initBulletSpawnCommand = bulletCommands.NewSpawnCommand(initBulletRepository)
	}

	// stores
	var (
		initCannonStore    *cannonStore.Store
		initAlienStore     *alienStore.Store
		initBulletStore    *bulletStore.Store
		initCollisionStore *collisionStore.Store
		initScoreStore     *scoreStore.Store
		initAlienDieStore  *alienStore.DieStore
	)
	{
		initCannonStore = cannonStore.NewStore(initCannonUI)
		initAlienStore = alienStore.NewStore(initAlien1UI, initAlien2UI, initAlien3UI, initAlien4UI, initAlien5UI)
		initBulletStore = bulletStore.NewStore(initAlienBulletUI, initCannonBulletUI)
		initCollisionStore = collisionStore.NewStore()
		initAlienDieStore = alienStore.NewDieStore()
		initScoreStore = scoreStore.NewStore(initFont2p)
	}

	// handlers
	{
		l.cannonMoveHandler = cannonHandlers.NewMoveHandler(
			input.NewInput(&input.EbitenKeyboardAdapter{}),
			initCannonRepository)
		l.cannonShootHandler = cannonHandlers.NewShootHandler(
			input.NewInput(&input.EbitenKeyboardAdapter{}),
			initBulletSpawnCommand,
			initCannonRepository)
		l.bulletMoveHandler = bulletHandlers.NewMoveHandler(initBulletRepository)
		l.collisionHandler = collisionHandler.NewHandler(initCannonRepository, initAlienRepository, initBulletRepository, initCollisionStore)
		l.alienDieHandler = alienHandlers.NewDieHandler(initCollisionStore, initAlienRepository, initAlienDieStore)
		l.alienMoveHandler = alienHandlers.NewMoveHandler(initAlienRepository)
		l.alienShootHandler = alienHandlers.NewShootHandler(initAlienRepository, initBulletSpawnCommand)
		l.cannonDamageHandler = cannonHandlers.NewDamageHandler(initCollisionStore, initCannonRepository)
		l.scoreHandler = scoreHandler.NewHandler(initScoreStore, initAlienDieStore)
	}

	// renderers
	{
		l.cannonRenderer = cannonRenderer.NewRenderer(initCannonRepository, initCannonStore)
		l.alienRenderer = alienRenderer.NewRenderer(initAlienRepository, initAlienStore)
		l.bulletRenderer = bulletRenderer.NewRenderer(initBulletStore, initBulletRepository)
		l.healthRenderer = healthRenderer.NewRenderer(initCannonRepository, initCannonStore)
		l.scoreRenderer = scoreRenderer.NewRenderer(initScoreStore)
	}

	initSpawnCommand.Do(ctx)
	return nil
}

func (l *LevelScene) OnDestroy(ctx *gamecontext.Context) error {
	ctx.LogicalHeight = 576
	ctx.LogicalWidth = 1024
	return nil
}
