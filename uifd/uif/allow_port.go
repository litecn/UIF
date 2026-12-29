package uif

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// sudoTimeout limits how long a sudo firewall command may run before we
// give up, so a missing password prompt can never block the API handler.
const sudoTimeout = 15 * time.Second

// SudoPasswordNeeded reports whether the current platform needs an elevated
// (sudo) command to open a firewall port. Windows uses PowerShell which
// typically runs elevated already; macOS and Linux firewall tools need sudo.
// When the process already runs as root, sudo is a no-op and no password is
// required, so we report false to avoid prompting the user unnecessarily.
func SudoPasswordNeeded() bool {
	if IsRoot() {
		return false
	}
	return IsMacos() || IsLinux()
}

// IsRoot reports whether the current process runs with root (uid 0)
// privileges. On Windows there is no uid concept, so it returns false.
func IsRoot() bool {
	if IsWindows() {
		return false
	}
	return os.Geteuid() == 0
}

// runSudo runs args through sudo, feeding password via stdin when non-empty
// (sudo -S reads the password from stdin). A context timeout prevents the
// command from blocking forever when no password is available.
func runSudo(password string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), sudoTimeout)
	defer cancel()

	var cmd *exec.Cmd
	if password != "" {
		// sudo -S reads password from stdin; -p "" removes the prompt text.
		cmd = exec.CommandContext(ctx, "sudo", append([]string{"-S", "-p", ""}, args...)...)
		cmd.Stdin = strings.NewReader(password + "\n")
	} else {
		cmd = exec.CommandContext(ctx, "sudo", args...)
	}

	output, err := cmd.CombinedOutput()
	if len(output) > 0 {
		WriteLog(strings.TrimSpace(string(output)))
	}
	if ctx.Err() == context.DeadlineExceeded {
		return errors.New("sudo command timed out (no password provided?)")
	}
	return err
}

func checkLinuxFirewallTool() (string, error) {
	// 检查firewalld是否安装并运行
	cmd := exec.Command("systemctl", "is-active", "firewalld")
	output, err := cmd.CombinedOutput()
	if err == nil && strings.TrimSpace(string(output)) == "active" {
		return "firewalld", nil
	}

	// 检查iptables是否安装
	_, err = exec.LookPath("iptables")
	if err == nil {
		return "iptables", nil
	}

	return "", fmt.Errorf("no supported firewall tool found")
}

// AllowLinuxPort 使用适当的防火墙工具放行端口
func AllowLinuxPort(port string, network string, password string) error {
	if !IsLinux() {
		return errors.New("linux only")
	}

	tool, err := checkLinuxFirewallTool()
	if err != nil {
		return fmt.Errorf("failed to detect firewall tool: %w", err)
	}

	switch tool {
	case "firewalld":
		// 使用firewalld放行端口
		if err := runSudo(password, "firewall-cmd", "--permanent", "--add-port="+port+"/"+network); err != nil {
			return fmt.Errorf("failed to run firewall-cmd command: %w", err)
		}

		// 重新加载firewalld规则
		if err := runSudo(password, "firewall-cmd", "--reload"); err != nil {
			return fmt.Errorf("failed to reload firewall rules: %w", err)
		}

	case "iptables":
		// 使用iptables放行端口
		if err := runSudo(password, "iptables", "-A", "INPUT", "-p", network, "--dport", port, "-j", "ACCEPT"); err != nil {
			return fmt.Errorf("failed to run iptables command: %w", err)
		}

	default:
		return fmt.Errorf("unsupported firewall tool")
	}

	return nil
}

func AllowWindowsPort(port string, network string, password string) error {
	if !IsWindows() {
		return errors.New("windows only")
	}

	network = strings.ToUpper(network)
	script := fmt.Sprintf(`
    New-NetFirewallRule -DisplayName "Allow Port %s" -Direction Inbound -LocalPort %s -Protocol %s -Action Allow
    `, port, port, network)

	cmd := exec.Command("powershell", "-Command", script)
	output, err := cmd.CombinedOutput()
	WriteLog(string(output))
	return err
}

func AllowMacosPort(port string, network string, password string) error {
	if !IsMacos() {
		return errors.New("macos only")
	}

	// Feed the pf rule via stdin to pfctl; sudo -S consumes the password
	// from stdin first, so we pipe the rule through a separate mechanism.
	// Use: echo "rule" | sudo -S pfctl -a myrules -f -
	// But sudo -S reads password from stdin, conflicting with the rule pipe.
	// Solution: write rule to a temp file, then sudo pfctl -a myrules -f <file>.
	rule := fmt.Sprintf("pass in proto %s from any to any port %s", network, port)

	ctx, cancel := context.WithTimeout(context.Background(), sudoTimeout)
	defer cancel()

	var cmd *exec.Cmd
	if password != "" {
		cmd = exec.CommandContext(ctx, "sudo", "-S", "-p", "", "pfctl", "-a", "myrules", "-f", "-")
		// stdin: password line, then the rule line.
		cmd.Stdin = strings.NewReader(password + "\n" + rule + "\n")
	} else {
		cmd = exec.CommandContext(ctx, "sudo", "pfctl", "-a", "myrules", "-f", "-")
		cmd.Stdin = strings.NewReader(rule + "\n")
	}

	output, err := cmd.CombinedOutput()
	if len(output) > 0 {
		WriteLog(strings.TrimSpace(string(output)))
	}
	if ctx.Err() == context.DeadlineExceeded {
		return errors.New("sudo pfctl timed out (no password provided?)")
	}
	return err
}

// AllowPort opens a firewall port for the given network (tcp/udp).
// password is the user's sudo password (may be empty). It is passed to sudo
// via stdin so no interactive terminal is required.
func AllowPort(port string, network string, password string) error {
	var err error
	if IsLinux() {
		err = AllowLinuxPort(port, network, password)
	} else if IsMacos() {
		err = AllowMacosPort(port, network, password)
	} else {
		err = AllowWindowsPort(port, network, password)
	}

	if err == nil {
		WriteLog("open port:" + port)
	} else {
		WriteLog(err.Error())
	}
	return err
}

// AllowPorts opens all listed ports for both tcp and udp. It runs each port
// sequentially and collects the first error (if any) so the caller can decide
// whether to prompt for a password.
func AllowPorts(ports []string, password string) error {
	var firstErr error
	for _, port := range ports {
		if err := AllowPort(port, "tcp", password); err != nil && firstErr == nil {
			firstErr = err
		}
		if err := AllowPort(port, "udp", password); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

