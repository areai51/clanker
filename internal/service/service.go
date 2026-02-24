package service

import (
	"fmt"
	"time"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/debug"
	"golang.org/x/sys/windows/svc/eventlog"
	"golang.org/x/sys/windows/svc/mgr"
)

const serviceName = "Clanker"

// Handler defines the interface for the service logic
type Handler interface {
	Start()
	Stop()
}

// Service wraps the Windows service functionality
type Service struct {
	handler Handler
	logger  debug.Log
}

// NewService creates a new service instance
func NewService(handler Handler) *Service {
	return &Service{
		handler: handler,
	}
}

// Run starts the service
func (s *Service) Run() {
	isInteractive, _ := svc.IsWindowsService()
	isInteractive = !isInteractive
	
	if isInteractive {
		// Running interactively (for testing)
		s.runInteractive()
	} else {
		// Running as a service
		s.runAsService()
	}
}

// runInteractive runs the service in interactive mode (not as a Windows service)
func (s *Service) runInteractive() {
	fmt.Printf("[%s] Starting in interactive mode\n", time.Now().Format("15:04:05"))
	s.handler.Start()

	// Wait for interrupt signal (simplified for interactive mode)
	select {}
}

// runAsService runs as a proper Windows service
func (s *Service) runAsService() {
	run := svc.Run
	run(serviceName, s)
}

// Execute is called by the Windows Service Control Manager
func (s *Service) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown

	changes <- svc.Status{State: svc.StartPending}
	s.handler.Start()
	changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}

loop:
	for c := range r {
		switch c.Cmd {
		case svc.Interrogate:
			changes <- c.CurrentStatus
		case svc.Stop, svc.Shutdown:
			s.handler.Stop()
			break loop
		default:
			s.Error(fmt.Sprintf("unexpected control request #%d", c))
		}
	}

	changes <- svc.Status{State: svc.StopPending}
	return false, 0
}

// Info logs an info message
func (s *Service) Info(format string, args ...interface{}) {
	if s.logger != nil {
		s.logger.Info(1, fmt.Sprintf(format, args...))
	}
}

// Error logs an error message
func (s *Service) Error(format string, args ...interface{}) {
	if s.logger != nil {
		s.logger.Error(1, fmt.Sprintf(format, args...))
	}
}

// Install installs the Windows service
func Install(exePath string) error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connecting to service control manager: %w", err)
	}
	defer m.Disconnect()

	service, err := m.OpenService(serviceName)
	if err == nil {
		service.Close()
		return fmt.Errorf("service %s already exists", serviceName)
	}

	service, err = m.CreateService(serviceName, exePath, mgr.Config{
		DisplayName: "Clanker App Monitor",
		Description: "Monitors and controls application usage - silently terminates apps exceeding time limits",
		StartType:   mgr.StartAutomatic,
	})
	if err != nil {
		return fmt.Errorf("creating service: %w", err)
	}
	defer service.Close()

	// Create event log source
	err = eventlog.InstallAsEventCreate(serviceName, eventlog.Error|eventlog.Warning|eventlog.Info)
	if err != nil {
		// Non-fatal, service will still work
		fmt.Printf("Warning: Could not create event log source: %v\n", err)
	}

	return nil
}

// Uninstall removes the Windows service
func Uninstall() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connecting to service control manager: %w", err)
	}
	defer m.Disconnect()

	service, err := m.OpenService(serviceName)
	if err != nil {
		return fmt.Errorf("service not found: %w", err)
	}
	defer service.Close()

	_, err = service.Control(svc.Stop)
	if err != nil {
		// Service might not be running, continue with removal
	}

	err = service.Delete()
	if err != nil {
		return fmt.Errorf("deleting service: %w", err)
	}

	// Remove event log source
	err = eventlog.Remove(serviceName)
	if err != nil {
		// Non-fatal
		fmt.Printf("Warning: Could not remove event log source: %v\n", err)
	}

	return nil
}

// StartService starts the service
func StartService() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connecting to service control manager: %w", err)
	}
	defer m.Disconnect()

	service, err := m.OpenService(serviceName)
	if err != nil {
		return fmt.Errorf("opening service: %w", err)
	}
	defer service.Close()

	err = service.Start()
	if err != nil {
		return fmt.Errorf("starting service: %w", err)
	}

	return nil
}

// StopService stops the service
func StopService() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connecting to service control manager: %w", err)
	}
	defer m.Disconnect()

	service, err := m.OpenService(serviceName)
	if err != nil {
		return fmt.Errorf("opening service: %w", err)
	}
	defer service.Close()

	_, err = service.Control(svc.Stop)
	if err != nil {
		return fmt.Errorf("stopping service: %w", err)
	}

	return nil
}

// Status returns the current service status
func Status() (svc.Status, error) {
	m, err := mgr.Connect()
	if err != nil {
		return svc.Status{}, fmt.Errorf("connecting to service control manager: %w", err)
	}
	defer m.Disconnect()

	service, err := m.OpenService(serviceName)
	if err != nil {
		return svc.Status{}, fmt.Errorf("opening service: %w", err)
	}
	defer service.Close()

	return service.Query()
}
