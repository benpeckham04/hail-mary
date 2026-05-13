# Hail Mary

Local HTTPS proxy/blocker that runs with privileged firewall rules.

## Build

```bash
go build -o hail-mary-linux .
GOOS=darwin GOARCH=arm64 go build -o hail-mary-macos-arm64 .
GOOS=darwin GOARCH=amd64 go build -o hail-mary-macos-amd64 .
```

For Apple Silicon, building directly on the Mac is simplest:

```bash
go build -o hail-mary-macos .
```

If you cross-compile `darwin/arm64` from Linux, use a newer Go toolchain.

## Install As A Background Service

The binary is self-installing. Run the OS-specific binary with `sudo`; it
copies itself to `/usr/local/sbin/hail-mary`, writes the service definition,
starts the service, and exits.

Linux:

```bash
sudo ./hail-mary-linux
sudo /usr/local/sbin/hail-mary status
```

The Linux service is installed at `/etc/systemd/system/hail-mary.service`,
runs `/usr/local/sbin/hail-mary` as root, and uses `Restart=always` so it
restarts if the process is killed or crashes.

macOS:

```bash
sudo ./hail-mary-macos-arm64
sudo /usr/local/sbin/hail-mary status
```

The macOS LaunchDaemon is installed at
`/Library/LaunchDaemons/com.hailmary.proxy.plist`, runs
`/usr/local/sbin/hail-mary` as root, and uses `KeepAlive` so launchd relaunches
it if the process exits.

## Test Relaunch

Linux:

```bash
pidof hail-mary
sudo kill -9 "$(pidof hail-mary)"
sleep 3
pidof hail-mary
```

macOS:

```bash
pgrep hail-mary
sudo kill -9 "$(pgrep hail-mary | head -n 1)"
sleep 3
pgrep hail-mary
```

## Uninstall

Linux:

```bash
sudo /usr/local/sbin/hail-mary uninstall
```

macOS:

```bash
sudo /usr/local/sbin/hail-mary uninstall
```

## Direct Foreground Run

For debugging without installing the service:

```bash
sudo ./hail-mary-linux daemon
```
