package main

import (
	"fmt"
	"os"
	"os/exec"
)

const macOSPlistPath = "/Library/LaunchDaemons/com.hailmary.proxy.plist"

const macOSLaunchDaemonPlist = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
  "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>com.hailmary.proxy</string>

  <key>ProgramArguments</key>
  <array>
    <string>/usr/local/sbin/hail-mary</string>
    <string>daemon</string>
  </array>

  <key>RunAtLoad</key>
  <true/>

  <key>KeepAlive</key>
  <true/>

  <key>StandardOutPath</key>
  <string>/var/log/hail-mary.log</string>

  <key>StandardErrorPath</key>
  <string>/var/log/hail-mary.err</string>
</dict>
</plist>
`

func installService() error {
	if err := copySelfTo(installedBinaryPath); err != nil {
		return err
	}
	if err := os.WriteFile(macOSPlistPath, []byte(macOSLaunchDaemonPlist), 0644); err != nil {
		return err
	}
	if err := os.Chown(macOSPlistPath, 0, 0); err != nil {
		return err
	}

	runCommand("launchctl", "bootout", "system", macOSPlistPath)
	if err := runCommand("launchctl", "bootstrap", "system", macOSPlistPath); err != nil {
		return err
	}
	if err := runCommand("launchctl", "enable", "system/com.hailmary.proxy"); err != nil {
		return err
	}
	if err := runCommand("launchctl", "kickstart", "-k", "system/com.hailmary.proxy"); err != nil {
		return err
	}

	fmt.Println("Installed and started com.hailmary.proxy")
	fmt.Println("Check status with: sudo /usr/local/sbin/hail-mary status")
	return nil
}

func uninstallService() error {
	runCommand("launchctl", "bootout", "system", macOSPlistPath)
	if err := os.Remove(macOSPlistPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Remove(installedBinaryPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func serviceStatus() error {
	return runCommand("launchctl", "print", "system/com.hailmary.proxy")
}

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}
