# Claude Alerter

Desktop notifications for when Claude Code needs your attention.

Never miss when Claude is waiting for your input again! This tool integrates with Claude Code's hooks system to send
desktop notifications and play sounds when:

- 🔔 Claude has been waiting for your input for 60+ seconds
- 🔐 Claude needs permission to proceed with an action
- ✅ Claude completes a task (optional)
- ⚠️ A tool fails (optional)

**Click the notification to instantly open the project in your IDE!**

## Features

- **Cross-platform**: Works on macOS, Linux, and Windows
- **Desktop notifications**: Native OS notifications with click-to-open
- **IDE integration**: Click notifications to open the project in VS Code, Cursor, IntelliJ, and more
- **Sound alerts**: Plays a sound to get your attention
- **Project-aware**: Shows which project needs attention
- **Auto-detect IDE**: Automatically finds your installed IDE
- **Configurable**: Customize what triggers alerts
- **Per-project settings**: Different settings for different projects

## Supported IDEs

The alerter auto-detects and supports:

- **VS Code** / VS Code Insiders
- **Cursor**
- **Zed**
- **JetBrains IDEs**: IntelliJ IDEA, GoLand, PyCharm, WebStorm, Fleet
- **Sublime Text**
- **Vim** / **Neovim** / MacVim / Neovide
- **Emacs**

## Quick Start

### Installation

```bash
# Clone or download the project
cd claude-alerter

# Run the installer
./install.sh
```

The installer will:

1. Build the Go binary
2. Install it to `~/.local/bin`
3. Create a default configuration
4. Configure Claude Code hooks
5. Detect your installed IDEs

### Manual Installation

```bash
# Build
go build -o claude-alerter .

# Install (adjust path as needed)
cp claude-alerter ~/.local/bin/

# Initialize config
claude-alerter --init

# Show hook configuration
claude-alerter --hook-config
```

Then add the hook configuration to your `~/.claude/settings.json`.

## Configuration

Configuration is loaded from (in order of priority):

1. `$CLAUDE_PROJECT_DIR/.claude/alerter.json` (project-specific)
2. `~/.claude/alerter.json` (user-wide)
3. `~/.config/claude-alerter/config.json` (alternative location)

### Default Configuration

```json
{
  "enable_notification": true,
  "enable_sound": true,
  "preferred_ide": "",
  "open_ide_on_click": true,
  "alert_on_idle": true,
  "alert_on_permission": true,
  "alert_on_stop": false,
  "alert_on_error": false,
  "cooldown_seconds": 5,
  "verbose": false
}
```

### Configuration Options

| Option                | Type     | Default | Description                                 |
|-----------------------|----------|---------|---------------------------------------------|
| `enable_notification` | bool     | `true`  | Enable desktop notifications                |
| `enable_sound`        | bool     | `true`  | Enable sound alerts                         |
| `preferred_ide`       | string   | `""`    | Preferred IDE (auto-detect if empty)        |
| `open_ide_on_click`   | bool     | `true`  | Open IDE when notification is clicked       |
| `sound_file`          | string   | `""`    | Custom sound file path                      |
| `icon_path`           | string   | `""`    | Custom notification icon                    |
| `alert_on_idle`       | bool     | `true`  | Alert when Claude is waiting for input      |
| `alert_on_permission` | bool     | `true`  | Alert when permission is needed             |
| `alert_on_stop`       | bool     | `false` | Alert when Claude finishes a task           |
| `alert_on_error`      | bool     | `false` | Alert on tool failures                      |
| `ignore_projects`     | []string | `[]`    | Projects to ignore                          |
| `only_projects`       | []string | `[]`    | Only alert for these projects               |
| `quiet_start`         | string   | `""`    | Quiet hours start (e.g., "22:00")           |
| `quiet_end`           | string   | `""`    | Quiet hours end (e.g., "08:00")             |
| `cooldown_seconds`    | int      | `5`     | Minimum seconds between alerts              |
| `verbose`             | bool     | `false` | Enable verbose logging                      |

### IDE Configuration

The alerter will auto-detect your IDE. To set a preferred IDE:

```json
{
  "preferred_ide": "cursor"
}
```

Supported values: `vscode`, `cursor`, `intellij`, `goland`, `pycharm`, `webstorm`, `sublime`, `zed`, `fleet`, `vim`, `neovim`, `emacs`

To disable click-to-open:

```json
{
  "open_ide_on_click": false
}
```

### Per-Project Configuration

Create `.claude/alerter.json` in your project directory to override settings:

```json
{
  "preferred_ide": "goland",
  "enable_sound": false,
  "alert_on_stop": true
}
```

## Hook Information

The alerter receives rich context from Claude Code hooks:

### Available Data

| Field               | Description                                    |
|---------------------|------------------------------------------------|
| `session_id`        | Unique session identifier                      |
| `cwd`               | Current working directory (project path)       |
| `transcript_path`   | Path to conversation history                   |
| `message`           | The notification message                       |
| `notification_type` | Type: `idle_prompt`, `permission_prompt`, etc. |

### Environment Variables

| Variable             | Description                |
|----------------------|----------------------------|
| `CLAUDE_PROJECT_DIR` | Project root directory     |
| `CLAUDE_CODE_REMOTE` | "true" if running remotely |

## Claude Code Hook Configuration

The installer automatically adds hooks, but you can also configure them manually.

Add to `~/.claude/settings.json`:

```json
{
  "hooks": {
    "Notification": [
      {
        "matcher": "idle_prompt|permission_prompt",
        "hooks": [
          {
            "type": "command",
            "command": "/path/to/claude-alerter",
            "timeout": 10
          }
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "/path/to/claude-alerter",
            "timeout": 10
          }
        ]
      }
    ]
  }
}
```

Or use the `/hooks` command in Claude Code to configure interactively.

## Usage

```bash
# Test notifications (with click-to-open)
claude-alerter --test

# List detected IDEs
claude-alerter --list-ides

# Open a project in your IDE
claude-alerter --open /path/to/project

# Show hook configuration
claude-alerter --hook-config

# Initialize config file
claude-alerter --init

# Show version
claude-alerter --version

# Use custom config file
claude-alerter --config /path/to/config.json

# Enable verbose logging
claude-alerter --verbose
```

## How It Works

1. Claude Code triggers hooks at specific lifecycle events
2. The `Notification` hook fires when Claude has been idle for 60+ seconds or needs permission
3. Claude Code pipes JSON data to the alerter via stdin
4. The alerter parses the event and sends a desktop notification
5. When you click the notification, it opens the project in your IDE

### Notification Types

- **idle_prompt**: Claude has been waiting for user input for 60+ seconds
- **permission_prompt**: Claude needs permission to use a tool
- **auth_success**: Authentication completed successfully
- **elicitation_dialog**: Claude needs input for MCP tool

## Click-to-Open Details

The click behavior varies by platform:

### macOS

Best experience with `terminal-notifier` or `alerter`:

```bash
brew install terminal-notifier
# or
brew install alerter
```

Without these tools, notifications still work but click-to-open may be limited.

### Linux

Uses `notify-send`. Click-to-open works on GNOME and KDE with recent versions.

### Windows

Uses Windows Toast notifications with native action button support.

## Troubleshooting

### No notifications appearing

1. Check that notifications are enabled in your OS settings
2. Test manually: `claude-alerter --test`
3. Enable verbose mode: add `"verbose": true` to config
4. Check Claude Code hooks: `/hooks` command

### Click-to-open not working

1. Check IDE is detected: `claude-alerter --list-ides`
2. Verify preferred_ide setting in config
3. On macOS, install `terminal-notifier`: `brew install terminal-notifier`

### No sound playing

On Linux, the alerter tries multiple audio players:

- PulseAudio: `paplay`
- ALSA: `aplay`
- MPV: `mpv`
- FFmpeg: `ffplay`

Install one of these if you don't have any.

### Permissions issues

Make sure the binary is executable:

```bash
chmod +x ~/.local/bin/claude-alerter
```

## Development

```bash
# Run tests
go test ./...

# Build with debug info
go build -gcflags="all=-N -l" -o claude-alerter .

# Test with sample input
echo '{"hook_event_name":"Notification","notification_type":"idle_prompt","message":"Test","cwd":"/home/user/project"}' | ./claude-alerter --verbose

# Test IDE detection
./claude-alerter --list-ides

# Test opening a project
./claude-alerter --open .
```

## License

MIT License - feel free to modify and distribute.

## Credits

Built for use with [Claude Code](https://claude.com/claude-code) by Anthropic.
