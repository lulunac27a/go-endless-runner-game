package main //main package for the Go 2D Endless Runner game

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"            // Import the Ebiten library for 2D game development
	"github.com/hajimehoshi/ebiten/v2/ebitenutil" // Import utility functions for Ebiten, such as debug printing
	"github.com/hajimehoshi/ebiten/v2/inpututil"  // Import input utility functions for handling keyboard and mouse input
	"github.com/hajimehoshi/ebiten/v2/vector"     // Import vector graphics functions for drawing shapes like rectangles and circles
)

const (
	ScreenWidth  = 800   // Set the width of the game window to 800 pixels
	ScreenHeight = 450   // Set the height of the game window to 450 pixels
	GroundY      = 360.0 // Set the Y-coordinate of the ground level to 360 pixels
	PlayerX      = 110.0 // Set the X-coordinate of the player character to 110 pixels
	PlayerW      = 34.0  // Set the width of the player character to 34 pixels
	PlayerH      = 44.0  // Set the height of the player character to 44 pixels
	Gravity      = 0.85  // Set the gravity acceleration to 0.85 pixels per frame squared
	JumpVelocity = -15.5 // Set the initial jump velocity to -15.5 pixels per frame (negative for upward movement)
)

type EntityType int // Define an enumeration for different types of entities in the game

const ( // Define the different entity types using iota for automatic incrementing
	TypeObstacle EntityType = iota // Define the first entity type as an obstacle
	TypeCoin
	TypeStar
	TypeGem
)

type Entity struct { // Define a struct to represent an entity in the game, which can be an obstacle, coin, star, or gem
	X, Y   float64
	W, H   float64
	Kind   EntityType
	Active bool
}

type Upgrades struct { // Define a struct to represent the player's upgrades, which affect gameplay mechanics
	BaseMultiplierLvl int
	CoinValueLvl      int
	PowerupDurLvl     int
}

type Game struct { // Define the main game struct that holds the game state and logic
	playerY       float64  // The Y-coordinate of the player character
	playerVY      float64  // The vertical velocity of the player character
	isGrounded    bool     // A boolean indicating whether the player character is on the ground
	entities      []Entity //A slice of entities currently in the game world
	spawnTimer    int      // A timer that counts down to when the next entity should spawn
	speed         float64  // The horizontal speed of the game world, which affects how fast entities move towards the player
	score         float64  // The player's current score, which increases based on distance traveled and items collected
	coins         int      // The number of coins collected during the current run
	totalBank     int      // The total number of coins banked across all runs, used for purchasing upgrades
	streak        int      // The current streak of successful actions (e.g., jump-over bonuses) that affects the score multiplier
	shieldActive  bool     //A boolean indicating whether the shield power-up is currently active
	magnetTimer   int      // A timer that counts down the duration of the magnet power-up effect
	doublePtsTime int      // A timer that counts down the duration of the double points power-up effect
	gameOver      bool     //A boolean indicating whether the game is currently over
	upgrades      Upgrades // The player's upgrades that affect gameplay mechanics
}

func NewGame() *Game { // Create a new instance of the Game struct with default values and upgrades
	g := &Game{
		upgrades: Upgrades{
			BaseMultiplierLvl: 1,
			CoinValueLvl:      1,
			PowerupDurLvl:     1,
		},
	}
	g.resetRun() // Reset the game state for a new run, initializing player position, velocity, and other variables
	return g
}

func (g *Game) resetRun() { // Reset the game state for a new run, initializing player position, velocity, and other variables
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

func (g *Game) getMultiplier() float64 { // Calculate the current score multiplier based on upgrades and streaks
	mult := 1.0 + float64(
		g.upgrades.BaseMultiplierLvl-1,
	)*0.5 // Base multiplier starts at 1.0 and increases by 0.5 for each upgrade level above 1
	mult += float64(g.streak/5) * 0.25
	if g.doublePtsTime > 0 { // If the double points power-up is active, double the multiplier
		mult *= 2.0
	}
	return mult
}

func (g *Game) spawnEntity() { // Spawn a new entity (obstacle, coin, star, or gem) based on random chance and set its properties accordingly
	roll := rand.Intn(
		100,
	) // Generate a random number between 0 and 99 to determine which entity to spawn
	var e Entity
	e.X = ScreenWidth + 30
	e.Active = true

	switch { // Determine the type of entity to spawn based on the random roll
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

	g.entities = append(
		g.entities,
		e,
	) // Add the newly spawned entity to the list of active entities in the game
}

func (g *Game) collectItem(
	kind EntityType,
) { // Collect an item of the specified type and update the game state accordingly
	switch kind { // Determine the type of item collected and apply its effects
	case TypeCoin: // Collect a coin and update the coin count, streak, and score
		val := g.upgrades.CoinValueLvl
		g.coins += val
		g.streak++
		g.score += float64(15*val) * g.getMultiplier()
	case TypeStar: // Collect a power-up star and activate the shield, magnet, and double points effects
		// 60 FPS ticks: 360 frames = 6 seconds base + 2.5s per upgrade level
		duration := 360 + (g.upgrades.PowerupDurLvl-1)*150
		g.shieldActive = true
		g.magnetTimer = duration
		g.doublePtsTime = duration
		g.score += 75 * g.getMultiplier()
	case TypeGem: // Collect a bonus gem and update the streak, coin count, and score
		g.streak += 3
		g.coins += 3 * g.upgrades.CoinValueLvl
		g.score += 150 * g.getMultiplier()
	}
}

func rectsOverlap(
	ax, ay, aw, ah, bx, by, bw, bh float64,
) bool { // Check if two rectangles overlap based on their positions and dimensions
	return ax < bx+bw && ax+aw > bx && ay < by+bh && ay+ah > by
}

func (g *Game) Update() error { // Update the game state for each frame, handling input, physics, entity updates, and game logic
	if g.gameOver { // If the game is over, handle shop interactions and reset the run if necessary
		g.updateShop()
		return nil
	}

	// Jump input
	jumpPressed := inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) ||
		inpututil.IsKeyJustPressed(ebiten.KeyW) ||
		inpututil.IsMouseButtonJustPressed(
			ebiten.MouseButtonLeft,
		) // Check if the jump key or mouse button was just pressed

	if jumpPressed &&
		g.isGrounded { // If the jump input was detected and the player is grounded, initiate a jump
		g.playerVY = JumpVelocity
		g.isGrounded = false
	}

	// Gravity & Ground collision
	g.playerY += g.playerVY           // Update the player's vertical position based on their vertical velocity
	if g.playerY >= GroundY-PlayerH { // If the player has fallen below the ground level, reset their position and velocity to simulate landing
		g.playerY = GroundY - PlayerH
		g.playerVY = 0
		g.isGrounded = true
	} else { // If the player is in the air, apply gravity to their vertical velocity to simulate falling
		g.playerVY += Gravity
	}

	// Decrement power-up timers
	if g.magnetTimer > 0 { // If the magnet power-up is active, decrement its timer
		g.magnetTimer--
	}
	if g.doublePtsTime > 0 { // If the double points power-up is active, decrement its timer
		g.doublePtsTime--
	}

	// Gradually ramp speed
	if g.speed < 13.0 { // If the game speed is below the maximum threshold, gradually increase it to make the game more challenging over time
		g.speed += 0.0008
	}

	// Spawn entities
	g.spawnTimer--         // Decrement the spawn timer for the next entity
	if g.spawnTimer <= 0 { // If the spawn timer has reached zero, spawn a new entity and reset the timer based on the entity type
		g.spawnEntity()
	}

	// Update entities & check collisions
	for i := range g.entities { // Iterate through all active entities in the game to update their positions and check for collisions with the player
		e := &g.entities[i]
		if !e.Active {
			continue
		}

		// Magnet attraction for coins and gems
		if g.magnetTimer > 0 &&
			(e.Kind == TypeCoin || e.Kind == TypeGem) { // If the magnet power-up is active and the entity is a coin or gem, apply a magnetic attraction effect towards the player
			dx := (PlayerX + PlayerW/2) - (e.X + e.W/2)
			dy := (g.playerY + PlayerH/2) - (e.Y + e.H/2)
			dist := math.Hypot(
				dx,
				dy,
			) // Calculate the distance between the player and the entity using the Pythagorean theorem
			if dist < 240 &&
				dist > 1 { // If the entity is within the magnetic range and not too close, move it towards the player
				e.X += (dx / dist) * 11.0
				e.Y += (dy / dist) * 11.0
			}
		}

		e.X -= g.speed // Move the entity leftward across the screen based on the current game speed to simulate the player moving forward in the game world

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
		) { // If the player's rectangle overlaps with the entity's rectangle, handle the collision based on the entity type
			if e.Kind == TypeObstacle { // If the entity is an obstacle, check if the shield power-up is active to determine the outcome of the collision
				if g.shieldActive { // If the shield is active, deactivate it and the obstacle, allowing the player to continue without penalty
					g.shieldActive = false
					e.Active = false
				} else { // If the shield is not active, the player collides with the obstacle, resulting in a game over state
					g.gameOver = true
					g.totalBank += g.coins
					return nil
				}
			} else { // If the entity is a collectible item (coin, star, or gem), collect it and deactivate the entity
				g.collectItem(e.Kind)
				e.Active = false
			}
		}

		// Award jump-over streak bonus when passing an obstacle cleanly
		if e.Active && e.Kind == TypeObstacle &&
			e.X+e.W < PlayerX { // If the player has successfully passed an obstacle without colliding, award a streak bonus and increase the score
			g.streak++
			g.score += 20 * g.getMultiplier()
			e.Active = false
		}

		if e.X+e.W < -50 { // If the entity has moved off-screen to the left, deactivate it to clean up the entity list
			e.Active = false
		}
	}

	// Clean up inactive entities
	activeList := g.entities[:0]   // Create a new slice that will hold only the active entities, reusing the existing slice to avoid unnecessary allocations
	for _, e := range g.entities { // Iterate through the existing entities and append only the active ones to the new slice
		if e.Active { // If the entity is still active, add it to the active list
			activeList = append(activeList, e)
		}
	}
	g.entities = activeList

	// Passive distance score
	g.score += 0.25 * g.getMultiplier() // Increment the player's score based on the distance traveled, scaled by the current score multiplier
	return nil
}

func (g *Game) updateShop() { // Handle the upgrade shop interactions when the game is over, allowing the player to purchase upgrades using their banked coins
	multCost := int(
		15 * math.Pow(2, float64(g.upgrades.BaseMultiplierLvl-1)),
	) // Exponential multiplier cost: 15 * 2^(Level - 1)
	coinCost := int(
		15 * math.Pow(2, float64(g.upgrades.CoinValueLvl-1)),
	) // Exponential coin value cost: 15 * 2^(Level - 1)
	// Exponential power-up cost: 15 * 2^(Level - 1)
	durCost := int(
		15 * math.Pow(2, float64(g.upgrades.PowerupDurLvl-1)),
	) // Exponential power-up cost: 15 * 2^(Level - 1)

	if inpututil.IsKeyJustPressed(ebiten.KeyDigit1) ||
		inpututil.IsKeyJustPressed(
			ebiten.KeyNumpad1,
		) { // If the player presses the key for the base multiplier upgrade, check if they have enough banked coins and apply the upgrade if possible
		if g.totalBank >= multCost {
			g.totalBank -= multCost
			g.upgrades.BaseMultiplierLvl++
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDigit2) ||
		inpututil.IsKeyJustPressed(
			ebiten.KeyNumpad2,
		) { // If the player presses the key for the coin value upgrade, check if they have enough banked coins and apply the upgrade if possible
		if g.totalBank >= coinCost {
			g.totalBank -= coinCost
			g.upgrades.CoinValueLvl++
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDigit3) ||
		inpututil.IsKeyJustPressed(
			ebiten.KeyNumpad3,
		) { // If the player presses the key for the power-up duration upgrade, check if they have enough banked coins and apply the upgrade if possible
		if g.totalBank >= durCost {
			g.totalBank -= durCost
			g.upgrades.PowerupDurLvl++
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) ||
		inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
		inpututil.IsKeyJustPressed(
			ebiten.KeySpace,
		) { // If the player presses the key to restart the game, reset the run and start a new game session
		g.resetRun()
	}
}

func (g *Game) Draw(
	screen *ebiten.Image,
) { // Draw the game state to the screen, including the background, ground, entities, player character, HUD, and game over/shop overlay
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
	for _, e := range g.entities { // Iterate through all active entities and draw them based on their type and properties
		if !e.Active { // Skip inactive entities to avoid drawing them
			continue
		}
		cx := float32(e.X + e.W/2)
		cy := float32(e.Y + e.H/2)

		switch e.Kind { // Determine the type of entity and draw it with the appropriate color and shape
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
	if g.doublePtsTime > 0 { // If the double points power-up is active, change the player's color to indicate the effect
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
	) // Draw the player character as a rectangle with the appropriate color based on power-up effects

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
	) // Format the HUD text to display the current score, multiplier, streak, run coins, and banked coins
	ebitenutil.DebugPrintAt(
		screen,
		hud,
		16,
		14,
	) // Print the HUD text at the top-left corner of the screen

	// Active Buffs HUD
	buffText := fmt.Sprintf(
		"SHIELD: %v   |   MAGNET: %.1fs   |   2X POINTS: %.1fs     [SPACE / CLICK to Jump]",
		g.shieldActive,
		float64(g.magnetTimer)/60.0,
		float64(g.doublePtsTime)/60.0,
	) // Format the buffs text to display the status of the shield, magnet, and double points power-ups, along with a reminder for jump controls
	ebitenutil.DebugPrintAt(
		screen,
		buffText,
		16,
		34,
	) // Print the buffs text below the HUD text for easy visibility

	// Game Over & Shop Overlay
	if g.gameOver { // If the game is over, draw the game over and upgrade shop overlay with relevant information and upgrade options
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
		) // Format the shop text to display the final score, coins earned, banked coins, and upgrade options with their costs and effects
		ebitenutil.DebugPrintAt(screen, shopText, 155, 95)
	}
}

func (g *Game) Layout(
	outsideWidth, outsideHeight int,
) (int, int) { // Define the layout of the game window, returning the fixed screen width and height for the game
	return ScreenWidth, ScreenHeight
}

func main() { // The main function initializes the game window and starts the game loop
	ebiten.SetWindowSize(
		ScreenWidth,
		ScreenHeight,
	) // Set the size of the game window to the defined screen width and height
	ebiten.SetWindowTitle(
		"Go 2D Endless Runner",
	) // Set the title of the game window to "Go 2D Endless Runner"
	if err := ebiten.RunGame(NewGame()); err != nil { // Start the game loop by running the game instance created by NewGame(), and handle any errors that occur during execution
		log.Fatal(err)
	}
}
