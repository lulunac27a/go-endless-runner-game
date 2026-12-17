package main

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	ScreenWidth  = 800
	ScreenHeight = 450
	GroundY      = 360.0
	PlayerX      = 110.0
	PlayerW      = 34.0
	PlayerH      = 44.0
	Gravity      = 0.85
	JumpVelocity = -15.5
)

type EntityType int

const (
	TypeObstacle EntityType = iota
	TypeCoin
	TypeStar
	TypeGem
)

type Entity struct {
	X, Y   float64
	W, H   float64
	Kind   EntityType
	Active bool
}

type Upgrades struct {
	BaseMultiplierLvl int
	CoinValueLvl      int
	PowerupDurLvl     int
}

type Game struct {
	playerY       float64
	playerVY      float64
	isGrounded    bool
	entities      []Entity
	spawnTimer    int
	speed         float64
	score         float64
	coins         int
	totalBank     int
	streak        int
	shieldActive  bool
	magnetTimer   int
	doublePtsTime int
	gameOver      bool
	upgrades      Upgrades
}

func NewGame() *Game {
	g := &Game{
		upgrades: Upgrades{
			BaseMultiplierLvl: 1,
			CoinValueLvl:      1,
			PowerupDurLvl:     1,
		},
	}
	g.resetRun()
	return g
}

func (g *Game) resetRun() {
	g.playerY = GroundY - PlayerH
	g.playerVY = 0
	g.isGrounded = true
	g.entities = nil
	g.spawnTimer = 45
	g.speed = 6.5
	g.score = 0
	g.coins = 0
	g.streak = 0
	g.shieldActive = false
	g.magnetTimer = 0
	g.doublePtsTime = 0
	g.gameOver = false
}

func (g *Game) getMultiplier() float64 {
	mult := 1.0 + float64(g.upgrades.BaseMultiplierLvl-1)*0.5
	mult += float64(g.streak/5) * 0.25
	if g.doublePtsTime > 0 {
		mult *= 2.0
	}
	return mult
}

func (g *Game) spawnEntity() {
	roll := rand.Intn(100)
	var e Entity
	e.X = ScreenWidth + 30
	e.Active = true

	switch {
	case roll < 42: // Red Spike Obstacle
		e.Kind = TypeObstacle
		e.W, e.H = 28, 38
		e.Y = GroundY - e.H
		g.spawnTimer = 50 + rand.Intn(35)
	case roll < 82: // Gold Coin (spawned on ground or jump arc)
		e.Kind = TypeCoin
		e.W, e.H = 22, 22
		if rand.Intn(2) == 0 {
			e.Y = GroundY - e.H - 8
		} else {
			e.Y = GroundY - e.H - 95
		}
		g.spawnTimer = 28 + rand.Intn(20)
	case roll < 91: // Cyan Power-Up Star
		e.Kind = TypeStar
		e.W, e.H = 26, 26
		e.Y = GroundY - e.H - 65
		g.spawnTimer = 45
	default: // Magenta Bonus Gem
		e.Kind = TypeGem
		e.W, e.H = 24, 24
		e.Y = GroundY - e.H - 85
		g.spawnTimer = 45
	}

	g.entities = append(g.entities, e)
}

func (g *Game) collectItem(kind EntityType) {
	switch kind {
	case TypeCoin:
		val := g.upgrades.CoinValueLvl
		g.coins += val
		g.streak++
		g.score += float64(15*val) * g.getMultiplier()
	case TypeStar:
		// 60 FPS ticks: 360 frames = 6 seconds base + 2.5s per upgrade level
		duration := 360 + (g.upgrades.PowerupDurLvl-1)*150
		g.shieldActive = true
		g.magnetTimer = duration
		g.doublePtsTime = duration
		g.score += 75 * g.getMultiplier()
	case TypeGem:
		g.streak += 3
		g.coins += 3 * g.upgrades.CoinValueLvl
		g.score += 150 * g.getMultiplier()
	}
}

func rectsOverlap(ax, ay, aw, ah, bx, by, bw, bh float64) bool {
	return ax < bx+bw && ax+aw > bx && ay < by+bh && ay+ah > by
}

func (g *Game) Update() error {
	if g.gameOver {
		g.updateShop()
		return nil
	}

	// Jump input
	jumpPressed := inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) ||
		inpututil.IsKeyJustPressed(ebiten.KeyW) ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	if jumpPressed && g.isGrounded {
		g.playerVY = JumpVelocity
		g.isGrounded = false
	}

	// Gravity & Ground collision
	g.playerY += g.playerVY
	if g.playerY >= GroundY-PlayerH {
		g.playerY = GroundY - PlayerH
		g.playerVY = 0
		g.isGrounded = true
	} else {
		g.playerVY += Gravity
	}

	// Decrement power-up timers
	if g.magnetTimer > 0 {
		g.magnetTimer--
	}
	if g.doublePtsTime > 0 {
		g.doublePtsTime--
	}

	// Gradually ramp speed
	if g.speed < 13.0 {
		g.speed += 0.0008
	}

	// Spawn entities
	g.spawnTimer--
	if g.spawnTimer <= 0 {
		g.spawnEntity()
	}

	// Update entities & check collisions
	for i := range g.entities {
		e := &g.entities[i]
		if !e.Active {
			continue
		}

		// Magnet attraction for coins and gems
		if g.magnetTimer > 0 && (e.Kind == TypeCoin || e.Kind == TypeGem) {
			dx := (PlayerX + PlayerW/2) - (e.X + e.W/2)
			dy := (g.playerY + PlayerH/2) - (e.Y + e.H/2)
			dist := math.Hypot(dx, dy)
			if dist < 240 && dist > 1 {
				e.X += (dx / dist) * 11.0
				e.Y += (dy / dist) * 11.0
			}
		}

		e.X -= g.speed

		// Check collision with player
		if rectsOverlap(
			PlayerX,
			g.playerY,
			PlayerW,
			PlayerH,
			e.X,
			e.Y,
			e.W,
			e.H,
		) {
			if e.Kind == TypeObstacle {
				if g.shieldActive {
					g.shieldActive = false
					e.Active = false
				} else {
					g.gameOver = true
					g.totalBank += g.coins
					return nil
				}
			} else {
				g.collectItem(e.Kind)
				e.Active = false
			}
		}

		// Award jump-over streak bonus when passing an obstacle cleanly
		if e.Active && e.Kind == TypeObstacle && e.X+e.W < PlayerX {
			g.streak++
			g.score += 20 * g.getMultiplier()
			e.Active = false
		}

		if e.X+e.W < -50 {
			e.Active = false
		}
	}

	// Clean up inactive entities
	activeList := g.entities[:0]
	for _, e := range g.entities {
		if e.Active {
			activeList = append(activeList, e)
		}
	}
	g.entities = activeList

	// Passive distance score
	g.score += 0.25 * g.getMultiplier()
	return nil
}

func (g *Game) updateShop() {
	multCost := int(15 * math.Pow(2, float64(g.upgrades.BaseMultiplierLvl-1)))
	coinCost := int(15 * math.Pow(2, float64(g.upgrades.CoinValueLvl-1)))
	// Exponential power-up cost: 15 * 2^(Level - 1)
	durCost := int(15 * math.Pow(2, float64(g.upgrades.PowerupDurLvl-1)))

	if inpututil.IsKeyJustPressed(ebiten.KeyDigit1) ||
		inpututil.IsKeyJustPressed(ebiten.KeyNumpad1) {
		if g.totalBank >= multCost {
			g.totalBank -= multCost
			g.upgrades.BaseMultiplierLvl++
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDigit2) ||
		inpututil.IsKeyJustPressed(ebiten.KeyNumpad2) {
		if g.totalBank >= coinCost {
			g.totalBank -= coinCost
			g.upgrades.CoinValueLvl++
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDigit3) ||
		inpututil.IsKeyJustPressed(ebiten.KeyNumpad3) {
		if g.totalBank >= durCost {
			g.totalBank -= durCost
			g.upgrades.PowerupDurLvl++
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) ||
		inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
		inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.resetRun()
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Sky background
	screen.Fill(color.RGBA{22, 26, 38, 255})

	// Ground platform
	vector.FillRect(
		screen,
		0,
		float32(GroundY),
		ScreenWidth,
		ScreenHeight-float32(GroundY),
		color.RGBA{45, 52, 70, 255},
		false,
	)
	vector.FillRect(
		screen,
		0,
		float32(GroundY),
		ScreenWidth,
		4,
		color.RGBA{95, 195, 130, 255},
		false,
	)

	// Draw Entities
	for _, e := range g.entities {
		if !e.Active {
			continue
		}
		cx := float32(e.X + e.W/2)
		cy := float32(e.Y + e.H/2)

		switch e.Kind {
		case TypeObstacle:
			// Red hazard block
			vector.FillRect(
				screen,
				float32(e.X),
				float32(e.Y),
				float32(e.W),
				float32(e.H),
				color.RGBA{235, 65, 75, 255},
				false,
			)
		case TypeCoin:
			// Gold coin circle
			vector.FillCircle(
				screen,
				cx,
				cy,
				float32(e.W/2),
				color.RGBA{255, 210, 45, 255},
				true,
			)
		case TypeStar:
			// Cyan Power-up orb
			vector.FillCircle(
				screen,
				cx,
				cy,
				float32(e.W/2),
				color.RGBA{50, 225, 255, 255},
				true,
			)
			vector.StrokeCircle(
				screen,
				cx,
				cy,
				float32(e.W/2)+3,
				2,
				color.RGBA{200, 250, 255, 255},
				true,
			)
		case TypeGem:
			// Magenta Bonus Gem
			vector.FillRect(
				screen,
				float32(e.X),
				float32(e.Y),
				float32(e.W),
				float32(e.H),
				color.RGBA{225, 75, 245, 255},
				false,
			)
		}
	}

	// Draw Player
	playerColor := color.RGBA{80, 175, 255, 255}
	if g.doublePtsTime > 0 {
		playerColor = color.RGBA{120, 245, 160, 255}
	}
	vector.FillRect(
		screen,
		float32(PlayerX),
		float32(g.playerY),
		float32(PlayerW),
		float32(PlayerH),
		playerColor,
		false,
	)

	// Draw Shield Aura if active
	if g.shieldActive {
		vector.StrokeCircle(
			screen,
			float32(PlayerX+PlayerW/2),
			float32(g.playerY+PlayerH/2),
			28,
			3,
			color.RGBA{80, 235, 255, 255},
			true,
		)
	}

	// Draw Magnet Range Ring if active
	if g.magnetTimer > 0 {
		vector.StrokeCircle(
			screen,
			float32(PlayerX+PlayerW/2),
			float32(g.playerY+PlayerH/2),
			44,
			1.5,
			color.RGBA{255, 210, 45, 140},
			true,
		)
	}

	// Top HUD Text
	hud := fmt.Sprintf(
		"SCORE: %d   |   MULTIPLIER: %.2fx (Streak: %d)   |   RUN COINS: %d   |   BANK: %d",
		int(g.score),
		g.getMultiplier(),
		g.streak,
		g.coins,
		g.totalBank,
	)
	ebitenutil.DebugPrintAt(screen, hud, 16, 14)

	// Active Buffs HUD
	buffText := fmt.Sprintf(
		"SHIELD: %v   |   MAGNET: %.1fs   |   2X POINTS: %.1fs     [SPACE / CLICK to Jump]",
		g.shieldActive,
		float64(g.magnetTimer)/60.0,
		float64(g.doublePtsTime)/60.0,
	)
	ebitenutil.DebugPrintAt(screen, buffText, 16, 34)

	// Game Over & Shop Overlay
	if g.gameOver {
		vector.FillRect(
			screen,
			130,
			75,
			540,
			285,
			color.RGBA{15, 18, 28, 235},
			false,
		)
		vector.StrokeRect(
			screen,
			130,
			75,
			540,
			285,
			2,
			color.RGBA{95, 195, 130, 255},
			false,
		)

		multCost := g.upgrades.BaseMultiplierLvl * 15
		coinCost := g.upgrades.CoinValueLvl * 15
		durCost := int(15 * math.Pow(2, float64(g.upgrades.PowerupDurLvl-1)))

		shopText := fmt.Sprintf(
			"=== GAME OVER ===\n\n"+
				"Final Score: %d   |   Coins Earned: %d   |   Banked Coins: %d\n\n"+
				"--- UPGRADE SHOP (Press 1, 2, or 3 to Buy) ---\n\n"+
				"[1] Base Multiplier   (Lvl %d -> %.1fx)     Cost: %d coins\n"+
				"[2] Coin Value Boost  (Lvl %d -> +%d/coin)  Cost: %d coins\n"+
				"[3] Power-up Duration (Lvl %d -> +2.5s)    Cost: %d coins (2x Exponential)\n\n"+
				"Press [R], [SPACE], or [ENTER] to Play Again",
			int(g.score),
			g.coins,
			g.totalBank,
			g.upgrades.BaseMultiplierLvl,
			1.0+float64(g.upgrades.BaseMultiplierLvl)*0.5,
			multCost,
			g.upgrades.CoinValueLvl,
			g.upgrades.CoinValueLvl+1,
			coinCost,
			g.upgrades.PowerupDurLvl,
			durCost,
		)
		ebitenutil.DebugPrintAt(screen, shopText, 155, 95)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func main() {
	ebiten.SetWindowSize(ScreenWidth, ScreenHeight)
	ebiten.SetWindowTitle("Go 2D Endless Runner")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
