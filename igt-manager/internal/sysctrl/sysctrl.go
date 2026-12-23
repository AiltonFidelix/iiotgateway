package sysctrl

import (
	"errors"
	"igt-manager/internal/config"
	"os/exec"
	"time"
)

type SysCtrl struct {
}

func (s SysCtrl) Reboot() error {

	if config.IS_PRODUCTION != 1 {
		return errors.New("Cannot reboot in a development environment")
	}

	go func() {
		time.Sleep(3 * time.Second)
		_ = exec.Command("reboot").Run()
	}()

	return nil
}
