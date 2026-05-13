package main

import (
	"fmt"
	"os"
	"os/exec"
)

const linuxServicePath = "/etc/systemd/system/hail-mary.service"

const linuxServiceUnit = `[Unit]
Description=Hail Mary HTTPS blocker
After=network-online.target
Wants=network-online.target
StartLimitIntervalSec=0

[Service]
Type=simple
User=root
Group=root
ExecStart=/usr/local/sbin/hail-mary daemon
Restart=always
RestartSec=2s
KillSignal=SIGTERM
TimeoutStopSec=10s

[Install]
WantedBy=multi-user.target
`

func installService() error {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return fmt.Errorf("systemctl is required: %w", err)
	}

	if err := copySelfTo(installedBinaryPath); err != nil {
		return err
	}
	if err := os.WriteFile(linuxServicePath, []byte(linuxServiceUnit), 0644); err != nil {
		return err
	}
	if err := os.Chown(linuxServicePath, 0, 0); err != nil {
		return err
	}

	if err := runCommand("systemctl", "daemon-reload"); err != nil {
		return err
	}
	if err := runCommand("systemctl", "enable", "hail-mary.service"); err != nil {
		return err
	}
	if err := runCommand("systemctl", "restart", "hail-mary.service"); err != nil {
		return err
	}

	fmt.Println("Installed and started hail-mary.service")
	fmt.Println("Check status with: sudo /usr/local/sbin/hail-mary status")
	return nil
}

func uninstallService() error {
	runCommand("systemctl", "disable", "--now", "hail-mary.service")
	if err := os.Remove(linuxServicePath); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Remove(installedBinaryPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return runCommand("systemctl", "daemon-reload")
}

func serviceStatus() error {
	return runCommand("systemctl", "status", "hail-mary.service")
}

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}
