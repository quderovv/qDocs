package main

import (
	"flag"
	"fmt"
	"os"
	"sync"
	"time"

	"qDocs/internal/config"
	"qDocs/internal/scaffold"
	"qDocs/internal/server"
	"qDocs/internal/site"
	"qDocs/internal/tui"
	"qDocs/internal/watch"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	configPath := flag.String("config", "settings.json", "path to settings.json")
	buildFlag := flag.Bool("build", false, "build site without TUI")
	initFlag := flag.Bool("init", false, "generate settings.json from contents")
	flag.Parse()

	if *initFlag {
		if err := scaffold.Ensure(*configPath, false); err != nil {
			fmt.Println("Init error:", err)
			os.Exit(1)
		}
		runInit(*configPath)
		return
	}

	if *buildFlag {
		if err := scaffold.Ensure(*configPath, true); err != nil {
			fmt.Println("Init error:", err)
			os.Exit(1)
		}
		runBuild(*configPath)
		return
	}

	if flag.NArg() > 0 {
		if flag.Arg(0) == "build" {
			if err := scaffold.Ensure(*configPath, true); err != nil {
				fmt.Println("Init error:", err)
				os.Exit(1)
			}
			runBuild(*configPath)
			return
		}
		if flag.Arg(0) == "init" {
			if err := scaffold.Ensure(*configPath, false); err != nil {
				fmt.Println("Init error:", err)
				os.Exit(1)
			}
			runInit(*configPath)
			return
		}
	}

	if err := scaffold.Ensure(*configPath, true); err != nil {
		fmt.Println("Init error:", err)
		os.Exit(1)
	}

	var buildMu sync.Mutex

	buildFn := func() (string, error) {
		buildMu.Lock()
		defer buildMu.Unlock()
		settings, err := config.Load(*configPath)
		if err != nil {
			return "", err
		}
		if errs := config.Validate(settings); len(errs) > 0 {
			return "", errs[0]
		}
		if err := site.BuildAll(settings); err != nil {
			return "", err
		}
		return settings.Paths.Output, nil
	}

	clearFn := func() (string, error) {
		settings, err := config.Load(*configPath)
		if err != nil {
			return "", err
		}
		if err := config.ValidateOutputPath(settings.Paths.Output); err != nil {
			return "", err
		}
		if err := os.RemoveAll(settings.Paths.Output); err != nil {
			return "", err
		}
		return settings.Paths.Output, nil
	}

	serveFn := func(dir string, host string, port int, logCh chan<- string) (func() error, error) {
		srv, err := server.Serve(dir, host, port, logCh, server.LogDrop)
		if err != nil {
			return nil, err
		}
		settings, err := config.Load(*configPath)
		if err != nil {
			return srv.Stop, nil
		}
		watchPaths := []string{
			*configPath,
			settings.Paths.Content,
			settings.Paths.Assets,
		}
		changes, stopWatch := watch.Start(watchPaths, 1500*time.Millisecond)
		sendLog := func(msg string) {
			select {
			case logCh <- msg:
			default:
			}
		}
		go func() {
			for range changes {
				buildMu.Lock()
				sendLog("Changes detected. Rebuilding...")
				settings, err := config.Load(*configPath)
				if err != nil {
					sendLog("Rebuild error: " + err.Error())
					buildMu.Unlock()
					continue
				}
				if errs := config.Validate(settings); len(errs) > 0 {
					sendLog("Rebuild error: " + errs[0].Error())
					buildMu.Unlock()
					continue
				}
				if err := site.BuildAll(settings); err != nil {
					sendLog("Rebuild error: " + err.Error())
					buildMu.Unlock()
					continue
				}
				sendLog("Rebuild complete.")
				buildMu.Unlock()
			}
		}()
		stop := func() error {
			stopWatch()
			return srv.Stop()
		}
		return stop, nil
	}

	settings, err := config.Load(*configPath)
	if err != nil {
		fmt.Println("Config error:", err)
		os.Exit(1)
	}

	model := tui.NewModel(buildFn, serveFn, clearFn, settings.Server.Host, settings.Server.Port)
	program := tea.NewProgram(model)
	if _, err := program.Run(); err != nil {
		fmt.Println("TUI error:", err)
		os.Exit(1)
	}
}

func runBuild(configPath string) {
	settings, err := config.Load(configPath)
	if err != nil {
		fmt.Println("Config error:", err)
		os.Exit(1)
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

	fmt.Println("Build complete.")
}

func runInit(configPath string) {
	settings, err := config.GenerateFromContent("contents")
	if err != nil {
		fmt.Println("Init error:", err)
		os.Exit(1)
	}
	if err := config.WriteConfig(configPath, settings); err != nil {
		fmt.Println("Init error:", err)
		os.Exit(1)
	}
	fmt.Println("settings.json generated.")
}
