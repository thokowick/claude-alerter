// Claude Alerter - Desktop notifications when Claude Code needs your attention
//
// This tool integrates with Claude Code's hooks system to send desktop notifications
// when Claude is waiting for input, needs permission, or completes a task.
//
// Usage:
//
//	Configure in ~/.claude/settings.json or .claude/settings.json
//	The hook receives JSON via stdin and sends notifications accordingly
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/thokowick/claude-alerter/pkg/alert"
	"github.com/thokowick/claude-alerter/pkg/config"
	"github.com/thokowick/claude-alerter/pkg/hook"
	"github.com/thokowick/claude-alerter/pkg/ide"
)

var (
	// Version is set during build
	Version = "0.2.0"

	// Cooldown tracking
	lastAlert     time.Time
	lastAlertLock sync.Mutex
)

func main() {
	// Parse command line flags
	versionFlag := flag.Bool("version", false, "Print version and exit")
	configFlag := flag.String("config", "", "Path to config file")
	initFlag := flag.Bool("init", false, "Initialize default config file")
	testFlag := flag.Bool("test", false, "Send a test notification")
	verboseFlag := flag.Bool("verbose", false, "Enable verbose logging")
	hookConfigFlag := flag.Bool("hook-config", false, "Print Claude Code hook configuration")
	listIDEsFlag := flag.Bool("list-ides", false, "List detected IDEs")
	setIDEFlag := flag.String("set-ide", "", "Set preferred IDE (e.g., vscode, cursor, goland)")
	openFlag := flag.String("open", "", "Open a project directory in the preferred IDE")

	flag.Parse()

	if *versionFlag {
		fmt.Printf("claude-alerter v%s\n", Version)
		os.Exit(0)
	}

	if *hookConfigFlag {
		printHookConfig()
		os.Exit(0)
	}

	if *listIDEsFlag {
		listInstalledIDEs()
		os.Exit(0)
	}

	// Load configuration
	var cfg *config.Config
	var err error

	if *configFlag != "" {
		cfg, err = config.LoadFromFile(*configFlag)
	} else {
		cfg, err = config.Load()
	}

	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if *verboseFlag {
		cfg.Verbose = true
	}

	if *initFlag {
		initConfig(cfg)
		os.Exit(0)
	}

	if *setIDEFlag != "" {
		setPreferredIDE(cfg, *setIDEFlag)
		os.Exit(0)
	}

	if *openFlag != "" {
		openProject(cfg, *openFlag)
		os.Exit(0)
	}

	if *testFlag {
		testNotification(cfg)
		os.Exit(0)
	}

	// Main hook processing mode
	if err := processHook(cfg); err != nil {
		if cfg.Verbose {
			log.Printf("Error: %v", err)
		}
		os.Exit(1)
	}
}

func processHook(cfg *config.Config) error {
	// Parse the hook event from stdin
	event, err := hook.ParseFromStdin()
	if err != nil {
		return fmt.Errorf("failed to parse hook event: %w", err)
	}

	if cfg.Verbose {
		log.Printf("Received event: %s (project: %s, dir: %s)",
			event.HookEventName, event.ProjectName(), event.ProjectDir())
	}

	// Check if we should alert for this project
	if !cfg.ShouldAlertForProject(event.ProjectName()) {
		if cfg.Verbose {
			log.Printf("Ignoring project: %s", event.ProjectName())
		}
		return nil
	}

	// Check cooldown
	if !checkCooldown(cfg.CooldownSeconds) {
		if cfg.Verbose {
			log.Printf("Skipping alert due to cooldown")
		}
		return nil
	}

	// Create notifier with IDE support
	notifier := alert.NewNotifier(&alert.Config{
		EnableNotification: cfg.EnableNotification,
		EnableSound:        cfg.EnableSound,
		SoundFile:          cfg.SoundFile,
		IconPath:           cfg.IconPath,
		AppName:            "Claude Code",
		PreferredIDE:       cfg.GetPreferredIDE(),
		OpenIDEOnClick:     cfg.OpenIDEOnClick,
	})

	// Handle different event types
	switch event.HookEventName {
	case hook.EventNotification:
		return handleNotification(event, cfg, notifier)
	case hook.EventStop:
		if cfg.AlertOnStop {
			return notifier.NotifyTaskComplete(event.ProjectName(), event.ProjectDir())
		}
	case hook.EventPostToolUseFailure:
		if cfg.AlertOnError {
			return notifier.NotifyError(
				event.ProjectName(),
				event.ProjectDir(),
				event.ToolName,
				event.Error,
			)
		}
	}

	return nil
}

func handleNotification(event *hook.Event, cfg *config.Config, notifier *alert.Notifier) error {
	// Handle idle prompt (waiting for input)
	if event.IsIdlePrompt() && cfg.AlertOnIdle {
		return notifier.NotifyWaitingForInput(
			event.ProjectName(),
			event.ProjectDir(),
			event.Message,
		)
	}

	// Handle permission prompt
	if event.IsPermissionPrompt() && cfg.AlertOnPermission {
		return notifier.NotifyPermissionRequired(
			event.ProjectName(),
			event.ProjectDir(),
			event.Message,
		)
	}

	return nil
}

func checkCooldown(seconds int) bool {
	if seconds <= 0 {
		return true
	}

	lastAlertLock.Lock()
	defer lastAlertLock.Unlock()

	now := time.Now()
	if now.Sub(lastAlert) < time.Duration(seconds)*time.Second {
		return false
	}

	lastAlert = now
	return true
}

func initConfig(cfg *config.Config) {
	// Check if we're in a project directory
	projectDir := os.Getenv("CLAUDE_PROJECT_DIR")
	if projectDir == "" {
		// Try current directory
		cwd, _ := os.Getwd()
		if _, err := os.Stat(filepath.Join(cwd, ".claude")); err == nil {
			projectDir = cwd
		}
	}

	var err error
	if projectDir != "" {
		err = cfg.SaveToProject(projectDir)
		if err == nil {
			fmt.Printf("Created config file: %s/.claude/alerter.json\n", projectDir)
		}
	} else {
		err = cfg.Save()
		if err == nil {
			home, _ := os.UserHomeDir()
			fmt.Printf("Created config file: %s/.claude/alerter.json\n", home)
		}
	}

	if err != nil {
		log.Fatalf("Failed to create config: %v", err)
	}

	fmt.Println("\nYou can customize the config file to adjust notification behavior.")
	fmt.Println("\nDetected IDEs:", ide.ListInstalled())
	fmt.Println("\nRun 'claude-alerter --hook-config' to see the Claude Code hook configuration.")
}

func testNotification(cfg *config.Config) {
	notifier := alert.NewNotifier(&alert.Config{
		EnableNotification: cfg.EnableNotification,
		EnableSound:        cfg.EnableSound,
		SoundFile:          cfg.SoundFile,
		IconPath:           cfg.IconPath,
		AppName:            "Claude Code",
		PreferredIDE:       cfg.GetPreferredIDE(),
		OpenIDEOnClick:     cfg.OpenIDEOnClick,
	})

	projectName := "test-project"
	projectDir := "/path/to/project"

	// Use current directory if available
	if cwd, err := os.Getwd(); err == nil {
		projectDir = cwd
		projectName = filepath.Base(cwd)
	}

	// Use CLAUDE_PROJECT_DIR if set
	if dir := os.Getenv("CLAUDE_PROJECT_DIR"); dir != "" {
		projectDir = dir
		projectName = filepath.Base(dir)
	}

	fmt.Printf("Sending test notification for project: %s\n", projectName)
	fmt.Printf("Project directory: %s\n", projectDir)
	fmt.Printf("Click action: %v\n", cfg.OpenIDEOnClick)

	if cfg.PreferredIDE != "" {
		fmt.Printf("Preferred IDE: %s\n", cfg.PreferredIDE)
	} else {
		detector := ide.NewDetector("")
		best := detector.GetBestIDE()
		if best != ide.Unknown {
			info := ide.SupportedIDEs[best]
			fmt.Printf("Detected IDE: %s\n", info.Name)
		}
	}

	err := notifier.NotifyWaitingForInput(
		projectName,
		projectDir,
		"This is a test notification - click to open project!",
	)

	if err != nil {
		log.Fatalf("Test notification failed: %v", err)
	}

	fmt.Println("\n✓ Test notification sent successfully!")
	fmt.Println("  Click the notification to open the project in your IDE.")
}

func listInstalledIDEs() {
	// Load config to get preferred IDE
	cfg, _ := config.Load()
	preferredIDE := cfg.GetPreferredIDE()

	detector := ide.NewDetector(preferredIDE)
	installed := detector.DetectInstalled()

	fmt.Println("Detected IDEs:")
	fmt.Println()

	if len(installed) == 0 {
		fmt.Println("  No supported IDEs detected")
		fmt.Println()
		fmt.Println("Supported IDEs:")
		for _, info := range ide.SupportedIDEs {
			fmt.Printf("  - %s (%s)\n", info.Name, info.ID)
		}
		return
	}

	for _, id := range installed {
		info := ide.SupportedIDEs[id]
		if id == preferredIDE {
			fmt.Printf("  ✓ %s (%s) ← preferred\n", info.Name, id)
		} else {
			fmt.Printf("  ✓ %s (%s)\n", info.Name, id)
		}
	}

	// Show preferred IDE status
	if preferredIDE != ide.Unknown {
		info := ide.SupportedIDEs[preferredIDE]
		fmt.Printf("\nPreferred IDE: %s\n", info.Name)
	} else {
		best := detector.GetBestIDE()
		if best != ide.Unknown {
			info := ide.SupportedIDEs[best]
			fmt.Printf("\nDefault IDE: %s (auto-detected)\n", info.Name)
		}
	}

	fmt.Println("\nTo set a preferred IDE:")
	fmt.Println("  claude-alerter --set-ide <ide>")
	fmt.Println("\nSupported values: vscode, cursor, intellij, goland, pycharm, webstorm, sublime, zed, fleet, vim, neovim, emacs")
}

func openProject(cfg *config.Config, projectDir string) {
	launcher := ide.NewLauncher(cfg.GetPreferredIDE())

	// Expand relative paths
	if !filepath.IsAbs(projectDir) {
		cwd, err := os.Getwd()
		if err != nil {
			log.Fatalf("Failed to get current directory: %v", err)
		}
		projectDir = filepath.Join(cwd, projectDir)
	}

	fmt.Printf("Opening %s in IDE...\n", projectDir)

	if err := launcher.OpenProject(projectDir); err != nil {
		log.Fatalf("Failed to open project: %v", err)
	}

	fmt.Println("✓ Project opened")
}

func printHookConfig() {
	// Get the binary path
	execPath, err := os.Executable()
	if err != nil {
		execPath = "claude-alerter"
	}

	hookConfig := fmt.Sprintf(`{
  "hooks": {
    "Notification": [
      {
        "matcher": "idle_prompt|permission_prompt",
        "hooks": [
          {
            "type": "command",
            "command": "%s",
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
            "command": "%s",
            "timeout": 10
          }
        ]
      }
    ]
  }
}`, execPath, execPath)

	fmt.Println("Add this to your ~/.claude/settings.json or .claude/settings.json:")
	fmt.Println()
	fmt.Println(hookConfig)
	fmt.Println()
	fmt.Println("Or use the /hooks command in Claude Code to configure hooks interactively.")
}

func setPreferredIDE(cfg *config.Config, ideName string) {
	// Parse the IDE name
	parsedIDE := ide.ParseIDE(ideName)

	if parsedIDE == ide.Unknown {
		fmt.Printf("Unknown IDE: %s\n\n", ideName)
		fmt.Println("Supported IDEs:")
		printSupportedIDEs()
		os.Exit(1)
	}

	// Check if the IDE is installed
	detector := ide.NewDetector("")
	installed := detector.DetectInstalled()
	isInstalled := false
	for _, id := range installed {
		if id == parsedIDE {
			isInstalled = true
			break
		}
	}

	info := ide.SupportedIDEs[parsedIDE]

	if !isInstalled {
		fmt.Printf("Warning: %s does not appear to be installed\n", info.Name)
		fmt.Println("The IDE will still be set as preferred, but notifications may not open correctly.")
		fmt.Println()
	}

	// Update the config
	cfg.PreferredIDE = string(parsedIDE)

	// Save the config
	if err := cfg.Save(); err != nil {
		log.Fatalf("Failed to save config: %v", err)
	}

	home, _ := os.UserHomeDir()
	fmt.Printf("✓ Preferred IDE set to: %s (%s)\n", info.Name, parsedIDE)
	fmt.Printf("  Config saved to: %s/.claude/alerter.json\n", home)
	fmt.Println()
	fmt.Println("Notifications will now open projects in", info.Name)
}

func printSupportedIDEs() {
	// List supported IDEs grouped by type
	fmt.Println("  Code Editors:")
	fmt.Println("    vscode    - Visual Studio Code")
	fmt.Println("    cursor    - Cursor")
	fmt.Println("    zed       - Zed")
	fmt.Println("    sublime   - Sublime Text")
	fmt.Println()
	fmt.Println("  JetBrains IDEs:")
	fmt.Println("    intellij  - IntelliJ IDEA")
	fmt.Println("    goland    - GoLand")
	fmt.Println("    pycharm   - PyCharm")
	fmt.Println("    webstorm  - WebStorm")
	fmt.Println("    fleet     - Fleet")
	fmt.Println()
	fmt.Println("  Terminal Editors:")
	fmt.Println("    vim       - Vim")
	fmt.Println("    neovim    - Neovim")
	fmt.Println("    emacs     - Emacs")
}
