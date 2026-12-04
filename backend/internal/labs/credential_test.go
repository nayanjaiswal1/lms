package labs

import (
	"context"
	"strings"
	"testing"
)

func TestDeriveContainerCredential_KnownVector(t *testing.T) {
	const want = "fbfdd69dca7a9357827c62d6163431f1167f57b976044d6e18534e4a495de092"
	got := DeriveContainerCredential("test-lab-jwt-secret", "session-a")
	if got != want {
		t.Fatalf("DeriveContainerCredential known vector mismatch: got %q, want %q", got, want)
	}
}

type fakeExecRuntime struct {
	ContainerRuntime
	gotScript string
	gotStdin  []byte
	stdout    string
	stderr    string
	exitCode  int
	err       error
}

func (f *fakeExecRuntime) ExecStdin(ctx context.Context, containerID, script string, stdin []byte, timeoutSec int) (string, string, int, error) {
	f.gotScript = script
	f.gotStdin = stdin
	return f.stdout, f.stderr, f.exitCode, f.err
}

func TestWriteTTYDCredential_Success(t *testing.T) {
	rt := &fakeExecRuntime{exitCode: 0}
	err := writeTTYDCredential(context.Background(), rt, "container-1", "session-a", "test-lab-jwt-secret")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantCred := TTYDCredentialUser + ":" + DeriveContainerCredential("test-lab-jwt-secret", "session-a")
	if string(rt.gotStdin) != wantCred {
		t.Fatalf("stdin payload = %q, want %q", rt.gotStdin, wantCred)
	}
	if !strings.Contains(rt.gotScript, ttydCredentialFile) {
		t.Fatalf("script %q does not reference the credential file path", rt.gotScript)
	}
	if strings.Contains(rt.gotScript, wantCred) {
		t.Fatal("the credential must never be embedded directly in the exec'd script")
	}
}

func TestWriteTTYDCredential_NonZeroExit(t *testing.T) {
	rt := &fakeExecRuntime{exitCode: 1, stderr: "permission denied"}
	err := writeTTYDCredential(context.Background(), rt, "container-1", "session-a", "secret")
	if err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("expected error surfacing stderr, got %v", err)
	}
}
