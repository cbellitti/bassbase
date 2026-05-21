package score

import (
	"fmt"
	"os/exec"
	"runtime"
)

func Open(path string) error {
	if path == "" {
		return fmt.Errorf("no score path set for this song")
	}
	var cmd string
	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
	case "linux":
		cmd = "xdg-open"
	default:
		return fmt.Errorf("opening scores is not supported on %s", runtime.GOOS)
	}
	c := exec.Command(cmd, path)
	if err := c.Start(); err != nil {
		return err
	}
	go c.Wait() //nolint:errcheck — fire-and-forget; we only care about launch errors
	return nil
}
