package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/eiannone/keyboard"
)

const (
	TrackWidth = 45
	PlayerCol  = 5
	TickRate   = 65 * time.Millisecond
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
	track         [TrackWidth]rune
	isJumping     bool
	jumpTimer     int
	score         int
	coins         int
	totalBank     int
	streak        int
	shieldActive  bool
	magnetTimer   int
	doublePtsTime int
	gameOver      bool
	upgrades      Upgrades
}

func clearScreen() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func (g *Game) resetRun() {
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

func (g *Game) getMultiplier() float64 {
	mult := 1.0 + float64(g.upgrades.BaseMultiplierLvl-1)*0.5
	mult += float64(g.streak/5) * 0.25
	if g.doublePtsTime > 0 {
		mult *= 2.0
	}
	return mult
}

func (g *Game) spawnEntity() {
	if g.track[TrackWidth-2] == Obstacle || g.track[TrackWidth-3] == Obstacle {
		g.track[TrackWidth-1] = Empty
		return
	}

	roll := rand.Intn(100)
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

func (g *Game) update() {
	if g.isJumping {
		g.jumpTimer--
		if g.jumpTimer <= 0 {
			g.isJumping = false
		}
	}

	if g.magnetTimer > 0 {
		g.magnetTimer--
	}
	if g.doublePtsTime > 0 {
		g.doublePtsTime--
	}

	for i := 0; i < TrackWidth-1; i++ {
		g.track[i] = g.track[i+1]
	}
	g.spawnEntity()

	if g.magnetTimer > 0 {
		for i := PlayerCol; i <= PlayerCol+5 && i < TrackWidth; i++ {
			if g.track[i] == Coin || g.track[i] == Gem {
				g.collectItem(g.track[i])
				g.track[i] = Empty
			}
		}
	}

	item := g.track[PlayerCol]
	if item != Empty {
		if item == Obstacle {
			if !g.isJumping {
				if g.shieldActive {
					g.shieldActive = false
					g.track[PlayerCol] = Empty
				} else {
					g.gameOver = true
					g.totalBank += g.coins
					return
				}
			} else {
				g.streak++
				g.score += int(15 * g.getMultiplier())
			}
		} else {
			g.collectItem(item)
			g.track[PlayerCol] = Empty
		}
	}

	g.score += int(1 * g.getMultiplier())
}

func (g *Game) collectItem(item rune) {
	switch item {
	case Coin:
		val := g.upgrades.CoinValueLvl
		g.coins += val
		g.streak++
		g.score += int(float64(10*val) * g.getMultiplier())
	case Star:
		duration := 60 + (g.upgrades.PowerupDurLvl-1)*25
		g.shieldActive = true
		g.magnetTimer = duration
		g.doublePtsTime = duration
		g.score += int(50 * g.getMultiplier())
	case Gem:
		g.streak += 3
		g.coins += 3 * g.upgrades.CoinValueLvl
		g.score += int(100 * g.getMultiplier())
	}
}

func (g *Game) render() {
	var sb strings.Builder
	sb.WriteString("\033[H")

	sb.WriteString("=== GO ENDLESS RUNNER ===\n")
	sb.WriteString(
		fmt.Sprintf(
			"Score: %-8d | Multiplier: %.2fx (Streak: %d)\n",
			g.score,
			g.getMultiplier(),
			g.streak,
		),
	)
	sb.WriteString(
		fmt.Sprintf(
			"Run Coins: %-4d | Banked Coins: %d\n",
			g.coins,
			g.totalBank,
		),
	)

	var buffs []string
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
	)

	airLine := make([]rune, TrackWidth)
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

	groundLine := make([]rune, TrackWidth)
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

func (g *Game) shopMenu(keyEvents <-chan keyboard.KeyEvent) bool {
	for {
		clearScreen()
		multCost := int(
			15 * math.Pow(2, float64(g.upgrades.BaseMultiplierLvl-1)),
		)
		coinCost := int(15 * math.Pow(2, float64(g.upgrades.CoinValueLvl-1)))
		// Exponential cost scaling: 15 * 2^(Level - 1)
		durCost := int(15 * math.Pow(2, float64(g.upgrades.PowerupDurLvl-1)))

		fmt.Println("==========================================")
		fmt.Println("               GAME OVER!                 ")
		fmt.Println("==========================================")
		fmt.Printf("Final Score: %d  |  Coins Earned: %d\n", g.score, g.coins)
		fmt.Printf("Total Banked Coins: %d\n\n", g.totalBank)

		fmt.Println("--- UPGRADE SHOP ---")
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

		fmt.Println("[R / ENTER] Play Again   |   [Q / ESC] Quit")

		ev := <-keyEvents
		if ev.Err != nil {
			return false
		}

		switch {
		case ev.Rune == '1':
			if g.totalBank >= multCost {
				g.totalBank -= multCost
				g.upgrades.BaseMultiplierLvl++
			}
		case ev.Rune == '2':
			if g.totalBank >= coinCost {
				g.totalBank -= coinCost
				g.upgrades.CoinValueLvl++
			}
		case ev.Rune == '3':
			if g.totalBank >= durCost {
				g.totalBank -= durCost
				g.upgrades.PowerupDurLvl++
			}
		case ev.Rune == 'r' || ev.Rune == 'R' || ev.Key == keyboard.KeyEnter:
			return true
		case ev.Rune == 'q' || ev.Rune == 'Q' || ev.Key == keyboard.KeyEsc:
			return false
		}
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	keyEvents, err := keyboard.GetKeys(10)
	if err != nil {
		fmt.Println("Failed to initialize keyboard:", err)
		return
	}
	defer keyboard.Close()

	game := &Game{
		upgrades: Upgrades{
			BaseMultiplierLvl: 1,
			CoinValueLvl:      1,
			PowerupDurLvl:     1,
		},
	}

	for {
		game.resetRun()
		clearScreen()
		ticker := time.NewTicker(TickRate)

		for !game.gameOver {
			select {
			case ev := <-keyEvents:
				if ev.Err != nil {
					ticker.Stop()
					return
				}
				if ev.Rune == 'q' || ev.Rune == 'Q' ||
					ev.Key == keyboard.KeyEsc {
					ticker.Stop()
					return
				}
				if (ev.Key == keyboard.KeySpace || ev.Key == keyboard.KeyArrowUp || ev.Rune == 'w' || ev.Rune == 'W') &&
					!game.isJumping {
					game.isJumping = true
					game.jumpTimer = 5
				}
			case <-ticker.C:
				game.update()
				game.render()
			}
		}
		ticker.Stop()

		if !game.shopMenu(keyEvents) {
			break
		}
	}

	clearScreen()
	fmt.Println("Thanks for playing!")
}
