# Clanker

Silent Windows application monitor that enforces time-based app restrictions and usage limits.

## Features

- **Time-based Allowlisting**: Only allow specific apps during configured time windows
- **Active Usage Monitoring**: Automatically terminates apps after 45 minutes of continuous foreground use
- **Completely Invisible**: No console window, no UI, no notifications, no system tray icon
- **Windows Service**: Runs as a background service starting automatically on boot
- **Silent Termination**: Apps close like a glitch - no warnings or messages

## Quick Start

### Step 1: Copy Files

Copy the following to your Windows computer:
- `clanker.exe` (the main application)
- `config.example.json` (rename to `config.json` after copying)

### Step 2: Configure (Optional)

Edit the config file at `C:\ProgramData\Clanker\config.json`:

```json
{
  "allowed_apps": [
    {
      "name": "chrome.exe",
      "time_windows": [
        { "start": "09:00", "end": "17:00" }
      ]
    },
    {
      "name": "notepad.exe",
      "time_windows": []
    }
  ],
  "max_active_minutes": 45,
  "log_file": "C:\\ProgramData\\Clanker\\logs\\clanker.log",
  "check_interval_sec": 5
}
```

### Step 3: Install Service

Open **Command Prompt as Administrator** and run:

```cmd
clanker.exe --install
```

That's it. The service is now installed and will start automatically on every boot.

### Step 4: Verify Installation

```cmd
clanker.exe --status
```

Expected output: `Service state: running`

## Configuration

### Config File Location

`C:\ProgramData\Clanker\config.json`

### Configuration Options

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `allowed_apps` | array | `[]` | List of apps with their time windows |
| `allowed_apps[].name` | string | required | Executable name (e.g., `chrome.exe`) |
| `allowed_apps[].time_windows` | array | required | Time ranges when app is allowed (empty array = always allowed) |
| `allowed_apps[].time_windows[].start` | string | required | Start time in HH:MM format (24-hour) |
| `allowed_apps[].time_windows[].end` | string | required | End time in HH:MM format (24-hour) |
| `max_active_minutes` | integer | `45` | Max continuous foreground time before termination |
| `log_file` | string | `C:\ProgramData\Clanker\logs\clanker.log` | Path to log file |
| `check_interval_sec` | integer | `5` | How often to check rules |

### Example Configurations

**Block all apps except during work hours:**
```json
{
  "allowed_apps": [
    {
      "name": "chrome.exe",
      "time_windows": [
        { "start": "09:00", "end": "17:00" }
      ]
    }
  ],
  "max_active_minutes": 45
}
```

**Allow an app all the time:**
```json
{
  "allowed_apps": [
    {
      "name": "notepad.exe",
      "time_windows": []
    }
  ]
}
```

**Multiple time windows for same app:**
```json
{
  "allowed_apps": [
    {
      "name": "chrome.exe",
      "time_windows": [
        { "start": "09:00", "end": "12:00" },
        { "start": "13:00", "end": "17:00" }
      ]
    }
  ]
}
```

## Command Line Options

Run `clanker.exe --help` to see all options:

```
clanker.exe [options]

Options:
  --install     Install as Windows service (starts on boot)
  --uninstall   Remove Windows service
  --start       Start the Windows service
  --stop        Stop the Windows service
  --status      Show service status
  --config      Path to config file
  --help        Show help message
```

## Managing the Service

### Start the service manually
```cmd
clanker.exe --start
```

### Stop the service temporarily
```cmd
clanker.exe --stop
```

### Check service status
```cmd
clanker.exe --status
```

### Uninstall completely
```cmd
clanker.exe --uninstall
```

## Logs

Logs are written to: `C:\ProgramData\Clanker\logs\clanker.log`

### Log Levels

- `INFO` - General information (service start/stop, etc.)
- `WARN` - Warnings
- `ERROR` - Errors (failed to terminate process, etc.)
- `ACTION` - App termination events

### Example Log Output

```
[2026-02-24 10:30:05] [INFO] Clanker service started
[2026-02-24 10:30:05] [INFO] Max active time: 45 minutes
[2026-02-24 10:35:12] [ACTION] Terminating chrome.exe (PID: 1234) - exceeded 45 min active time
[2026-02-24 10:35:12] [INFO] Successfully terminated chrome.exe (PID: 1234)
```

## How It Works

1. **Foreground Monitoring**: Tracks which app window is currently in focus
2. **Time Accumulation**: Counts active time only when the app is in the foreground
3. **Rule Enforcement**:
   - Checks if the app is allowed at the current time
   - Checks if the app has exceeded the maximum active minutes
4. **Silent Termination**: Kills the process immediately without any warning

## Uninstall

1. Open Command Prompt as Administrator
2. Run: `clanker.exe --uninstall`
3. Delete the installation folder (default: `C:\Program Files\Clanker`)
4. (Optional) Delete config folder: `C:\ProgramData\Clanker`

## Building from Source

### Prerequisites

- Go 1.21 or later
- Windows (for building or cross-compiling)

### Build Commands

```bash
# Build for Windows (64-bit)
GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui" -o clanker.exe ./cmd

# Build for Windows (32-bit)
GOOS=windows GOARCH=386 go build -ldflags="-H windowsgui" -o clanker_x86.exe ./cmd
```

The `-ldflags="-H windowsgui"` flag ensures no console window appears.

## Troubleshooting

### Service won't start

1. Check if you're running as Administrator
2. Check Windows Event Viewer for errors
3. Review logs at `C:\ProgramData\Clanker\logs\clanker.log`

### App not being terminated

1. Verify the executable name matches exactly (e.g., `chrome.exe`)
2. Check the config file syntax is valid JSON
3. Ensure the service is running: `clanker.exe --status`

### Need to temporarily disable

```cmd
clanker.exe --stop
# ... do your work ...
clanker.exe --start
```

## License

MIT License - see LICENSE file
