package main

import (
	"clanker/internal/config"
	"clanker/internal/logger"
	"clanker/internal/monitor"
	"clanker/internal/service"
	"flag"
	"fmt"
	"os"
	"time"
)

// AppHandler implements the service.Handler interface
type AppHandler struct {
	cfg     *config.Config
	log     *logger.Logger
	mon     *monitor.Monitor
	stopChan chan struct{}
}

// NewAppHandler creates a new application handler
func NewAppHandler(cfg *config.Config, log *logger.Logger) *AppHandler {
	return &AppHandler{
		cfg:      cfg,
		log:      log,
		mon:      monitor.NewMonitor(cfg.MaxActiveMinutes, cfg.CheckIntervalSec),
		stopChan: make(chan struct{}),
	}
}

// Start begins the monitoring service
func (h *AppHandler) Start() {
	h.log.Info("Clanker service started")
	h.log.Info("Max active time: %d minutes", h.cfg.MaxActiveMinutes)
	h.log.Info("Check interval: %d seconds", h.cfg.CheckIntervalSec)
	h.log.Info("Allowed apps: %d", len(h.cfg.AllowedApps))

	h.mon.Start()
	go h.enforcementLoop()
}

// Stop gracefully shuts down the service
func (h *AppHandler) Stop() {
	h.log.Info("Clanker service stopping")
	close(h.stopChan)
	h.mon.Stop()
	h.log.Close()
}

// enforcementLoop continuously enforces app rules
func (h *AppHandler) enforcementLoop() {
	ticker := time.NewTicker(time.Duration(h.cfg.CheckIntervalSec) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-h.stopChan:
			return
		case <-ticker.C:
			h.enforceRules()
		}
	}
}

// enforceRules checks and enforces all rules
func (h *AppHandler) enforceRules() {
	// Get current foreground process
	foregroundProc, err := h.mon.GetForegroundProcess()
	if err != nil {
		return
	}

	now := time.Now()

	// Rule 1: Check if app is allowed during current time window
	if !h.cfg.IsAppAllowed(foregroundProc.Name, now) {
		h.log.Action("Terminating %s (PID: %d) - not allowed at this time", foregroundProc.Name, foregroundProc.PID)
		if err := monitor.TerminateProcess(foregroundProc.PID); err != nil {
			h.log.Error("Failed to terminate %s: %v", foregroundProc.Name, err)
		} else {
			h.log.Info("Successfully terminated %s (PID: %d)", foregroundProc.Name, foregroundProc.PID)
		}
		return
	}

	// Rule 2: Check for processes exceeding active time limit
	exceeded := h.mon.GetProcessesExceedingLimit()
	for _, proc := range exceeded {
		if !monitor.IsProcessRunning(proc.PID) {
			continue
		}

		h.log.Action("Terminating %s (PID: %d) - exceeded %d min active time", 
			proc.Name, proc.PID, h.cfg.MaxActiveMinutes)
		
		if err := monitor.TerminateProcess(proc.PID); err != nil {
			h.log.Error("Failed to terminate %s: %v", proc.Name, err)
		} else {
			h.log.Info("Successfully terminated %s (PID: %d)", proc.Name, proc.PID)
		}
	}
}

func printUsage() {
	fmt.Println("Clanker - Silent App Monitor")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  clanker.exe [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  --install     Install as Windows service (starts on boot)")
	fmt.Println("  --uninstall   Remove Windows service")
	fmt.Println("  --start       Start the Windows service")
	fmt.Println("  --stop        Stop the Windows service")
	fmt.Println("  --status      Show service status")
	fmt.Println("  --config      Path to config file (default: C:\\ProgramData\\Clanker\\config.json)")
	fmt.Println("  --help        Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  clanker.exe --install")
	fmt.Println("  clanker.exe --config C:\\path\\to\\config.json")
}

func main() {
	install := flag.Bool("install", false, "Install as Windows service")
	uninstall := flag.Bool("uninstall", false, "Remove Windows service")
	start := flag.Bool("start", false, "Start the Windows service")
	stop := flag.Bool("stop", false, "Stop the Windows service")
	status := flag.Bool("status", false, "Show service status")
	configPath := flag.String("config", "", "Path to config file")
	help := flag.Bool("help", false, "Show help message")

	flag.Parse()

	if *help {
		printUsage()
		os.Exit(0)
	}

	// Handle service management commands
	if *install {
		exePath, err := os.Executable()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting executable path: %v\n", err)
			os.Exit(1)
		}
		if err := service.Install(exePath); err != nil {
			fmt.Fprintf(os.Stderr, "Error installing service: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Clanker service installed successfully")
		os.Exit(0)
	}

	if *uninstall {
		if err := service.Uninstall(); err != nil {
			fmt.Fprintf(os.Stderr, "Error uninstalling service: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Clanker service uninstalled successfully")
		os.Exit(0)
	}

	if *start {
		if err := service.StartService(); err != nil {
			fmt.Fprintf(os.Stderr, "Error starting service: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Clanker service started")
		os.Exit(0)
	}

	if *stop {
		if err := service.StopService(); err != nil {
			fmt.Fprintf(os.Stderr, "Error stopping service: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Clanker service stopped")
		os.Exit(0)
	}

	if *status {
		stat, err := service.Status()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting status: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Service state: %v\n", stat.State)
		os.Exit(0)
	}

	// Load configuration
	cfgPath := *configPath
	if cfgPath == "" {
		cfgPath = config.GetConfigPath()
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log, err := logger.New(cfg.LogFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing logger: %v\n", err)
		os.Exit(1)
	}

	// Create and run handler
	handler := NewAppHandler(cfg, log)
	svc := service.NewService(handler)
	svc.Run()
}
