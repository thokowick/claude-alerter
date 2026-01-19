// Package ide provides IDE detection and launching capabilities
package ide

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// IDE represents a supported IDE
type IDE string

const (
	VSCode   IDE = "vscode"
	Cursor   IDE = "cursor"
	IntelliJ IDE = "intellij"
	GoLand   IDE = "goland"
	PyCharm  IDE = "pycharm"
	WebStorm IDE = "webstorm"
	Sublime  IDE = "sublime"
	Atom     IDE = "atom"
	Vim      IDE = "vim"
	Neovim   IDE = "neovim"
	Emacs    IDE = "emacs"
	Zed      IDE = "zed"
	Fleet    IDE = "fleet"
	Terminal IDE = "terminal"
	Unknown  IDE = "unknown"
)

// IDEInfo contains information about an IDE
type IDEInfo struct {
	Name        string   // Display name
	ID          IDE      // IDE identifier
	Commands    []string // Possible command names to launch
	URLScheme   string   // URL scheme for deep linking (e.g., "vscode://")
	MacAppNames []string // macOS app names for detection
}

// SupportedIDEs lists all supported IDEs with their configurations
var SupportedIDEs = map[IDE]IDEInfo{
	VSCode: {
		Name:        "Visual Studio Code",
		ID:          VSCode,
		Commands:    []string{"code", "code-insiders"},
		URLScheme:   "vscode://file",
		MacAppNames: []string{"Visual Studio Code", "Code"},
	},
	Cursor: {
		Name:        "Cursor",
		ID:          Cursor,
		Commands:    []string{"cursor"},
		URLScheme:   "cursor://file",
		MacAppNames: []string{"Cursor"},
	},
	IntelliJ: {
		Name:        "IntelliJ IDEA",
		ID:          IntelliJ,
		Commands:    []string{"idea", "idea64", "intellij-idea-ultimate", "intellij-idea-community"},
		URLScheme:   "idea://open?file=",
		MacAppNames: []string{"IntelliJ IDEA", "IntelliJ IDEA Ultimate", "IntelliJ IDEA CE"},
	},
	GoLand: {
		Name:        "GoLand",
		ID:          GoLand,
		Commands:    []string{"goland", "goland64"},
		URLScheme:   "goland://open?file=",
		MacAppNames: []string{"GoLand"},
	},
	PyCharm: {
		Name:        "PyCharm",
		ID:          PyCharm,
		Commands:    []string{"pycharm", "pycharm64", "charm"},
		URLScheme:   "pycharm://open?file=",
		MacAppNames: []string{"PyCharm", "PyCharm Professional", "PyCharm CE"},
	},
	WebStorm: {
		Name:        "WebStorm",
		ID:          WebStorm,
		Commands:    []string{"webstorm", "webstorm64"},
		URLScheme:   "webstorm://open?file=",
		MacAppNames: []string{"WebStorm"},
	},
	Sublime: {
		Name:        "Sublime Text",
		ID:          Sublime,
		Commands:    []string{"subl", "sublime_text"},
		URLScheme:   "subl://open?url=file://",
		MacAppNames: []string{"Sublime Text"},
	},
	Zed: {
		Name:        "Zed",
		ID:          Zed,
		Commands:    []string{"zed"},
		URLScheme:   "zed://file",
		MacAppNames: []string{"Zed"},
	},
	Fleet: {
		Name:        "Fleet",
		ID:          Fleet,
		Commands:    []string{"fleet"},
		URLScheme:   "fleet://open?file=",
		MacAppNames: []string{"Fleet"},
	},
	Vim: {
		Name:        "Vim",
		ID:          Vim,
		Commands:    []string{"vim", "gvim", "mvim"},
		URLScheme:   "",
		MacAppNames: []string{"MacVim"},
	},
	Neovim: {
		Name:        "Neovim",
		ID:          Neovim,
		Commands:    []string{"nvim", "neovide"},
		URLScheme:   "",
		MacAppNames: []string{"Neovide"},
	},
	Emacs: {
		Name:        "Emacs",
		ID:          Emacs,
		Commands:    []string{"emacs", "emacsclient"},
		URLScheme:   "",
		MacAppNames: []string{"Emacs"},
	},
}

// Detector handles IDE detection
type Detector struct {
	preferredIDE IDE
	detected     []IDE
}

// NewDetector creates a new IDE detector
func NewDetector(preferred IDE) *Detector {
	return &Detector{
		preferredIDE: preferred,
	}
}

// DetectInstalled returns a list of installed IDEs
func (d *Detector) DetectInstalled() []IDE {
	if d.detected != nil {
		return d.detected
	}

	var installed []IDE
	for id, info := range SupportedIDEs {
		if d.isInstalled(info) {
			installed = append(installed, id)
		}
	}
	d.detected = installed
	return installed
}

// isInstalled checks if an IDE is installed
func (d *Detector) isInstalled(info IDEInfo) bool {
	// Check if any of the commands exist in PATH
	for _, cmd := range info.Commands {
		if _, err := exec.LookPath(cmd); err == nil {
			return true
		}
	}

	// On macOS, also check Applications folder
	if runtime.GOOS == "darwin" {
		for _, appName := range info.MacAppNames {
			appPath := filepath.Join("/Applications", appName+".app")
			if _, err := os.Stat(appPath); err == nil {
				return true
			}
			// Also check user Applications
			home, _ := os.UserHomeDir()
			userAppPath := filepath.Join(home, "Applications", appName+".app")
			if _, err := os.Stat(userAppPath); err == nil {
				return true
			}
		}
	}

	return false
}

// GetBestIDE returns the best IDE to use (preferred if installed, otherwise first detected)
func (d *Detector) GetBestIDE() IDE {
	installed := d.DetectInstalled()

	// If preferred IDE is set and installed, use it
	if d.preferredIDE != "" && d.preferredIDE != Unknown {
		for _, ide := range installed {
			if ide == d.preferredIDE {
				return ide
			}
		}
	}

	// Prefer VS Code or Cursor as defaults
	preferredOrder := []IDE{VSCode, Cursor, Zed, Sublime, IntelliJ, GoLand, PyCharm, WebStorm}
	for _, pref := range preferredOrder {
		for _, ide := range installed {
			if ide == pref {
				return ide
			}
		}
	}

	// Return first installed, or Unknown
	if len(installed) > 0 {
		return installed[0]
	}
	return Unknown
}

// Launcher handles opening projects in IDEs
type Launcher struct {
	detector *Detector
}

// NewLauncher creates a new IDE launcher
func NewLauncher(preferredIDE IDE) *Launcher {
	return &Launcher{
		detector: NewDetector(preferredIDE),
	}
}

// OpenProject opens a project directory in the appropriate IDE
func (l *Launcher) OpenProject(projectDir string) error {
	ide := l.detector.GetBestIDE()
	if ide == Unknown {
		return fmt.Errorf("no supported IDE found")
	}
	return l.OpenProjectInIDE(projectDir, ide)
}

// OpenProjectInIDE opens a project in a specific IDE
func (l *Launcher) OpenProjectInIDE(projectDir string, ide IDE) error {
	info, ok := SupportedIDEs[ide]
	if !ok {
		return fmt.Errorf("unknown IDE: %s", ide)
	}

	// First try URL scheme (works best for click-to-open on macOS)
	if info.URLScheme != "" && runtime.GOOS == "darwin" {
		url := l.buildURL(info, projectDir)
		if err := exec.Command("open", url).Run(); err == nil {
			return nil
		}
	}

	// Fall back to command line
	for _, cmd := range info.Commands {
		if path, err := exec.LookPath(cmd); err == nil {
			return exec.Command(path, projectDir).Start()
		}
	}

	// On macOS, try opening the app directly
	if runtime.GOOS == "darwin" {
		for _, appName := range info.MacAppNames {
			appPath := filepath.Join("/Applications", appName+".app")
			if _, err := os.Stat(appPath); err == nil {
				return exec.Command("open", "-a", appName, projectDir).Start()
			}
		}
	}

	return fmt.Errorf("could not launch %s", info.Name)
}

// buildURL constructs a URL for deep linking
func (l *Launcher) buildURL(info IDEInfo, projectDir string) string {
	switch info.ID {
	case VSCode, Cursor, Zed:
		return fmt.Sprintf("%s%s", info.URLScheme, projectDir)
	case IntelliJ, GoLand, PyCharm, WebStorm, Fleet:
		return fmt.Sprintf("%s%s", info.URLScheme, projectDir)
	case Sublime:
		return fmt.Sprintf("%s%s", info.URLScheme, projectDir)
	default:
		return projectDir
	}
}

// GetOpenCommand returns the command to open a project (for use in notifications)
func (l *Launcher) GetOpenCommand(projectDir string) (string, []string) {
	ide := l.detector.GetBestIDE()
	if ide == Unknown {
		// Fall back to system file manager
		switch runtime.GOOS {
		case "darwin":
			return "open", []string{projectDir}
		case "linux":
			return "xdg-open", []string{projectDir}
		case "windows":
			return "explorer", []string{projectDir}
		}
		return "", nil
	}

	info := SupportedIDEs[ide]

	// On macOS, prefer URL scheme for better integration
	if runtime.GOOS == "darwin" && info.URLScheme != "" {
		url := l.buildURL(info, projectDir)
		return "open", []string{url}
	}

	// Find available command
	for _, cmd := range info.Commands {
		if _, err := exec.LookPath(cmd); err == nil {
			return cmd, []string{projectDir}
		}
	}

	// On macOS, use open -a
	if runtime.GOOS == "darwin" {
		for _, appName := range info.MacAppNames {
			appPath := filepath.Join("/Applications", appName+".app")
			if _, err := os.Stat(appPath); err == nil {
				return "open", []string{"-a", appName, projectDir}
			}
		}
	}

	return "", nil
}

// ParseIDE parses an IDE name string into an IDE type
func ParseIDE(name string) IDE {
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "vscode", "code", "vs code", "visual studio code":
		return VSCode
	case "cursor":
		return Cursor
	case "intellij", "idea", "intellij idea":
		return IntelliJ
	case "goland":
		return GoLand
	case "pycharm":
		return PyCharm
	case "webstorm":
		return WebStorm
	case "sublime", "subl", "sublime text":
		return Sublime
	case "zed":
		return Zed
	case "fleet":
		return Fleet
	case "vim", "gvim":
		return Vim
	case "nvim", "neovim", "neovide":
		return Neovim
	case "emacs":
		return Emacs
	case "terminal", "term":
		return Terminal
	default:
		return Unknown
	}
}

// ListInstalled returns a formatted string of installed IDEs
func ListInstalled() string {
	detector := NewDetector("")
	installed := detector.DetectInstalled()
	if len(installed) == 0 {
		return "No supported IDEs detected"
	}

	var names []string
	for _, ide := range installed {
		if info, ok := SupportedIDEs[ide]; ok {
			names = append(names, info.Name)
		}
	}
	return strings.Join(names, ", ")
}
