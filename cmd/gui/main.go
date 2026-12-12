package main

import (
	"log"
	"os"

	"github.com/tcp404/OneTiny/internal/accesslog"
	"github.com/tcp404/OneTiny/internal/app"
	"github.com/tcp404/OneTiny/internal/config"
	"github.com/tcp404/OneTiny/internal/gui"
	"github.com/tcp404/OneTiny/internal/runtime"
	"github.com/tcp404/OneTiny/internal/server"
	"github.com/tcp404/OneTiny/internal/updater"
)

func main() {
	if updater.IsHelperInvocation(os.Args[1:]) {
		if err := updater.RunHelperFromArgs(os.Args[1:]); err != nil {
			log.Fatal(err)
		}
		return
	}

	configPath, err := config.DefaultPath()
	if err != nil {
		log.Fatal(err)
	}
	configDir, err := config.DefaultDir()
	if err != nil {
		log.Fatal(err)
	}
	store := config.NewStore(configPath)
	cfg, err := store.Load()
	if err != nil {
		log.Fatal(err)
	}
	runtimeState := runtime.New(runtime.SnapshotFromConfig(app.RuntimeConfig(cfg), runtime.NewProcess()))
	logger := accesslog.New(accesslog.DefaultPath())
	appService := app.NewService(app.Dependencies{
		ConfigStore: store,
		Runtime:     runtimeState,
		Manager:     server.NewManagerWithDependencies(server.Dependencies{Runtime: runtimeState, AccessLog: logger}),
		Logger:      logger,
	})
	if err := gui.Run(gui.Dependencies{AppService: appService, ConfigDir: configDir}); err != nil {
		log.Fatal(err)
	}
}
