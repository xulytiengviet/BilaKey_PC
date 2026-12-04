// Package harness launches the upstream SCM service with a persistent user
// volume. Publishing only on loopback also permits a separate shared service.
package harness

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
)

const LocalURL = "http://127.0.0.1:3000"
const container = "bilakey-harness"
const label = "io.bilakey.service=harness"

func Address(raw string) (string, error) {
	u, err := url.ParseRequestURI(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Fragment != "" {
		return "", errors.New("Nhập URL HTTP hoặc HTTPS của Harness.")
	}
	return u.String(), nil
}

type runner func(context.Context, ...string) (string, error)

func Start(ctx context.Context) error {
	path, err := exec.LookPath("docker")
	if err != nil {
		return errors.New("Cần Docker Desktop ở chế độ Linux containers để chạy Harness cục bộ.")
	}
	run := func(ctx context.Context, args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, path, args...)
		hideConsole(cmd)
		out, err := cmd.CombinedOutput()
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if err != nil {
			msg := strings.TrimSpace(string(out))
			if len(msg) > 900 {
				msg = msg[len(msg)-900:]
			}
			return "", fmt.Errorf("Docker: %w. %s", err, msg)
		}
		return strings.TrimSpace(string(out)), nil
	}
	return start(ctx, run)
}
func start(ctx context.Context, run runner) error {
	found, err := run(ctx, "container", "ls", "-a", "--filter", "name=^/"+container+"$", "--format", "{{.Names}}")
	if err != nil {
		return err
	}
	if found != "" {
		owner, err := run(ctx, "inspect", "--format", `{{index .Config.Labels "io.bilakey.service"}}`, container)
		if err != nil {
			return err
		}
		if owner != "harness" {
			return errors.New("Tên bilakey-harness đang thuộc container khác. Dùng URL ở Cấu hình để mở dịch vụ có sẵn.")
		}
		_, err = run(ctx, "start", container)
		return err
	}
	_, err = run(ctx, "run", "-d", "--name", container, "--label", label, "-p", "127.0.0.1:3000:3000", "--mount", "type=volume,src=bilakey-harness-data,dst=/data", "harness/harness")
	return err
}
