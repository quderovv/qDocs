package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"qDocs/internal/config"
	"qDocs/internal/scaffold"
	"qDocs/internal/server"
	"qDocs/internal/site"
	"qDocs/internal/watch"
)

func main() {
	configPath := flag.String("config", "settings.json", "path to settings.json")
	portOverride := flag.Int("port", 0, "override server port")
	flag.Parse()

	if err := scaffold.Ensure(*configPath, true); err != nil {
		fmt.Println("Init error:", err)
		os.Exit(1)
	}

	settings, err := config.Load(*configPath)
	if err != nil {
		fmt.Println("Config error:", err)
		os.Exit(1)
	}
	if *portOverride != 0 {
		settings.Server.Port = *portOverride
	}
	if errs := config.Validate(settings); len(errs) > 0 {
		for _, err := range errs {
			fmt.Println("Config validation error:", err)
		}
		os.Exit(1)
	}

	if err := site.BuildAll(settings); err != nil {
		fmt.Println("Build error:", err)
		os.Exit(1)
	}

	logCh := make(chan string, 64)
	srv, err := server.Serve(settings.Paths.Output, settings.Server.Host, settings.Server.Port, logCh, server.LogBlock)
	if err != nil {
		fmt.Println("Server error:", err)
		os.Exit(1)
	}
	fmt.Printf("Server running on http://%s:%d\n", settings.Server.Host, settings.Server.Port)

	go func() {
		for msg := range logCh {
			fmt.Println(msg)
		}
	}()

	buildMu := &sync.Mutex{}
	watchPaths := []string{
		*configPath,
		settings.Paths.Content,
		settings.Paths.Assets,
	}
	changes, stopWatch := watch.Start(watchPaths, 1500*time.Millisecond)
	go func() {
		for range changes {
			buildMu.Lock()
			fmt.Println("Changes detected. Rebuilding...")
			settings, err := config.Load(*configPath)
			if err != nil {
				fmt.Println("Rebuild error:", err)
				buildMu.Unlock()
				continue
			}
			if errs := config.Validate(settings); len(errs) > 0 {
				fmt.Println("Rebuild error:", errs[0])
				buildMu.Unlock()
				continue
			}
			if err := site.BuildAll(settings); err != nil {
				fmt.Println("Rebuild error:", err)
				buildMu.Unlock()
				continue
			}
			fmt.Println("Rebuild complete.")
			buildMu.Unlock()
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	stopWatch()
	_ = srv.Stop()
}
