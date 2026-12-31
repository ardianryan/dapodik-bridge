package config

import (
	"os"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	// Clean env
	os.Unsetenv("BRIDGE_PORT")
	os.Unsetenv("BRIDGE_HOST")
	os.Unsetenv("DB_HOST")

	cfg, err := LoadConfig([]string{})
	if err != nil {
		t.Fatalf("unexpected error loading default config: %v", err)
	}

	if cfg.Port != DefaultPort {
		t.Errorf("expected default port %d, got %d", DefaultPort, cfg.Port)
	}
	if cfg.Port != 4712 {
		t.Errorf("expected port 4712 as requested, got %d", cfg.Port)
	}
	if cfg.Host != "127.0.0.1" {
		t.Errorf("expected default Host 127.0.0.1, got %s", cfg.Host)
	}
	if cfg.DBHost != "127.0.0.1" {
		t.Errorf("expected default DBHost 127.0.0.1, got %s", cfg.DBHost)
	}
	if cfg.DBPort != 5432 {
		t.Errorf("expected default DBPort 5432, got %d", cfg.DBPort)
	}
}

func TestConfigFlags(t *testing.T) {
	args := []string{
		"-port=8080",
		"-host=127.0.0.1",
		"-db-host=localhost",
		"-db-port=5433",
		"-db-user=dapodik_user",
		"-db-name=dapodik_custom",
		"-api-key=secret123",
	}

	cfg, err := LoadConfig(args)
	if err != nil {
		t.Fatalf("unexpected error parsing flags: %v", err)
	}

	if cfg.Port != 8080 {
		t.Errorf("expected port 8080, got %d", cfg.Port)
	}
	if cfg.Host != "127.0.0.1" {
		t.Errorf("expected host 127.0.0.1, got %s", cfg.Host)
	}
	if cfg.DBHost != "localhost" {
		t.Errorf("expected db-host localhost, got %s", cfg.DBHost)
	}
	if cfg.DBPort != 5433 {
		t.Errorf("expected db-port 5433, got %d", cfg.DBPort)
	}
	if cfg.DBUser != "dapodik_user" {
		t.Errorf("expected db-user dapodik_user, got %s", cfg.DBUser)
	}
	if cfg.DBName != "dapodik_custom" {
		t.Errorf("expected db-name dapodik_custom, got %s", cfg.DBName)
	}
	if cfg.APIKey != "secret123" {
		t.Errorf("expected api-key secret123, got %s", cfg.APIKey)
	}
}

func TestHost0000RequiresAPIKey(t *testing.T) {
	// host 0.0.0.0 without API key should be rejected for safety
	_, err := LoadConfig([]string{"-host=0.0.0.0", "-api-key="})
	if err == nil {
		t.Errorf("expected error when host is 0.0.0.0 and api-key is empty, got nil")
	}

	// host 0.0.0.0 with API key should succeed
	cfg, err := LoadConfig([]string{"-host=0.0.0.0", "-api-key=secure_token"})
	if err != nil {
		t.Fatalf("unexpected error when host is 0.0.0.0 with api-key: %v", err)
	}
	if cfg.Host != "0.0.0.0" {
		t.Errorf("expected host 0.0.0.0, got %s", cfg.Host)
	}

	// Non-loopback hosts without API key must be rejected
	for _, host := range []string{"::", "172.16.0.170", "192.168.1.10", ""} {
		if _, err := LoadConfig([]string{"-host=" + host, "-api-key="}); err == nil {
			t.Errorf("expected error for non-loopback host %q without api-key, got nil", host)
		}
	}

	// Loopback hosts without API key should succeed
	for _, host := range []string{"127.0.0.1", "::1", "localhost"} {
		if _, err := LoadConfig([]string{"-host=" + host, "-api-key="}); err != nil {
			t.Errorf("unexpected error for loopback host %q without api-key: %v", host, err)
		}
	}
}

func TestSaveDBConfigToEnv(t *testing.T) {
	dir := t.TempDir()
	envPath := dir + "/.env"

	initial := "BRIDGE_PORT=4712\nDB_PORT=5432\n# comment\n"
	if err := os.WriteFile(envPath, []byte(initial), 0o600); err != nil {
		t.Fatalf("failed to seed .env: %v", err)
	}

	if err := SaveDBConfigToEnv(envPath, "127.0.0.1", 54532, "postgres", "secret", "pendataan"); err != nil {
		t.Fatalf("SaveDBConfigToEnv failed: %v", err)
	}

	data, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatalf("failed to read .env: %v", err)
	}
	content := string(data)
	for _, expected := range []string{
		"BRIDGE_PORT=4712",
		"DB_HOST=127.0.0.1",
		"DB_PORT=54532",
		"DB_USER=postgres",
		"DB_PASSWORD=secret",
		"DB_NAME=pendataan",
	} {
		if !containsLine(content, expected) {
			t.Errorf("expected .env to contain %q, got:\n%s", expected, content)
		}
	}
}

func containsLine(content, want string) bool {
	start := 0
	for i := 0; i <= len(content); i++ {
		if i == len(content) || content[i] == '\n' {
			if content[start:i] == want {
				return true
			}
			start = i + 1
		}
	}
	return false
}
