package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"time"
)

// これらのサウンドは macOS システムにデフォルトで用意されているもの
var sounds = map[string]string{
	"basso":     "/System/Library/Sounds/Basso.aiff",
	"blow":      "/System/Library/Sounds/Blow.aiff",
	"bottle":    "/System/Library/Sounds/Bottle.aiff",
	"frog":      "/System/Library/Sounds/Frog.aiff",
	"funk":      "/System/Library/Sounds/Funk.aiff",
	"glass":     "/System/Library/Sounds/Glass.aiff",
	"hero":      "/System/Library/Sounds/Hero.aiff",
	"morse":     "/System/Library/Sounds/Morse.aiff",
	"ping":      "/System/Library/Sounds/Ping.aiff",
	"pop":       "/System/Library/Sounds/Pop.aiff",
	"purr":      "/System/Library/Sounds/Purr.aiff",
	"sosumi":    "/System/Library/Sounds/Sosumi.aiff",
	"submarine": "/System/Library/Sounds/Submarine.aiff",
	"tink":      "/System/Library/Sounds/Tink.aiff",
}

const defaultSound = "sosumi"

// コマンド例: ./pomo start 25 --sound frog
func main() {
	// コマンド形式を検証
	if len(os.Args) < 3 || os.Args[1] != "start" {
		printUsage()
		os.Exit(1)
	}

	// タイマー時間をパースして検証
	minutes, err := strconv.Atoi(os.Args[2])
	if err != nil || minutes <= 0 {
		fmt.Println("Error: please specify a positive number of minutes")
		os.Exit(1)
	}

	// オプショナルな --sound フラグをパース
	// flagというパッケージを使うのが一般的らしい
	soundName := defaultSound
	for i := 3; i < len(os.Args); i++ {
		if os.Args[i] == "--sound" {
			if i+1 >= len(os.Args) {
				fmt.Println("Error: --sound requires a sound name")
				printUsage()
				os.Exit(1)
			}
			soundName = os.Args[i+1]
			break
		}
	}

	// サウンド名を検証
	soundPath, ok := sounds[soundName]
	if !ok {
		fmt.Printf("Error: unknown sound '%s'\n", soundName)
		fmt.Println("Available sounds: basso, blow, bottle, frog, funk, glass, hero, morse, ping, pop, purr, sosumi, submarine, tink")
		os.Exit(1)
	}

	fmt.Printf("Pomodoro started: %d minutes (sound: %s)\n", minutes, soundName)

	// 指定された時間だけ待機
	time.Sleep(time.Duration(minutes) * time.Minute)

	// 通知音を強調のため3回再生
	for i := 0; i < 3; i++ {
		exec.Command("afplay", soundPath).Run()
		if i < 2 {
			time.Sleep(170 * time.Millisecond)
		}
	}

	fmt.Println("Time's up!")
}

// printUsage はコマンドの構文と利用可能なオプションのヘルプメッセージを表示
func printUsage() {
	fmt.Println("Usage: pomo start <minutes> [--sound <name>]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  --sound <name>  Choose notification sound (default: sosumi)")
	fmt.Println()
	fmt.Println("Available sounds:")
	fmt.Println("  basso, blow, bottle, frog, funk, glass, hero,")
	fmt.Println("  morse, ping, pop, purr, sosumi, submarine, tink")
}
