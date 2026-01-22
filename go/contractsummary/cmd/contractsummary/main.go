package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"

	"github.com/jonmunkholm/contractsummary/internal/config"
	"github.com/jonmunkholm/contractsummary/internal/server"
)

// Version is set at build time via -ldflags
var Version = "dev"

func main() {
	versionFlag := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	if *versionFlag {
		fmt.Printf("ContractSummary v%s\n", Version)
		os.Exit(0)
	}

	fmt.Printf("ContractSummary v%s starting...\n", Version)

	// Try to load config (optional at this stage)
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Printf("Warning: Could not load config.json: %v", err)
		log.Println("Using defaults...")
		cfg = &config.Config{
			DefaultTemplate: "revenue-asc606",
			OutputFolder:    "./exports",
			Model:           "gemini-1.5-pro",
		}
	} else {
		log.Printf("Loaded config: template=%s, model=%s", cfg.DefaultTemplate, cfg.Model)
	}

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	log.Printf("Starting server on http://localhost%s", addr)

	// Open browser
	go openBrowser("http://localhost" + addr)

	srv := server.New(addr, cfg)
	if err := srv.Start(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	}
	if cmd != nil {
		cmd.Start()
	}
}
