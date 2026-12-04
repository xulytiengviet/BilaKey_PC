package harness

import (
	"context"
	"reflect"
	"testing"
)

func TestDockerLifecycle(t *testing.T) {
	for _, tc := range []struct {
		found, owner string
		ok           bool
		command      string
	}{{"", "", true, "run"}, {container, "harness", true, "start"}, {container, "someone-else", false, "inspect"}} {
		var calls [][]string
		err := start(context.Background(), func(ctx context.Context, args ...string) (string, error) {
			calls = append(calls, args)
			switch args[0] {
			case "container":
				return tc.found, nil
			case "inspect":
				return tc.owner, nil
			}
			return "", nil
		})
		last := calls[len(calls)-1]
		if (err == nil) != tc.ok || last[0] != tc.command {
			t.Fatal(calls, err)
		}
		if last[0] == "run" && !reflect.DeepEqual(last[len(last)-5:], []string{"-p", "127.0.0.1:3000:3000", "--mount", "type=volume,src=bilakey-harness-data,dst=/data", "harness/harness"}) {
			t.Fatal(last)
		}
	}
}
func TestAddress(t *testing.T) {
	for _, s := range []string{"file:///C:/test", "javascript:foo", "https://u:p@example.org"} {
		if _, err := Address(s); err == nil {
			t.Fatal(s)
		}
	}
	if got, err := Address(LocalURL); got != LocalURL || err != nil {
		t.Fatal(got, err)
	}
}
