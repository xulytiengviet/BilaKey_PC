package harness

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// This opt-in check operates only on names it finds unused at the start.
func TestDockerService(t *testing.T) {
	if os.Getenv("BILAKEY_HARNESS_SMOKE") != "1" {
		t.Skip("BILAKEY_HARNESS_SMOKE=1 enables the Docker integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	docker := func(args ...string) string {
		out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("docker %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	if docker("ps", "-a", "--filter", "name=^/"+container+"$", "--format", "{{.Names}}") != "" || docker("volume", "ls", "--filter", "name=^bilakey-harness-data$", "--format", "{{.Name}}") != "" {
		t.Fatal("the test needs an unused container and volume")
	}
	t.Cleanup(func() {
		clean, done := context.WithTimeout(context.Background(), 30*time.Second)
		defer done()
		exec.CommandContext(clean, "docker", "rm", "-f", container).Run()
		exec.CommandContext(clean, "docker", "volume", "rm", "bilakey-harness-data").Run()
	})
	if err := Start(ctx); err != nil {
		t.Fatal(err)
	}
	if err := WaitReady(ctx); err != nil {
		t.Fatal(err)
	}
	id := docker("inspect", "--format", "{{.Id}}", container)
	t.Logf("HTTP ready, container %.12s", id)
	docker("stop", "--time", "5", container)
	if err := Start(ctx); err != nil {
		t.Fatal(err)
	}
	if err := WaitReady(ctx); err != nil {
		t.Fatal(err)
	}
	if docker("inspect", "--format", "{{.Id}}", container) != id {
		t.Fatal("unexpected replacement container")
	}
}
