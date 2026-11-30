package main

import (
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"windows11-debre/internal/logger"
	"windows11-debre/internal/models"
	"windows11-debre/internal/platform"
	"windows11-debre/internal/policyguard"
	"windows11-debre/internal/services"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	application.RegisterEvent[models.LogEntry]("debre:log")
	application.RegisterEvent[models.ProgressEvent]("debre:progress")
	application.RegisterEvent[string]("debre:state-changed")
}

func main() {
	engine := platform.NewEngine()

	// Headless Scheduled Task entrypoint: Windows11-debre-PolicyGuard
	for _, arg := range os.Args[1:] {
		if arg == "--apply-policy-guard" {
			if err := policyguard.RunHeadlessEnforcement(engine); err != nil {
				log.Fatalf("PolicyGuard enforcement failed: %v", err)
			}
			os.Exit(0)
		}
	}

	appLog := logger.New()
	ctx, err := services.NewAppContext(engine, appLog)
	if err != nil {
		log.Fatalf("Failed to initialize Windows11-debre context: %v", err)
	}

	snapshotSvc := services.NewSnapshotService(ctx)
	tweakSvc := services.NewTweakService(ctx)
	serviceMgr := services.NewServiceManagerService(ctx)
	appxSvc := services.NewAppXService(ctx)
	updateSvc := services.NewUpdateBlockerService(ctx)
	wimSvc := services.NewOfflineWimService(ctx)
	systemSvc := services.NewSystemService(ctx, tweakSvc, serviceMgr, appxSvc)

	app := application.New(application.Options{
		Name:        "Windows11-debre",
		Description: "Safe, reversible Windows 11 debloating and policy hardening desktop utility",
		Services: []application.Service{
			application.NewService(systemSvc),
			application.NewService(tweakSvc),
			application.NewService(serviceMgr),
			application.NewService(appxSvc),
			application.NewService(updateSvc),
			application.NewService(wimSvc),
			application.NewService(snapshotSvc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	appLog.SetEmitter(func(entry models.LogEntry) {
		app.Event.Emit("debre:log", entry)
	})
	ctx.EmitEvent = func(name string, payload any) {
		app.Event.Emit(name, payload)
	}

	appLog.Info("Core", "Windows11-debre initialized (simulated=%v, admin=%v)", engine.IsSimulated(), engine.IsAdmin())

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Windows11-debre",
		Width:            1280,
		Height:           820,
		MinWidth:         1024,
		MinHeight:        680,
		BackgroundColour: application.NewRGB(11, 14, 20),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
