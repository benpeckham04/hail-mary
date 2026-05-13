package main

import (
	"log"
	"os/exec"
)

// This version of setupFirewall only compiles on Linux
func setupFirewall() {
	log.Println("Configuring Linux iptables...")

	// Clear stale rules first. This keeps service-manager restarts from stacking
	// duplicate firewall entries after a hard kill.
	cleanupFirewall()

	// 1. Redirect TCP 443 to our local port 8080 (non-root only).
	// Without this, the proxy's own outbound TLS (running as root) would be redirected back to 8080.
	cmdTCP := exec.Command("iptables", "-t", "nat", "-A", "OUTPUT",
		"-p", "tcp", "--dport", "443",
		"-m", "owner", "!", "--uid-owner", "0",
		"-j", "REDIRECT", "--to-ports", "8080")
	if err := cmdTCP.Run(); err != nil {
		log.Fatalf("Failed to set TCP intercept rule: %v", err)
	}

	// 2. Block UDP/443 to prevent QUIC, forcing browsers onto TCP TLS.
	cmdUDP := exec.Command("iptables", "-A", "OUTPUT", "-p", "udp", "--dport", "443", "-j", "DROP")
	if err := cmdUDP.Run(); err != nil {
		// If the second rule fails, try to clean up the first one
		cleanupFirewall()
		log.Fatalf("Failed to set UDP DROP rule: %v", err)
	}
}

func cleanupFirewall() {
	log.Println("Removing Linux iptables rules...")

	// NAT redirect (current rule with owner match). Repeat -D until none left (duplicate rules).
	removeUntilGone := func(args ...string) {
		for {
			cmd := exec.Command(args[0], args[1:]...)
			if err := cmd.Run(); err != nil {
				break
			}
		}
	}
	removeUntilGone("iptables", "-t", "nat", "-D", "OUTPUT",
		"-p", "tcp", "--dport", "443",
		"-m", "owner", "!", "--uid-owner", "0",
		"-j", "REDIRECT", "--to-ports", "8080")
	// Older installs without owner match — same symptom (HTTPS stuck to dead proxy).
	removeUntilGone("iptables", "-t", "nat", "-D", "OUTPUT",
		"-p", "tcp", "--dport", "443",
		"-j", "REDIRECT", "--to-ports", "8080")

	// Remove UDP/443 DROP rule installed by setupFirewall.
	removeUntilGone("iptables", "-D", "OUTPUT",
		"-p", "udp", "--dport", "443",
		"-j", "DROP")
	// Also remove any legacy NFQUEUE rule in case it was left from an older run.
	removeUntilGone("iptables", "-D", "OUTPUT",
		"-p", "udp", "--dport", "443",
		"-j", "NFQUEUE", "--queue-num", "0")
}
