package monitor

import (
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32DLL              = windows.NewLazySystemDLL("user32.dll")
	procGetForegroundWindow = user32DLL.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessID = user32DLL.NewProc("GetWindowThreadProcessId")
	procEnumWindows = user32DLL.NewProc("EnumWindows")
	kernel32DLL              = windows.NewLazySystemDLL("kernel32.dll")
	procOpenProcess          = kernel32DLL.NewProc("OpenProcess")
	procCloseHandle          = kernel32DLL.NewProc("CloseHandle")
	procGetModuleFileNameExW = windows.NewLazySystemDLL("psapi.dll").NewProc("GetModuleFileNameExW")
	procTerminateProcess     = kernel32DLL.NewProc("TerminateProcess")
)

const (
	PROCESS_QUERY_INFORMATION = 0x0400
	PROCESS_VM_READ           = 0x0010
	PROCESS_TERMINATE         = 0x0001
	MAX_PATH                  = 260
)

// ProcessInfo holds information about a monitored process
type ProcessInfo struct {
	PID            uint32
	Name           string
	ActiveTime     time.Duration
	LastActiveTime time.Time
}

// Monitor tracks foreground window activity
type Monitor struct {
	mu              sync.RWMutex
	processes       map[uint32]*ProcessInfo
	maxActiveTime   time.Duration
	checkInterval   time.Duration
	stopChan        chan struct{}
	isRunning       bool
}

// NewMonitor creates a new monitor instance
func NewMonitor(maxActiveMinutes int, checkIntervalSec int) *Monitor {
	return &Monitor{
		processes:     make(map[uint32]*ProcessInfo),
		maxActiveTime: time.Duration(maxActiveMinutes) * time.Minute,
		checkInterval: time.Duration(checkIntervalSec) * time.Second,
		stopChan:      make(chan struct{}),
	}
}

// getForegroundWindow returns the handle of the foreground window
func getForegroundWindow() (windows.HWND, error) {
	ret, _, err := procGetForegroundWindow.Call()
	if ret == 0 {
		return 0, err
	}
	return windows.HWND(ret), nil
}

// getWindowProcessID returns the process ID that owns the window
func getWindowProcessID(hwnd windows.HWND) (uint32, error) {
	var pid uint32
	ret, _, err := procGetWindowThreadProcessID.Call(
		uintptr(hwnd),
		uintptr(unsafe.Pointer(&pid)),
	)
	if ret == 0 {
		return 0, err
	}
	return pid, nil
}

// getProcessName returns the executable name for a process ID
func getProcessName(pid uint32) (string, error) {
	h, _, err := procOpenProcess.Call(
		uintptr(PROCESS_QUERY_INFORMATION|PROCESS_VM_READ),
		0,
		uintptr(pid),
	)
	if h == 0 {
		return "", err
	}
	defer procCloseHandle.Call(h)

	var buf [MAX_PATH]uint16
	ret, _, _ := procGetModuleFileNameExW.Call(
		h,
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	if ret == 0 {
		return "", nil
	}

	name := windows.UTF16ToString(buf[:])
	// Extract just the filename
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '\\' || name[i] == '/' {
			return name[i+1:], nil
		}
	}
	return name, nil
}

// getRunningProcesses returns all running processes with their names
func getRunningProcesses() (map[uint32]string, error) {
	// Use Windows API to enumerate processes
	// For simplicity, we'll use a snapshot approach
	var err error
	processes := make(map[uint32]string)

	// We'll get the foreground window's process chain
	hwnd, err := getForegroundWindow()
	if err != nil {
		return processes, nil
	}

	// Get the process ID for the foreground window
	pid, err := getWindowProcessID(hwnd)
	if err != nil {
		return processes, nil
	}

	name, err := getProcessName(pid)
	if err == nil && name != "" {
		processes[pid] = name
	}

	return processes, nil
}

// Start begins monitoring
func (m *Monitor) Start() {
	m.mu.Lock()
	if m.isRunning {
		m.mu.Unlock()
		return
	}
	m.isRunning = true
	m.mu.Unlock()

	go m.monitorLoop()
}

// Stop stops monitoring
func (m *Monitor) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.isRunning {
		return
	}

	close(m.stopChan)
	m.isRunning = false
	m.stopChan = make(chan struct{})
}

// monitorLoop is the main monitoring loop
func (m *Monitor) monitorLoop() {
	ticker := time.NewTicker(m.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopChan:
			return
		case <-ticker.C:
			m.check()
		}
	}
}

// check performs a single monitoring check
func (m *Monitor) check() {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Get current foreground window
	hwnd, err := getForegroundWindow()
	if err != nil {
		return
	}

	pid, err := getWindowProcessID(hwnd)
	if err != nil {
		return
	}

	name, err := getProcessName(pid)
	if err != nil || name == "" {
		return
	}

	name = strings.ToLower(name)

	// Update or create process info
	if info, exists := m.processes[pid]; exists {
		// Process is still in foreground, accumulate active time
		now := time.Now()
		elapsed := now.Sub(info.LastActiveTime)
		info.ActiveTime += elapsed
		info.LastActiveTime = now
	} else {
		// New process
		m.processes[pid] = &ProcessInfo{
			PID:            pid,
			Name:           name,
			ActiveTime:     0,
			LastActiveTime: time.Now(),
		}
	}

	// Clean up processes that are no longer running or exceeded time
	m.cleanupProcesses()
}

// cleanupProcesses removes terminated processes and returns processes exceeding time limit
func (m *Monitor) cleanupProcesses() {
	for pid, info := range m.processes {
		// Check if process still exists
		h, _, _ := procOpenProcess.Call(
			uintptr(PROCESS_QUERY_INFORMATION),
			0,
			uintptr(pid),
		)
		if h == 0 {
			// Process no longer exists
			delete(m.processes, pid)
			continue
		}
		procCloseHandle.Call(h)

		// Check if exceeded max active time
		if info.ActiveTime >= m.maxActiveTime {
			// Mark for termination (handled by external callback)
		}
	}
}

// GetProcessesExceedingLimit returns processes that have exceeded the active time limit
func (m *Monitor) GetProcessesExceedingLimit() []ProcessInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var exceeded []ProcessInfo
	for _, info := range m.processes {
		if info.ActiveTime >= m.maxActiveTime {
			exceeded = append(exceeded, *info)
		}
	}
	return exceeded
}

// GetForegroundProcess returns the current foreground process
func (m *Monitor) GetForegroundProcess() (*ProcessInfo, error) {
	hwnd, err := getForegroundWindow()
	if err != nil {
		return nil, err
	}

	pid, err := getWindowProcessID(hwnd)
	if err != nil {
		return nil, err
	}

	name, err := getProcessName(pid)
	if err != nil {
		return nil, err
	}

	return &ProcessInfo{
		PID:  pid,
		Name: name,
	}, nil
}

// TerminateProcess forcefully terminates a process by PID
func TerminateProcess(pid uint32) error {
	h, _, err := procOpenProcess.Call(
		uintptr(PROCESS_TERMINATE),
		0,
		uintptr(pid),
	)
	if h == 0 {
		return err
	}
	defer procCloseHandle.Call(h)

	ret, _, err := procTerminateProcess.Call(h, 0)
	if ret == 0 {
		return err
	}

	return nil
}

// IsProcessRunning checks if a process with given PID is still running
func IsProcessRunning(pid uint32) bool {
	h, _, _ := procOpenProcess.Call(
		uintptr(PROCESS_QUERY_INFORMATION),
		0,
		uintptr(pid),
	)
	if h == 0 {
		return false
	}
	procCloseHandle.Call(h)
	return true
}
