package app

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"

	"hypr-input-switcher/internal/config"
	"hypr-input-switcher/internal/inputmethod"
	"hypr-input-switcher/internal/notification"
	"hypr-input-switcher/pkg/logger"
)

// Application represents the main application
type Application struct {
	configManager *config.Manager
	restartChan   chan struct{}
}

// NewApplication creates a new application instance
func NewApplication() *Application {
	return &Application{
		restartChan: make(chan struct{}, 1),
	}
}

// Run starts the application
func (app *Application) Run(configPath string, watchConfig bool) error {
	// Load configuration with specified path
	configManager, err := config.NewManager(configPath)
	if err != nil {
		return fmt.Errorf("failed to create config manager: %w", err)
	}

	_, err = configManager.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	app.configManager = configManager

	// Register config change callback
	app.configManager.AddCallback(app.onConfigChanged)

	// Start config file watching if enabled
	if watchConfig {
		if err := app.configManager.StartWatching(); err != nil {
			logger.Errorf("Failed to start config watching: %v", err)
			// Continue without watching
		} else {
			logger.Debug("Config file watching enabled")
			defer app.configManager.StopWatching()
		}
	}

	// Set up signal handling
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Start monitoring loop with restart capability
	return app.runMonitoringLoop(ctx)
}

// runMonitoringLoop handles the main monitoring with restart capability
func (app *Application) runMonitoringLoop(ctx context.Context) error {
	for {
		if ctx.Err() != nil {
			return nil
		}
		// Only this loop owns the switcher and notifier. Read the latest
		// config once the previous monitoring session has stopped.
		cfg := app.configManager.GetConfig()
		switcher := inputmethod.NewSwitcher(cfg)
		switcher.SetNotifier(notification.NewNotifier(cfg))
		monitorCtx, cancel := context.WithCancel(ctx)

		// Start monitoring in a goroutine
		errChan := make(chan error, 1)
		go func() {
			errChan <- switcher.MonitorAndSwitch(monitorCtx)
		}()

		// Wait for either completion, restart signal, or parent context cancellation
		select {
		case err := <-errChan:
			cancel()
			if err != nil && ctx.Err() == nil {
				return err
			}
			return nil

		case <-app.restartChan:
			logger.Info("Restarting monitoring loop with new configuration...")
			// Cancel current monitoring
			cancel()
			// Wait for current monitoring to stop
			<-errChan
			// Continue to next iteration to restart

		case <-ctx.Done():
			cancel()
			<-errChan
			return nil
		}
	}
}

// onConfigChanged handles configuration changes
func (app *Application) onConfigChanged(_ *config.Config) {
	// Signal to restart monitoring loop
	select {
	case app.restartChan <- struct{}{}:
	default:
		// Channel is full, restart is already pending
	}
}
