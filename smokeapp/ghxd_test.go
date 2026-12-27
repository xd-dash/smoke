package smokeapp

import "testing"

func TestParseGHXDEnvironmentDefault(t *testing.T) {
	name, rest, err := parseGHXDEnvironment([]string{"device", "client"})
	if err != nil {
		t.Fatal(err)
	}
	if name != "ghxd" {
		t.Fatalf("name = %q, want ghxd", name)
	}
	if len(rest) != 2 || rest[0] != "device" || rest[1] != "client" {
		t.Fatalf("rest = %q", rest)
	}
}

func TestParseGHXDEnvironmentExplicit(t *testing.T) {
	name, rest, err := parseGHXDEnvironment([]string{"--env", "operator", "refresh", "client", "token"})
	if err != nil {
		t.Fatal(err)
	}
	if name != "operator" {
		t.Fatalf("name = %q, want operator", name)
	}
	if len(rest) != 3 || rest[0] != "refresh" {
		t.Fatalf("rest = %q", rest)
	}
}

func TestParseGHXDEnvironmentRequiresName(t *testing.T) {
	if _, _, err := parseGHXDEnvironment([]string{"--env"}); err == nil {
		t.Fatal("expected missing environment error")
	}
}

func TestGHXDRefreshToolArgsUsesDeviceFlowShape(t *testing.T) {
	got, err := ghxdRefreshToolArgs([]string{"refresh", "client-id", "refresh-token"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"github-device-auth", "refresh", "client-id", "refresh-token"}
	if len(got) != len(want) {
		t.Fatalf("args = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("args[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestGHXDRefreshToolArgsRejectsClientSecret(t *testing.T) {
	if _, err := ghxdRefreshToolArgs([]string{"refresh", "client-id", "refresh-token", "unexpected-secret"}); err == nil {
		t.Fatal("expected client secret to be rejected for device-flow refresh")
	}
}
