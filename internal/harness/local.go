// Package harness launches the upstream SCM service with a persistent user
// volume. Publishing only on loopback also permits a separate shared service.
package harness

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

const LocalURL = "http://127.0.0.1:3000"

// Pinned multi-architecture manifest of the upstream Harness Open Source image.
const image = "harness/harness@sha256:c1bd76817ad7d2e7d78827653a54c55d4aec87c2777a586ebbad1ed01fc9e83f"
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
	_, err = run(ctx, "run", "-d", "--name", container, "--label", label, "-p", "127.0.0.1:3000:3000", "--mount", "type=volume,src=bilakey-harness-data,dst=/data", image)
	return err
}

// WaitReady waits for the HTTP service, which initializes after Docker starts
// the container. The desktop opens a browser only once this check succeeds.
func WaitReady(ctx context.Context) error {
	client := &http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, LocalURL, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 400 {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("Chưa kết nối được Harness tại %s: %w", LocalURL, ctx.Err())
		case <-ticker.C:
		}
	}
}
