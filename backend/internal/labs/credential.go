package labs

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

const TTYDCredentialUser = "mindforge"

const ttydCredentialFile = "/home/labuser/.mf-ttyd-cred"

const CredentialWriteTimeoutSeconds = 10

const containerCredentialDomain = "mindforge/container-credential/v1:"

func DeriveContainerCredential(secret, sessionID string) string {
	mac := hmac.New(sha256.New, []byte(secret))

	mac.Write([]byte(containerCredentialDomain + sessionID))
	return hex.EncodeToString(mac.Sum(nil))
}

func writeTTYDCredential(ctx context.Context, rt ContainerRuntime, containerID, sessionID, jwtSecret string) error {
	credential := TTYDCredentialUser + ":" + DeriveContainerCredential(jwtSecret, sessionID)
	script := fmt.Sprintf(`umask 077 && cat > %s`, ttydCredentialFile)
	_, stderr, exitCode, err := rt.ExecStdin(ctx, containerID, script, []byte(credential), CredentialWriteTimeoutSeconds)
	if err != nil {
		return fmt.Errorf("labs.writeTTYDCredential: exec: %w", err)
	}
	if exitCode != 0 {
		return fmt.Errorf("labs.writeTTYDCredential: write exited %d: %s", exitCode, stderr)
	}
	return nil
}

const ideCredentialFile = "/home/labuser/.mf-ide-cred"

const ideCredentialDomain = "mindforge/container-credential/ide/v1:"

func DeriveIDECredential(secret, sessionID string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ideCredentialDomain + sessionID))
	return hex.EncodeToString(mac.Sum(nil))
}

func writeIDECredential(ctx context.Context, rt ContainerRuntime, containerID, sessionID, jwtSecret string) error {
	script := fmt.Sprintf(`umask 077 && cat > %s`, ideCredentialFile)
	_, stderr, exitCode, err := rt.ExecStdin(ctx, containerID, script, []byte(DeriveIDECredential(jwtSecret, sessionID)), CredentialWriteTimeoutSeconds)
	if err != nil {
		return fmt.Errorf("labs.writeIDECredential: exec: %w", err)
	}
	if exitCode != 0 {
		return fmt.Errorf("labs.writeIDECredential: write exited %d: %s", exitCode, stderr)
	}
	return nil
}

func writeContainerCredentials(ctx context.Context, rt ContainerRuntime, containerID, sessionID, jwtSecret string) error {
	if err := writeTTYDCredential(ctx, rt, containerID, sessionID, jwtSecret); err != nil {
		return fmt.Errorf("labs.writeContainerCredentials: %w", err)
	}
	return writeIDECredential(ctx, rt, containerID, sessionID, jwtSecret)
}
