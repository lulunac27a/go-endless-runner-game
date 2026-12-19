package main //main package for the Go terminal runner game

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/eiannone/keyboard" //keyboard package for capturing key events in the terminal
)

const (
	TrackWidth = 45                    // Width of the track in characters
	PlayerCol  = 5                     // Column where the player character is located
	TickRate   = 65 * time.Millisecond // Game tick rate (speed of the game loop)
)

// Entity types on the track
const (
	Empty    = ' '
	Obstacle = '#' // Ground spike/wall (must jump)
	Coin     = '$' // Currency
	Star     = '*' // Power-up: Magnet + Shield
	Gem      = '&' // Bonus: Instant huge point & streak boost
)

// Persistent Upgrades (kept across runs)
type Upgrades struct {
	BaseMultiplierLvl int // Increases base score multiplier
	CoinValueLvl      int // Increases coin payout
	PowerupDurLvl     int // Extends power-up duration
}

// Active Game State
type Game struct {
	track         [TrackWidth]rune // Current state of the track
	isJumping     bool             // Whether the player is currently jumping
	jumpTimer     int              // Timer for jump duration
	score         int              // Current score for the run
	coins         int              // Coins collected in the current run
	totalBank     int              // Total coins banked across runs
	streak        int              // Current streak of successful actions
	shieldActive  bool             // Whether the shield power-up is active
	magnetTimer   int              // Timer for magnet power-up duration
	doublePtsTime int              // Timer for double points power-up duration
	gameOver      bool             // Whether the game is over
	upgrades      Upgrades         // Persistent upgrades across runs
}

func clearScreen() { // Clear the terminal screen based on the operating system
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" { // Use "cls" command for Windows
		cmd = exec.Command("cmd", "/c", "cls")
	} else { // Use "clear" command for Unix-like systems
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func (g *Game) resetRun() { // Reset the game state for a new run
	for i := range g.track {
		g.track[i] = Empty
	}
	g.isJumping = false
	g.jumpTimer = 0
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
	)*0.5 // Base multiplier scaling: 1.0 + 0.5 per level
	mult += float64(g.streak/5) * 0.25
	if g.doublePtsTime > 0 { // Double points power-up active
		mult *= 2.0
	}
	return mult
}

func (g *Game) spawnEntity() { // Randomly spawn an entity at the end of the track based on probabilities
	if g.track[TrackWidth-2] == Obstacle || g.track[TrackWidth-3] == Obstacle {
		g.track[TrackWidth-1] = Empty
		return
	}

	roll := rand.Intn(100) // Random roll to determine what entity to spawn
	switch {
	case roll < 14:
		g.track[TrackWidth-1] = Obstacle
	case roll < 30:
		g.track[TrackWidth-1] = Coin
	case roll < 33:
		g.track[TrackWidth-1] = Star
	case roll < 36:
		g.track[TrackWidth-1] = Gem
	default:
		g.track[TrackWidth-1] = Empty
	}
}

func (g *Game) update() { // Update the game state for each tick
	if g.isJumping {
		g.jumpTimer--
		if g.jumpTimer <= 0 { // End of jump duration
			g.isJumping = false
		}
	}

	if g.magnetTimer > 0 { // Decrease magnet timer if active
		g.magnetTimer--
	}
	if g.doublePtsTime > 0 { // Decrease double points timer if active
		g.doublePtsTime--
	}

	for i := 0; i < TrackWidth-1; i++ { // Shift the track left to simulate movement
		g.track[i] = g.track[i+1]
	}
	g.spawnEntity() // Spawn a new entity at the end of the track

	if g.magnetTimer > 0 { // If magnet power-up is active, collect nearby coins and gems
		for i := PlayerCol; i <= PlayerCol+5 && i < TrackWidth; i++ {
			if g.track[i] == Coin || g.track[i] == Gem {
				g.collectItem(g.track[i])
				g.track[i] = Empty
			}
		}
	}

	item := g.track[PlayerCol] // Check the item at the player's position
	if item != Empty {         // If there's an item, handle it
		if item == Obstacle { // If it's an obstacle, check if the player is jumping or has a shield
			if !g.isJumping { // Player hit an obstacle without jumping
				if g.shieldActive {
					g.shieldActive = false
					g.track[PlayerCol] = Empty
				} else { // Player hit an obstacle without a shield, game over
					g.gameOver = true
					g.totalBank += g.coins
					return
				}
			} else { // Player successfully jumped over the obstacle
				g.streak++
				g.score += int(15 * g.getMultiplier())
			}
		} else { // If it's a collectible item (coin, star, gem), collect it
			g.collectItem(item)
			g.track[PlayerCol] = Empty
		}
	}

	g.score += int(
		1 * g.getMultiplier(),
	) // Increment score for surviving each tick
}

func (g *Game) collectItem(
	item rune,
) { // Collect an item and update the game state
	switch item {
	case Coin: // Collecting a coin increases coins and score based on upgrades
		val := g.upgrades.CoinValueLvl
		g.coins += val
		g.streak++
		g.score += int(float64(10*val) * g.getMultiplier())
	case Star: // Collecting a star activates power-ups for a duration based on upgrades
		duration := 60 + (g.upgrades.PowerupDurLvl-1)*25
		g.shieldActive = true
		g.magnetTimer = duration
		g.doublePtsTime = duration
		g.score += int(50 * g.getMultiplier())
	case Gem: // Collecting a gem gives a large score and streak boost
		g.streak += 3
		g.coins += 3 * g.upgrades.CoinValueLvl
		g.score += int(100 * g.getMultiplier())
	}
}

func (g *Game) render() { // Render the current game state to the terminal
	var sb strings.Builder
	sb.WriteString("\033[H")

	sb.WriteString(
		"=== GO ENDLESS RUNNER ===\n",
	) // Game title
	sb.WriteString(
		fmt.Sprintf(
			"Score: %-8d | Multiplier: %.2fx (Streak: %d)\n",
			g.score,
			g.getMultiplier(),
			g.streak,
		),
	) // Display current score, multiplier, and streak
	sb.WriteString(
		fmt.Sprintf(
			"Run Coins: %-4d | Banked Coins: %d\n",
			g.coins,
			g.totalBank,
		),
	) // Display coins collected in the current run and total banked coins

	var buffs []string // Prepare a list of active power-ups and their remaining durations
	if g.shieldActive {
		buffs = append(buffs, "[SHIELD ON]")
	}
	if g.magnetTimer > 0 {
		buffs = append(buffs, fmt.Sprintf("[MAGNET:%d]", g.magnetTimer))
	}
	if g.doublePtsTime > 0 {
		buffs = append(buffs, fmt.Sprintf("[2X PTS:%d]", g.doublePtsTime))
	}
	if len(buffs) == 0 {
		buffs = append(buffs, "None")
	}
	sb.WriteString(
		fmt.Sprintf("Power-ups: %-35s\n\n", strings.Join(buffs, " ")),
	) // Display active power-ups and their remaining durations

	airLine := make(
		[]rune,
		TrackWidth,
	) // Prepare the air line for rendering the player character
	for i := range airLine {
		airLine[i] = ' '
	}
	if g.isJumping {
		if g.shieldActive {
			airLine[PlayerCol] = '@'
		} else {
			airLine[PlayerCol] = 'P'
		}
	}
	sb.WriteString("  " + string(airLine) + "\n")

	groundLine := make(
		[]rune,
		TrackWidth,
	) // Prepare the ground line for rendering the player character
	copy(groundLine, g.track[:])
	if !g.isJumping {
		if g.shieldActive {
			groundLine[PlayerCol] = '@'
		} else {
			groundLine[PlayerCol] = 'P'
		}
	}
	sb.WriteString("  " + string(groundLine) + "\n")
	sb.WriteString("  " + strings.Repeat("=", TrackWidth) + "\n\n")
	sb.WriteString("Controls: [SPACE / W / UP] Jump  |  [Q] Quit\n")
	sb.WriteString(
		"Legend:   [#] Spike  [$] Coin  [*] Power-Up  [&] Bonus Gem\n",
	)

	fmt.Print(sb.String())
}

func (g *Game) shopMenu(
	keyEvents <-chan keyboard.KeyEvent,
) bool { // Display the upgrade shop menu and handle user input for upgrades
	for {
		clearScreen() // Clear the terminal screen for the shop menu
		multCost := int(
			15 * math.Pow(2, float64(g.upgrades.BaseMultiplierLvl-1)),
		) // Exponential cost scaling: 15 * 2^(Level - 1)
		coinCost := int(15 * math.Pow(2, float64(g.upgrades.CoinValueLvl-1)))
		// Exponential cost scaling: 15 * 2^(Level - 1)
		durCost := int(15 * math.Pow(2, float64(g.upgrades.PowerupDurLvl-1)))

		fmt.Println("==========================================")
		fmt.Println("               GAME OVER!                 ")
		fmt.Println("==========================================")
		fmt.Printf("Final Score: %d  |  Coins Earned: %d\n", g.score, g.coins)
		fmt.Printf("Total Banked Coins: %d\n\n", g.totalBank)

		fmt.Println(
			"--- UPGRADE SHOP ---",
		) // Display the upgrade shop menu with current levels and costs
		fmt.Printf(
			"[1] Base Score Multiplier (Lvl %d -> %.1fx) - Cost: %d coins\n",
			g.upgrades.BaseMultiplierLvl,
			1.0+float64(g.upgrades.BaseMultiplierLvl)*0.5,
			multCost,
		)
		fmt.Printf(
			"[2] Coin Value Boost      (Lvl %d -> +%d/coin) - Cost: %d coins\n",
			g.upgrades.CoinValueLvl,
			g.upgrades.CoinValueLvl+1,
			coinCost,
		)
		fmt.Printf(
			"[3] Power-up Duration     (Lvl %d -> +25 ticks) - Cost: %d coins (2x scaling)\n\n",
			g.upgrades.PowerupDurLvl,
			durCost,
		)

		fmt.Println(
			"[R / ENTER] Play Again   |   [Q / ESC] Quit",
		) // Display options to play again or quit

		ev := <-keyEvents  // Wait for a key event from the user
		if ev.Err != nil { // Handle any errors in capturing key events
			return false
		}

		switch { // Handle user input for upgrades or quitting the shop
		case ev.Rune == '1': // Upgrade Base Score Multiplier if the player has enough coins
			if g.totalBank >= multCost {
				g.totalBank -= multCost
				g.upgrades.BaseMultiplierLvl++
			}
		case ev.Rune == '2': // Upgrade Coin Value Boost if the player has enough coins
			if g.totalBank >= coinCost {
				g.totalBank -= coinCost
				g.upgrades.CoinValueLvl++
			}
		case ev.Rune == '3': // Upgrade Power-up Duration if the player has enough coins
			if g.totalBank >= durCost {
				g.totalBank -= durCost
				g.upgrades.PowerupDurLvl++
			}
		case ev.Rune == 'r' || ev.Rune == 'R' || ev.Key == keyboard.KeyEnter: // Start a new game run
			return true
		case ev.Rune == 'q' || ev.Rune == 'Q' || ev.Key == keyboard.KeyEsc: // Quit the game
			return false
		}
	}
}

func main() { // Entry point of the game
	rand.Seed(
		time.Now().UnixNano(),
	) // Seed the random number generator for entity spawning

	keyEvents, err := keyboard.GetKeys(
		10,
	) // Initialize keyboard input with a buffer size of 10
	if err != nil { // Handle any errors in initializing keyboard input
		fmt.Println("Failed to initialize keyboard:", err)
		return
	}
	defer keyboard.Close() // Ensure that the keyboard input is closed when the program exits

	game := &Game{ // Initialize the game state with default values and upgrades
		upgrades: Upgrades{
			BaseMultiplierLvl: 1,
			CoinValueLvl:      1,
			PowerupDurLvl:     1,
		},
	}

	for { // Main game loop to handle multiple runs and the shop menu
		game.resetRun() // Reset the game state for a new run
		clearScreen()   // Clear the terminal screen before starting the game
		ticker := time.NewTicker(
			TickRate,
		) // Create a ticker to control the game update rate based on TickRate

		for !game.gameOver { // Game loop for the current run, continues until gameOver is true
			select { // Wait for either a key event or a tick from the ticker
			case ev := <-keyEvents:
				if ev.Err != nil { // Handle any errors in capturing key events
					ticker.Stop() // Stop the ticker to prevent further updates
					return
				}
				if ev.Rune == 'q' || ev.Rune == 'Q' ||
					ev.Key == keyboard.KeyEsc { // Quit the game if the user presses 'q', 'Q', or ESC
					ticker.Stop()
					return
				}
				if (ev.Key == keyboard.KeySpace || ev.Key == keyboard.KeyArrowUp || ev.Rune == 'w' || ev.Rune == 'W') &&
					!game.isJumping { // Handle jump input if the player is not already jumping
					game.isJumping = true
					game.jumpTimer = 5
				}
			case <-ticker.C: // Update the game state and render the current state on each tick
				game.update()
				game.render()
			}
		}
		ticker.Stop() // Stop the ticker when the game is over

		if !game.shopMenu(
			keyEvents,
		) { // Display the shop menu and check if the player wants to play again or quit
			break
		}
	}

	clearScreen() // Clear the terminal screen before exiting the game
	fmt.Println(
		"Thanks for playing!",
	) // Display a thank you message to the player
}
