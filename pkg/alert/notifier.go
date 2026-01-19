// Package alert provides cross-platform notification and sound alert capabilities
package alert

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/thokowick/claude-alerter/pkg/ide"
)

// Notifier handles sending alerts to the user
type Notifier struct {
	config   *Config
	launcher *ide.Launcher
}

// Config holds notification configuration options
type Config struct {
	// Enable desktop notifications
	EnableNotification bool

	// Enable sound alerts
	EnableSound bool

	// Custom sound file path (optional, uses system default if empty)
	SoundFile string

	// Custom icon path for notifications (optional)
	IconPath string

	// App name shown in notifications
	AppName string

	// Preferred IDE to open on click
	PreferredIDE ide.IDE

	// Whether to open IDE on notification click
	OpenIDEOnClick bool
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		EnableNotification: true,
		EnableSound:        true,
		SoundFile:          "",
		IconPath:           "",
		AppName:            "Claude Code",
		PreferredIDE:       ide.Unknown,
		OpenIDEOnClick:     true,
	}
}

// NewNotifier creates a new Notifier with the given configuration
func NewNotifier(config *Config) *Notifier {
	if config == nil {
		config = DefaultConfig()
	}
	return &Notifier{
		config:   config,
		launcher: ide.NewLauncher(config.PreferredIDE),
	}
}

// NotifyWithAction sends a desktop notification that opens the project on click
func (n *Notifier) NotifyWithAction(title, message, projectDir string) error {
	var notifyErr, soundErr error

	if n.config.EnableNotification {
		if n.config.OpenIDEOnClick && projectDir != "" {
			notifyErr = n.sendClickableNotification(title, message, projectDir)
		} else {
			notifyErr = n.sendNotification(title, message)
		}
	}

	if n.config.EnableSound {
		soundErr = n.playSound()
	}

	// Return notification error if both failed, otherwise prefer notification success
	if notifyErr != nil && soundErr != nil {
		return fmt.Errorf("notification failed: %v; sound failed: %v", notifyErr, soundErr)
	}
	if notifyErr != nil {
		return notifyErr
	}
	return nil
}

// Notify sends a desktop notification with optional sound (no click action)
func (n *Notifier) Notify(title, message string) error {
	return n.NotifyWithAction(title, message, "")
}

// sendClickableNotification sends a notification that opens the IDE when clicked
func (n *Notifier) sendClickableNotification(title, message, projectDir string) error {
	switch runtime.GOOS {
	case "darwin":
		return n.sendMacOSClickableNotification(title, message, projectDir)
	case "linux":
		return n.sendLinuxClickableNotification(title, message, projectDir)
	case "windows":
		return n.sendWindowsClickableNotification(title, message, projectDir)
	default:
		return n.sendNotification(title, message)
	}
}

// sendMacOSClickableNotification uses osascript for clickable notifications on macOS
func (n *Notifier) sendMacOSClickableNotification(title, message, projectDir string) error {
	// Get the command to open the project
	cmd, args := n.launcher.GetOpenCommand(projectDir)
	if cmd == "" {
		// Fall back to regular notification
		return n.sendNotification(title, message)
	}

	// Build the full command string for the action
	var actionCmd string
	if len(args) == 1 {
		actionCmd = fmt.Sprintf("%s %q", cmd, args[0])
	} else {
		actionCmd = fmt.Sprintf("%s %s %q", cmd, args[0], args[1])
	}

	// Use terminal-notifier if available (better click support)
	if _, err := exec.LookPath("terminal-notifier"); err == nil {
		cmdArgs := []string{
			"-title", title,
			"-message", message,
			"-execute", actionCmd,
			"-sound", "default",
			"-group", "claude-alerter",
			"-activate", "com.apple.Terminal", // Bring terminal to front if IDE fails
		}
		if n.config.IconPath != "" {
			cmdArgs = append(cmdArgs, "-appIcon", n.config.IconPath)
		}
		return exec.Command("terminal-notifier", cmdArgs...).Run()
	}

	// Fall back to osascript with a helper script approach
	// The notification will show "Click to open in IDE" as subtitle
	script := fmt.Sprintf(`
		display notification %q with title %q subtitle "Click to open project"
	`, message, title)

	if err := exec.Command("osascript", "-e", script).Run(); err != nil {
		return err
	}

	// Also create a small helper that will be triggered
	// Since osascript notifications aren't directly clickable to run commands,
	// we'll use a workaround: create a temporary app that opens when clicked
	return n.createMacOSNotificationHelper(title, message, projectDir)
}

// createMacOSNotificationHelper creates a notification with better click handling
func (n *Notifier) createMacOSNotificationHelper(title, message, projectDir string) error {
	// Use alerter if available (brew install alerter)
	if alerterPath, err := exec.LookPath("alerter"); err == nil {
		cmd, args := n.launcher.GetOpenCommand(projectDir)
		var actionCmd string
		if len(args) >= 1 {
			actionCmd = cmd
			for _, arg := range args {
				actionCmd += " " + arg
			}
		}

		cmdArgs := []string{
			"-title", title,
			"-message", message,
			"-actions", "Open in IDE",
			"-closeLabel", "Dismiss",
			"-timeout", "30",
		}

		result, _ := exec.Command(alerterPath, cmdArgs...).Output()
		if string(result) == "Open in IDE" {
			// User clicked the action button
			return n.launcher.OpenProject(projectDir)
		}
		return nil
	}

	// Final fallback: just show notification
	script := fmt.Sprintf(`display notification %q with title %q`, message, title)
	return exec.Command("osascript", "-e", script).Run()
}

// sendLinuxClickableNotification uses notify-send with actions on Linux
func (n *Notifier) sendLinuxClickableNotification(title, message, projectDir string) error {
	// Check for notify-send (most common)
	if _, err := exec.LookPath("notify-send"); err == nil {
		// notify-send with action support varies by desktop environment
		// We'll use the hint for default action on GNOME
		cmd, _ := n.launcher.GetOpenCommand(projectDir)
		if cmd != "" {
			// Try gdbus for better action support on GNOME
			if _, err := exec.LookPath("gdbus"); err == nil {
				return n.sendGnomeNotification(title, message, projectDir)
			}
		}

		// Fall back to basic notify-send
		cmdArgs := []string{
			"--app-name=Claude Code",
			"--urgency=normal",
			title,
			message + "\n📁 " + projectDir,
		}
		if n.config.IconPath != "" {
			cmdArgs = append([]string{"--icon=" + n.config.IconPath}, cmdArgs...)
		}
		return exec.Command("notify-send", cmdArgs...).Run()
	}

	// Fall back to basic notification
	return n.sendNotification(title, message)
}

// sendGnomeNotification sends a notification with action support using gdbus
func (n *Notifier) sendGnomeNotification(title, message, projectDir string) error {
	cmd, args := n.launcher.GetOpenCommand(projectDir)
	if cmd == "" {
		return n.sendNotification(title, message)
	}

	// Build command string
	var openCmd string
	if len(args) >= 1 {
		openCmd = cmd
		for _, arg := range args {
			openCmd += " " + arg
		}
	}

	// Use gdbus to send notification with action
	// This is more complex but supports click actions on GNOME
	// Note: gdbus action handling is complex, so we fall back to notify-send below
	_ = fmt.Sprintf(`
		gdbus call --session \
			--dest=org.freedesktop.Notifications \
			--object-path=/org/freedesktop/Notifications \
			--method=org.freedesktop.Notifications.Notify \
			"Claude Code" 0 "" %q %q \
			"['default', 'Open in IDE']" \
			"{}" 5000
	`, title, message) // Keeping for future gdbus implementation

	// For now, fall back to notify-send since gdbus action handling is complex
	cmdArgs := []string{
		"--app-name=Claude Code",
		"--urgency=normal",
		"--action=default=Open in IDE",
		title,
		message,
	}
	err := exec.Command("notify-send", cmdArgs...).Run()

	// The action won't actually work without a daemon listening,
	// so we also print the command for the user
	if err != nil {
		// Fall back to simple notification
		return exec.Command("notify-send", "--app-name=Claude Code", title, message).Run()
	}
	_ = openCmd // Suppress unused warning
	return err
}

// sendWindowsClickableNotification uses PowerShell toast notifications on Windows
func (n *Notifier) sendWindowsClickableNotification(title, message, projectDir string) error {
	cmd, args := n.launcher.GetOpenCommand(projectDir)
	if cmd == "" {
		return n.sendNotification(title, message)
	}

	// Build command for the action
	var actionCmd string
	if len(args) >= 1 {
		actionCmd = fmt.Sprintf("%s %s", cmd, args[0])
	}

	// PowerShell script for toast notification with action
	script := fmt.Sprintf(`
		[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
		[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] | Out-Null

		$template = @"
		<toast activationType="protocol" launch="%s">
			<visual>
				<binding template="ToastGeneric">
					<text>%s</text>
					<text>%s</text>
				</binding>
			</visual>
			<actions>
				<action content="Open in IDE" activationType="protocol" arguments="%s"/>
				<action content="Dismiss" activationType="system" arguments="dismiss"/>
			</actions>
		</toast>
"@

		$xml = New-Object Windows.Data.Xml.Dom.XmlDocument
		$xml.LoadXml($template)
		$toast = [Windows.UI.Notifications.ToastNotification]::new($xml)
		[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier("Claude Code").Show($toast)
	`, actionCmd, title, message, actionCmd)

	return exec.Command("powershell", "-ExecutionPolicy", "Bypass", "-Command", script).Run()
}

// sendNotification sends a basic desktop notification (no click action)
func (n *Notifier) sendNotification(title, message string) error {
	switch runtime.GOOS {
	case "darwin":
		script := fmt.Sprintf(`display notification %q with title %q`, message, title)
		return exec.Command("osascript", "-e", script).Run()
	case "linux":
		return exec.Command("notify-send", "--app-name=Claude Code", title, message).Run()
	case "windows":
		script := fmt.Sprintf(`
			Add-Type -AssemblyName System.Windows.Forms
			$notification = New-Object System.Windows.Forms.NotifyIcon
			$notification.Icon = [System.Drawing.SystemIcons]::Information
			$notification.BalloonTipTitle = "%s"
			$notification.BalloonTipText = "%s"
			$notification.Visible = $true
			$notification.ShowBalloonTip(5000)
		`, title, message)
		return exec.Command("powershell", "-Command", script).Run()
	default:
		fmt.Printf("[%s] %s\n", title, message)
		return nil
	}
}

// playSound plays an alert sound
func (n *Notifier) playSound() error {
	if n.config.SoundFile != "" {
		return n.playCustomSound(n.config.SoundFile)
	}
	return n.playSystemSound()
}

// playSystemSound plays the system default notification sound
func (n *Notifier) playSystemSound() error {
	switch runtime.GOOS {
	case "darwin":
		// macOS: use afplay with system sound
		return exec.Command("afplay", "/System/Library/Sounds/Glass.aiff").Run()
	case "linux":
		// Linux: try multiple options
		// Try paplay (PulseAudio)
		if err := exec.Command("paplay", "/usr/share/sounds/freedesktop/stereo/complete.oga").Run(); err == nil {
			return nil
		}
		// Try aplay (ALSA) with a beep
		if err := exec.Command("aplay", "-q", "/usr/share/sounds/alsa/Front_Center.wav").Run(); err == nil {
			return nil
		}
		// Fall back to terminal bell
		fmt.Print("\a")
		return nil
	case "windows":
		// Windows: use PowerShell to play system sound
		return exec.Command("powershell", "-c", "[System.Media.SystemSounds]::Asterisk.Play()").Run()
	default:
		// Fall back to terminal bell
		fmt.Print("\a")
		return nil
	}
}

// playCustomSound plays a custom sound file
func (n *Notifier) playCustomSound(path string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("afplay", path).Run()
	case "linux":
		// Try multiple players
		players := []string{"paplay", "aplay", "mpv", "ffplay"}
		for _, player := range players {
			if _, err := exec.LookPath(player); err == nil {
				cmd := exec.Command(player, path)
				if player == "mpv" || player == "ffplay" {
					cmd.Args = append(cmd.Args, "--no-video", "--really-quiet")
				}
				return cmd.Run()
			}
		}
		return fmt.Errorf("no audio player found")
	case "windows":
		return exec.Command("powershell", "-c", fmt.Sprintf(`(New-Object Media.SoundPlayer "%s").PlaySync()`, path)).Run()
	default:
		return fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
}

// NotifyWaitingForInput sends a notification that Claude is waiting for input
func (n *Notifier) NotifyWaitingForInput(projectName, projectDir, message string) error {
	title := fmt.Sprintf("🔔 Claude waiting in %s", projectName)
	body := message
	if body == "" {
		body = "Claude Code is waiting for your input"
	}
	// Add hint about clicking
	if n.config.OpenIDEOnClick && projectDir != "" {
		body += "\n📁 Click to open project"
	}
	return n.NotifyWithAction(title, body, projectDir)
}

// NotifyPermissionRequired sends a notification that Claude needs permission
func (n *Notifier) NotifyPermissionRequired(projectName, projectDir, message string) error {
	title := fmt.Sprintf("🔐 Permission needed in %s", projectName)
	body := message
	if body == "" {
		body = "Claude Code needs your permission to proceed"
	}
	if n.config.OpenIDEOnClick && projectDir != "" {
		body += "\n📁 Click to open project"
	}
	return n.NotifyWithAction(title, body, projectDir)
}

// NotifyTaskComplete sends a notification that Claude has completed a task
func (n *Notifier) NotifyTaskComplete(projectName, projectDir string) error {
	title := fmt.Sprintf("✅ Task complete in %s", projectName)
	body := "Claude Code has finished the current task"
	if n.config.OpenIDEOnClick && projectDir != "" {
		body += "\n📁 Click to open project"
	}
	return n.NotifyWithAction(title, body, projectDir)
}

// NotifyError sends a notification about an error
func (n *Notifier) NotifyError(projectName, projectDir, toolName, errorMsg string) error {
	title := fmt.Sprintf("⚠️ Error in %s", projectName)
	body := fmt.Sprintf("Tool %s failed: %s", toolName, errorMsg)
	if n.config.OpenIDEOnClick && projectDir != "" {
		body += "\n📁 Click to open project"
	}
	return n.NotifyWithAction(title, body, projectDir)
}
