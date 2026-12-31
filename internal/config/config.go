package config

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds all configuration options for Dapodik Bridge
type Config struct {
	Port            int      `json:"port"`
	Host            string   `json:"host"`
	DBHost          string   `json:"db_host"`
	DBPort          int      `json:"db_port"`
	DBUser          string   `json:"db_user"`
	DBPassword      string   `json:"db_password"`
	DBName          string   `json:"db_name"`
	DBSSLMode       string   `json:"db_sslmode"`
	DBFallbackPass  []string `json:"-"`
	APIKey          string   `json:"-"`
	PushTargetURL      string   `json:"push_target_url"`
	PushSecretToken    string   `json:"-"`
	DapodikWSURL       string   `json:"dapodik_ws_url,omitempty"`
	DapodikWSToken     string   `json:"-"`
	SchoolNPSN         string   `json:"school_npsn"`
	CORSAllowedOrigins string   `json:"cors_allowed_origins,omitempty"`
	Version            string   `json:"version"`
}

const (
	DefaultPort         = 4712
	DefaultHost         = "127.0.0.1"
	DefaultDBHost       = "127.0.0.1"
	DefaultDBPort       = 5432
	DefaultDBUser       = "postgres"
	DefaultDBName       = "dapodik_dasmen"
	DefaultSSLMode      = "disable"
	DefaultDapodikWSURL = "http://127.0.0.1:5774/WebService"
	AppVersion          = "1.4.0"
)

// LoadConfig loads configuration from flags, environment variables, and .env file
func LoadConfig(args []string) (*Config, error) {
	// 1. Try loading .env file if it exists
	_ = godotenv.Load()

	fs := flag.NewFlagSet("dapodik-bridge", flag.ContinueOnError)

	var (
		portFlag        = fs.Int("port", getEnvInt("BRIDGE_PORT", DefaultPort), "Bridge HTTP port (default 4712)")
		hostFlag        = fs.String("host", getEnvString("BRIDGE_HOST", DefaultHost), "Bridge HTTP listen host (default 127.0.0.1)")
		corsOriginsFlag = fs.String("cors-origins", getEnvString("BRIDGE_CORS_ORIGINS", ""), "Allowed CORS origins, comma-separated")
		dbHostFlag      = fs.String("db-host", getEnvString("DB_HOST", DefaultDBHost), "Dapodik PostgreSQL host")
		dbPortFlag      = fs.Int("db-port", getEnvInt("DB_PORT", DefaultDBPort), "Dapodik PostgreSQL port")
		dbUserFlag      = fs.String("db-user", getEnvString("DB_USER", DefaultDBUser), "Dapodik PostgreSQL user")
		dbPassFlag      = fs.String("db-pass", getEnvString("DB_PASSWORD", ""), "Dapodik PostgreSQL password")
		dbNameFlag      = fs.String("db-name", getEnvString("DB_NAME", DefaultDBName), "Dapodik PostgreSQL db name")
		apiKeyFlag      = fs.String("api-key", getEnvString("BRIDGE_API_KEY", ""), "Bearer API key required for incoming requests (optional on localhost, required on 0.0.0.0)")
		pushURLFlag     = fs.String("push-url", getEnvString("PUSH_TARGET_URL", ""), "Target school cloud webhook URL")
		pushSecretFlag  = fs.String("push-secret", getEnvString("PUSH_SECRET_TOKEN", ""), "Secret token sent to push target")
		wsURLFlag       = fs.String("ws-url", getEnvString("DAPODIK_WS_URL", DefaultDapodikWSURL), "Official Dapodik WebService base URL for rapor proxy")
		wsTokenFlag     = fs.String("ws-token", getEnvString("DAPODIK_WS_TOKEN", ""), "Official Dapodik WebService Bearer token (kept server-side for proxy)")
		npsnFlag        = fs.String("npsn", getEnvString("SCHOOL_NPSN", ""), "School NPSN identifier")
		envFileFlag     = fs.String("env-file", "", "Custom path to .env file")
	)

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	if *envFileFlag != "" {
		_ = godotenv.Load(*envFileFlag)
	}

	cfg := &Config{
		Port:               *portFlag,
		Host:               *hostFlag,
		CORSAllowedOrigins: *corsOriginsFlag,
		DBHost:             *dbHostFlag,
		DBPort:             *dbPortFlag,
		DBUser:             *dbUserFlag,
		DBPassword:         *dbPassFlag,
		DBName:             *dbNameFlag,
		DBSSLMode:          getEnvString("DB_SSLMODE", DefaultSSLMode),
		DBFallbackPass:     []string{"", "password", "dapodik", "dapodik123", "123456", "admin"},
		APIKey:             *apiKeyFlag,
		PushTargetURL:      *pushURLFlag,
		PushSecretToken:    *pushSecretFlag,
		DapodikWSURL:       strings.TrimRight(*wsURLFlag, "/"),
		DapodikWSToken:     *wsTokenFlag,
		SchoolNPSN:         *npsnFlag,
		Version:            AppVersion,
	}

	if !isLoopbackHost(cfg.Host) && cfg.APIKey == "" {
		return nil, fmt.Errorf("BRIDGE_API_KEY wajib diisi jika host diatur ke alamat non-loopback (%q) untuk keamanan", cfg.Host)
	}

	return cfg, nil
}

func isLoopbackHost(host string) bool {
	h := strings.TrimSpace(strings.Trim(host, "[]"))
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func getEnvString(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return fallback
}

// SaveDBConfigToEnv updates or creates a .env file with database connection settings.
// Existing unrelated keys in the file are preserved.
func SaveDBConfigToEnv(path, host string, port int, user, password, dbName string) error {
	if path == "" {
		path = ".env"
	}

	updates := map[string]string{
		"DB_HOST": host,
		"DB_PORT": strconv.Itoa(port),
		"DB_USER": user,
		"DB_NAME": dbName,
	}
	if password != "" {
		updates["DB_PASSWORD"] = password
	}

	return saveEnvUpdates(path, updates, []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME"})
}

// SaveWSConfigToEnv updates or creates a .env file with official Dapodik WebService proxy settings.
// Existing unrelated keys in the file are preserved.
func SaveWSConfigToEnv(path, wsURL, wsToken, npsn string) error {
	if path == "" {
		path = ".env"
	}

	updates := map[string]string{
		"DAPODIK_WS_URL": wsURL,
		"SCHOOL_NPSN":    npsn,
	}
	if wsToken != "" {
		updates["DAPODIK_WS_TOKEN"] = wsToken
	}

	return saveEnvUpdates(path, updates, []string{"DAPODIK_WS_URL", "DAPODIK_WS_TOKEN", "SCHOOL_NPSN"})
}

func saveEnvUpdates(path string, updates map[string]string, orderedKeys []string) error {
	var lines []string
	if existing, err := os.ReadFile(path); err == nil {
		lines = strings.Split(strings.ReplaceAll(string(existing), "\r\n", "\n"), "\n")
	}

	written := map[string]bool{}
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		eq := strings.IndexByte(trimmed, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:eq])
		if val, ok := updates[key]; ok {
			lines[i] = key + "=" + val
			written[key] = true
		}
	}

	for _, key := range orderedKeys {
		val, ok := updates[key]
		if !ok || written[key] {
			continue
		}
		lines = append(lines, key+"="+val)
	}

	// Trim trailing blank lines then end with a single newline.
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	content := strings.Join(lines, "\n") + "\n"
	return os.WriteFile(path, []byte(content), 0o600)
}
