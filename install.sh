#!/bin/bash
# Claude Alerter Installation Script
# Builds and installs the claude-alerter binary and configures Claude Code hooks

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
CLAUDE_SETTINGS_DIR="$HOME/.claude"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

print_status() {
    echo -e "${BLUE}==>${NC} $1"
}

print_success() {
    echo -e "${GREEN}✓${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}!${NC} $1"
}

print_error() {
    echo -e "${RED}✗${NC} $1"
}

# Check for Go installation
check_go() {
    if ! command -v go &> /dev/null; then
        print_error "Go is not installed. Please install Go 1.21+ from https://go.dev/dl/"
        exit 1
    fi

    GO_VERSION=$(go version | grep -oP 'go\d+\.\d+' | head -1)
    print_success "Found Go: $GO_VERSION"
}

# Build the binary
build() {
    print_status "Building claude-alerter..."
    cd "$SCRIPT_DIR"

    # Download dependencies
    go mod download
    go mod tidy

    # Build with version info
    VERSION=$(git describe --tags --always 2>/dev/null || echo "0.1.0")
    go build -ldflags "-X main.Version=$VERSION" -o claude-alerter .

    print_success "Built claude-alerter binary"
}

# Install the binary
install_binary() {
    print_status "Installing to $INSTALL_DIR..."

    mkdir -p "$INSTALL_DIR"
    cp "$SCRIPT_DIR/claude-alerter" "$INSTALL_DIR/"
    chmod +x "$INSTALL_DIR/claude-alerter"

    # Check if INSTALL_DIR is in PATH
    if [[ ":$PATH:" != *":$INSTALL_DIR:"* ]]; then
        print_warning "$INSTALL_DIR is not in your PATH"
        echo "Add this to your shell profile (.bashrc, .zshrc, etc.):"
        echo "  export PATH=\"\$PATH:$INSTALL_DIR\""
    fi

    print_success "Installed to $INSTALL_DIR/claude-alerter"
}

# Initialize configuration
init_config() {
    print_status "Initializing configuration..."

    mkdir -p "$CLAUDE_SETTINGS_DIR"

    # Create alerter config if it doesn't exist
    ALERTER_CONFIG="$CLAUDE_SETTINGS_DIR/alerter.json"
    if [ ! -f "$ALERTER_CONFIG" ]; then
        cat > "$ALERTER_CONFIG" << 'EOF'
{
  "enable_notification": true,
  "enable_sound": true,
  "alert_on_idle": true,
  "alert_on_permission": true,
  "alert_on_stop": false,
  "alert_on_error": false,
  "cooldown_seconds": 5,
  "verbose": false
}
EOF
        print_success "Created alerter config: $ALERTER_CONFIG"
    else
        print_warning "Alerter config already exists: $ALERTER_CONFIG"
    fi
}

# Configure Claude Code hooks
configure_hooks() {
    print_status "Configuring Claude Code hooks..."

    SETTINGS_FILE="$CLAUDE_SETTINGS_DIR/settings.json"
    BINARY_PATH="$INSTALL_DIR/claude-alerter"

    # Create or update settings.json
    if [ -f "$SETTINGS_FILE" ]; then
        # Check if jq is available for JSON manipulation
        if command -v jq &> /dev/null; then
            # Backup existing settings
            cp "$SETTINGS_FILE" "$SETTINGS_FILE.backup"

            # Add hooks using jq
            HOOKS_CONFIG=$(cat << EOF
{
  "Notification": [
    {
      "matcher": "idle_prompt|permission_prompt",
      "hooks": [
        {
          "type": "command",
          "command": "$BINARY_PATH",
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
          "command": "$BINARY_PATH",
          "timeout": 10
        }
      ]
    }
  ]
}
EOF
)
            # Merge hooks into existing settings
            jq --argjson hooks "$HOOKS_CONFIG" '.hooks = ($hooks + (.hooks // {}))' "$SETTINGS_FILE.backup" > "$SETTINGS_FILE"
            print_success "Updated Claude Code hooks in $SETTINGS_FILE"
            print_warning "Backup saved to $SETTINGS_FILE.backup"
        else
            print_warning "jq not found. Please manually add hooks to $SETTINGS_FILE"
            echo ""
            echo "Run: claude-alerter --hook-config"
            echo "And add the output to your settings.json"
        fi
    else
        # Create new settings file
        cat > "$SETTINGS_FILE" << EOF
{
  "hooks": {
    "Notification": [
      {
        "matcher": "idle_prompt|permission_prompt",
        "hooks": [
          {
            "type": "command",
            "command": "$BINARY_PATH",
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
            "command": "$BINARY_PATH",
            "timeout": 10
          }
        ]
      }
    ]
  }
}
EOF
        print_success "Created Claude Code settings with hooks: $SETTINGS_FILE"
    fi
}

# Test the installation
test_install() {
    print_status "Testing notification..."

    if "$INSTALL_DIR/claude-alerter" --test; then
        print_success "Test notification sent!"
    else
        print_error "Test notification failed"
        exit 1
    fi
}

# Main installation flow
main() {
    echo ""
    echo "╔══════════════════════════════════════════╗"
    echo "║     Claude Alerter Installation          ║"
    echo "╚══════════════════════════════════════════╝"
    echo ""

    check_go
    build
    install_binary
    init_config
    configure_hooks

    echo ""
    print_status "Testing installation..."
    test_install

    echo ""
    echo "╔══════════════════════════════════════════╗"
    echo "║     Installation Complete! 🎉            ║"
    echo "╚══════════════════════════════════════════╝"
    echo ""
    echo "You'll now receive desktop notifications when Claude Code:"
    echo "  • Is waiting for your input (idle for 60+ seconds)"
    echo "  • Needs permission to proceed"
    echo ""
    echo "Configuration: $CLAUDE_SETTINGS_DIR/alerter.json"
    echo "Hook settings: $CLAUDE_SETTINGS_DIR/settings.json"
    echo ""
    echo "Commands:"
    echo "  claude-alerter --test        Send a test notification"
    echo "  claude-alerter --hook-config Show hook configuration"
    echo "  claude-alerter --help        Show all options"
    echo ""
}

# Parse arguments
case "${1:-}" in
    --help|-h)
        echo "Usage: $0 [options]"
        echo ""
        echo "Options:"
        echo "  --help, -h     Show this help message"
        echo "  --uninstall    Remove claude-alerter"
        echo ""
        echo "Environment variables:"
        echo "  INSTALL_DIR    Installation directory (default: ~/.local/bin)"
        exit 0
        ;;
    --uninstall)
        print_status "Uninstalling claude-alerter..."
        rm -f "$INSTALL_DIR/claude-alerter"
        print_success "Removed binary from $INSTALL_DIR"
        print_warning "Note: Hook configuration in ~/.claude/settings.json was not removed"
        exit 0
        ;;
    *)
        main
        ;;
esac
