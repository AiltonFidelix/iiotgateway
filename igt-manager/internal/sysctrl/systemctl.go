package sysctrl

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type UnitStatus struct {
	ActiveState string
	SubState    string
}

type SystemCtl struct {
}

func (s *SystemCtl) Start(ctx context.Context, unit string) error {
	return s.exec(ctx, "start", unit)
}

func (s *SystemCtl) Stop(ctx context.Context, unit string) error {
	return s.exec(ctx, "stop", unit)
}

func (s *SystemCtl) Restart(ctx context.Context, unit string) error {
	return s.exec(ctx, "restart", unit)
}

func (s *SystemCtl) IsRunning(ctx context.Context, unit string) (bool, error) {

	status, err := s.status(ctx, unit)

	if err != nil {
		return false, err
	}

	isRunning := status.ActiveState == "active" && status.SubState == "running"

	return isRunning, err
}

func (s *SystemCtl) status(ctx context.Context, unit string) (UnitStatus, error) {

	cmd := exec.CommandContext(ctx, "systemctl", "show", unit, "--property=ActiveState,SubState")

	out, err := cmd.Output()

	if err != nil {
		return UnitStatus{}, fmt.Errorf("systemctl show %s failed: %w", unit, err)
	}

	var status UnitStatus

	for part := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {

		k, v, ok := strings.Cut(part, "=")

		if !ok {
			continue
		}

		switch k {
		case "ActiveState":
			status.ActiveState = v
		case "SubState":
			status.SubState = v
		}
	}

	return status, nil
}

func (s *SystemCtl) exec(ctx context.Context, param string, unit string) error {

	cmd := exec.CommandContext(ctx, "systemctl", param, unit)

	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, out)
	}

	return nil
}
