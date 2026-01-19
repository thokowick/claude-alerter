# Claude Alerter

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Platform](https://img.shields.io/badge/Platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey)](https://github.com/thokowick/claude-alerter)

Desktop notifications for when Claude Code needs your attention. **Click to open the project in your IDE!**

Never miss when Claude is waiting for your input again! This tool integrates with Claude Code's hooks system to send
desktop notifications and play sounds when:

- 🔔 **Idle Alert** — Claude has been waiting for your input for 60+ seconds
- 🔐 **Permission Alert** — Claude needs permission to proceed with an action
- ✅ **Task Complete** — Claude completes a task (optional)
- ⚠️ **Error Alert** — A tool fails (optional)

## ✨ Features

| Feature                | Description                                         |
|------------------------|-----------------------------------------------------|
| 🖱️ **Click-to-Open**  | Click notification → opens project in your IDE      |
| 🔍 **Auto-Detect IDE** | Automatically finds VS Code, Cursor, IntelliJ, etc. |
| 🔊 **Sound Alerts**    | Plays a sound to get your attention                 |
| 📁 **Project-Aware**   | Shows which project needs attention                 |
| ⚙️ **Configurable**    | Customize triggers, IDE, sounds, and more           |
| 🌍 **Cross-Platform**  | Works on macOS, Linux, and Windows                  |

## 🖥️ Supported IDEs

The alerter auto-detects and supports:

| IDE               | Commands                 | URL Scheme    |
|-------------------|--------------------------|---------------|
| **VS Code**       | `code`, `code-insiders`  | `vscode://`   |
| **Cursor**        | `cursor`                 | `cursor://`   |
| **Zed**           | `zed`                    | `zed://`      |
| **IntelliJ IDEA** | `idea`, `idea64`         | `idea://`     |
| **GoLand**        | `goland`                 | `goland://`   |
| **PyCharm**       | `pycharm`, `charm`       | `pycharm://`  |
| **WebStorm**      | `webstorm`               | `webstorm://` |
| **Fleet**         | `fleet`                  | `fleet://`    |
| **Sublime Text**  | `subl`                   | `subl://`     |
| **Vim/Neovim**    | `vim`, `nvim`, `neovide` | —             |
| **Emacs**         | `emacs`, `emacsclient`   | —             |

## 🚀 Quick Start

### Installation

```bash
# Option 1: Install with Go
go install github.com/thokowick/claude-alerter@latest

# Option 2: Clone and build
git clone https://github.com/thokowick/claude-alerter.git
cd claude-alerter
./install.sh
```

### Setup Claude Code Hooks

```bash
# Initialize config and show hook configuration
claude-alerter --init
claude-alerter --hook-config
```

Add the output to `~/.claude/settings.json`, or use the `/hooks` command in Claude Code.

### Test It

```bash
claude-alerter --test
```

## ⚙️ Configuration

Configuration files are loaded in this priority order:

1. `$CLAUDE_PROJECT_DIR/.claude/alerter.json` — project-specific
2. `~/.claude/alerter.json` — user-wide
3. `~/.config/claude-alerter/config.json` — alternative location

### Example Configuration

```json
{
  "enable_notification": true,
  "enable_sound": true,
  "preferred_ide": "cursor",
  "open_ide_on_click": true,
  "alert_on_idle": true,
  "alert_on_permission": true,
  "alert_on_stop": false,
  "alert_on_error": false,
  "cooldown_seconds": 5,
  "verbose": false
}
```

### All Options

| Option                | Type     | Default | Description                          |
|-----------------------|----------|---------|--------------------------------------|
| `enable_notification` | bool     | `true`  | Enable desktop notifications         |
| `enable_sound`        | bool     | `true`  | Enable sound alerts                  |
| `preferred_ide`       | string   | `""`    | Preferred IDE (auto-detect if empty) |
| `open_ide_on_click`   | bool     | `true`  | Open IDE when notification clicked   |
| `sound_file`          | string   | `""`    | Custom sound file path               |
| `icon_path`           | string   | `""`    | Custom notification icon             |
| `alert_on_idle`       | bool     | `true`  | Alert when Claude waiting for input  |
| `alert_on_permission` | bool     | `true`  | Alert when permission needed         |
| `alert_on_stop`       | bool     | `false` | Alert when Claude finishes task      |
| `alert_on_error`      | bool     | `false` | Alert on tool failures               |
| `ignore_projects`     | []string | `[]`    | Projects to ignore                   |
| `only_projects`       | []string | `[]`    | Only alert for these projects        |
| `cooldown_seconds`    | int      | `5`     | Min seconds between alerts           |
| `verbose`             | bool     | `false` | Enable verbose logging               |

### Setting Your Preferred IDE

The easiest way to set your preferred IDE is with the `--set-ide` command:

```bash
# Set your preferred IDE
claude-alerter --set-ide goland
claude-alerter --set-ide vscode
claude-alerter --set-ide cursor

# See all detected IDEs on your system
claude-alerter --list-ides
```

**Supported IDE values:**

| Category         | Value      | IDE                  |
|------------------|------------|----------------------|
| Code Editors     | `vscode`   | Visual Studio Code   |
|                  | `cursor`   | Cursor               |
|                  | `zed`      | Zed                  |
|                  | `sublime`  | Sublime Text         |
| JetBrains        | `intellij` | IntelliJ IDEA        |
|                  | `goland`   | GoLand               |
|                  | `pycharm`  | PyCharm              |
|                  | `webstorm` | WebStorm             |
|                  | `fleet`    | Fleet                |
| Terminal Editors | `vim`      | Vim                  |
|                  | `neovim`   | Neovim               |
|                  | `emacs`    | Emacs                |

Alternatively, edit the config file directly:

```json
{
  "preferred_ide": "goland"
}
```

If no preferred IDE is set, the alerter auto-detects installed IDEs and uses the first one found (preferring VS Code and Cursor).

### Per-Project Settings

Create `.claude/alerter.json` in your project:

```json
{
  "preferred_ide": "goland",
  "alert_on_stop": true
}
```

## 🔧 Claude Code Hook Setup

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
            "command": "claude-alerter",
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
            "command": "claude-alerter",
            "timeout": 10
          }
        ]
      }
    ]
  }
}
```

## 📖 CLI Reference

```bash
claude-alerter [options]

Options:
  --test          Send a test notification
  --list-ides     List detected IDEs
  --set-ide IDE   Set your preferred IDE (e.g., vscode, cursor, goland)
  --open PATH     Open a project in your IDE
  --hook-config   Show Claude Code hook configuration
  --init          Initialize config file
  --config PATH   Use custom config file
  --verbose       Enable verbose logging
  --version       Show version
  --help          Show help
```

## 🔔 Hook Data

The alerter receives this context from Claude Code:

| Field               | Description                              |
|---------------------|------------------------------------------|
| `session_id`        | Unique session identifier                |
| `cwd`               | Current working directory (project path) |
| `transcript_path`   | Path to conversation history             |
| `message`           | The notification message                 |
| `notification_type` | `idle_prompt`, `permission_prompt`, etc. |

Environment variables:

- `CLAUDE_PROJECT_DIR` — Project root directory
- `CLAUDE_CODE_REMOTE` — `"true"` if running remotely

## 🖱️ Click-to-Open Platform Notes

### macOS

For the best click-to-open experience, install one of these:

```bash
brew install terminal-notifier  # Recommended
# or
brew install alerter
```

### Linux

Uses `notify-send`. Click actions work on GNOME and KDE with recent versions.

### Windows

Uses Windows Toast notifications with native action button support.

## 🐛 Troubleshooting

### No notifications appearing

1. Check OS notification settings are enabled
2. Test: `claude-alerter --test`
3. Enable verbose: `"verbose": true` in config
4. Check hooks: run `/hooks` in Claude Code

### Click-to-open not working

1. Verify IDE detected: `claude-alerter --list-ides`
2. Check `preferred_ide` in config
3. macOS: Install `terminal-notifier`

### No sound

Linux needs one of: `paplay`, `aplay`, `mpv`, or `ffplay`

## 🛠️ Development

```bash
# Build
go build -o claude-alerter .

# Run tests
go test ./...

# Test with sample hook input
echo '{"hook_event_name":"Notification","notification_type":"idle_prompt","message":"Test","cwd":"/home/user/project"}' | ./claude-alerter --verbose

# Cross-compile
make build-all
```

## 📄 License

MIT License — feel free to modify and distribute.

## 🙏 Credits

Built for use with [Claude Code](https://claude.ai/code) by Anthropic.

---

**Like this tool?** Give it a ⭐ on GitHub!
