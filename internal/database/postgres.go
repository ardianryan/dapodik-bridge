package database

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/ardianryan/dapodik-bridge/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DBManager handles PostgreSQL connection pool and queries
type DBManager struct {
	pool       *pgxpool.Pool
	cfg        *config.Config
	activeHost string
	activePort int
	activeUser string
	activePass string
	activeDB   string
	lastErr    string
	mu         sync.RWMutex
}

// NewDBManager initializes connection pool with strict read-only enforcement
func NewDBManager(ctx context.Context, cfg *config.Config) (*DBManager, error) {
	mgr := &DBManager{
		cfg:        cfg,
		activeHost: cfg.DBHost,
		activePort: cfg.DBPort,
		activeUser: cfg.DBUser,
		activeDB:   cfg.DBName,
	}

	err := mgr.connectWithFallbacks(ctx)
	if err != nil {
		log.Printf("[WARN] Initial database connection could not be established: %v", err)
		log.Printf("[INFO] Bridge daemon will start in degraded mode and retry DB connection on demand.")
	}

	return mgr, nil
}

// connectWithFallbacks tries the configured target, then attempts known Dapodik default ports, databases, and passwords
func (m *DBManager) connectWithFallbacks(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.connectLocked(ctx, m.cfg.DBHost, m.cfg.DBPort, m.cfg.DBUser, m.cfg.DBPassword, m.cfg.DBName)
}

// UpdateConfigAndReconnect switches the target PostgreSQL connection settings and reconnects immediately.
func (m *DBManager) UpdateConfigAndReconnect(ctx context.Context, host string, port int, user, password, dbName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.cfg.DBHost = host
	m.cfg.DBPort = port
	m.cfg.DBUser = user
	m.cfg.DBPassword = password
	m.cfg.DBName = dbName

	return m.connectLocked(ctx, host, port, user, password, dbName)
}

func appendUniqueString(list []string, item string) []string {
	for _, existing := range list {
		if existing == item {
			return list
		}
	}
	return append(list, item)
}

func appendUniqueInt(list []int, item int) []int {
	if item <= 0 {
		return list
	}
	for _, existing := range list {
		if existing == item {
			return list
		}
	}
	return append(list, item)
}

func (m *DBManager) connectLocked(ctx context.Context, host string, port int, user, password, configuredDB string) error {
	if m.pool != nil {
		m.pool.Close()
		m.pool = nil
	}

	// Build candidate ports: configured port first, then standard Dapodik (54532) and PostgreSQL (5432).
	portsToTry := appendUniqueInt(nil, port)
	portsToTry = appendUniqueInt(portsToTry, 54532)
	portsToTry = appendUniqueInt(portsToTry, 5432)

	// Build candidate DB names: configured DB first, then common Dapodik names.
	dbNames := appendUniqueString(nil, configuredDB)
	for _, candidate := range []string{"dapodik_dasmen", "pendataan", "dapodik"} {
		dbNames = appendUniqueString(dbNames, candidate)
	}

	passwordsToTry := []string{}
	if password != "" {
		passwordsToTry = append(passwordsToTry, password)
	}
	for _, p := range m.cfg.DBFallbackPass {
		if p != password {
			passwordsToTry = append(passwordsToTry, p)
		}
	}

	var lastErr error
	for _, tryPort := range portsToTry {
		for _, dbName := range dbNames {
			for _, pass := range passwordsToTry {
				connStr := buildConnString(host, tryPort, user, pass, dbName, m.cfg.DBSSLMode)
				poolCfg, err := pgxpool.ParseConfig(connStr)
				if err != nil {
					lastErr = err
					continue
				}

				// Configure pool
				poolCfg.MaxConns = 10
				poolCfg.MinConns = 1
				poolCfg.MaxConnLifetime = 30 * time.Minute
				poolCfg.MaxConnIdleTime = 5 * time.Minute

				// Enforce STRICT READ-ONLY on connection acquire
				poolCfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
					_, err := conn.Exec(ctx, "SET default_transaction_read_only = on; SET transaction_read_only = on;")
					return err
				}

				connectCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
				pool, err := pgxpool.NewWithConfig(connectCtx, poolCfg)
				cancel()
				if err != nil {
					lastErr = err
					continue
				}

				pingCtx, pingCancel := context.WithTimeout(ctx, 1500*time.Millisecond)
				err = pool.Ping(pingCtx)
				pingCancel()
				if err == nil {
					// Successfully connected
					m.pool = pool
					m.activeHost = host
					m.activePort = tryPort
					m.activeUser = user
					m.activePass = pass
					m.activeDB = dbName
					m.lastErr = ""
					// Reflect discovered target so healthcheck and dashboard match the live connection.
					m.cfg.DBHost = host
					m.cfg.DBPort = tryPort
					m.cfg.DBUser = user
					m.cfg.DBName = dbName
					log.Printf("[INFO] Connected to Dapodik PostgreSQL at %s:%d/%s (user: %s, read-only enforced)",
						host, tryPort, dbName, user)
					return nil
				}

				pool.Close()
				lastErr = err
			}
		}
	}

	m.activeHost = host
	m.activePort = port
	m.activeUser = user
	m.activeDB = configuredDB
	if lastErr != nil {
		m.lastErr = lastErr.Error()
		return fmt.Errorf("failed to connect to Dapodik PostgreSQL after trying fallback ports/credentials: %w", lastErr)
	}
	m.lastErr = "no database connection candidates succeeded"
	return fmt.Errorf("failed to connect to Dapodik PostgreSQL: %s", m.lastErr)
}

func buildConnString(host string, port int, user, password, dbname, sslmode string) string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   fmt.Sprintf("%s:%d", host, port),
		Path:   dbname,
	}
	q := u.Query()
	q.Set("sslmode", sslmode)
	q.Set("connect_timeout", "3")
	u.RawQuery = q.Encode()
	return u.String()
}

// Pool returns the underlying pgxpool.Pool
func (m *DBManager) Pool() *pgxpool.Pool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.pool
}

// EnsureConnected checks if pool is alive, attempts reconnect if dead
func (m *DBManager) EnsureConnected(ctx context.Context) error {
	m.mu.RLock()
	p := m.pool
	m.mu.RUnlock()

	if p != nil {
		pingCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
		defer cancel()
		if err := p.Ping(pingCtx); err == nil {
			return nil
		}
	}

	return m.connectWithFallbacks(ctx)
}

// IsHealthy returns true if the database responds to ping
func (m *DBManager) IsHealthy(ctx context.Context) bool {
	m.mu.RLock()
	p := m.pool
	m.mu.RUnlock()

	if p == nil {
		return false
	}
	pingCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
	defer cancel()
	return p.Ping(pingCtx) == nil
}

// ActiveDB returns the current active database name
func (m *DBManager) ActiveDB() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.activeDB != "" {
		return m.activeDB
	}
	return m.cfg.DBName
}

// ActiveTarget returns the active host, port, user, and database name
func (m *DBManager) ActiveTarget() (host string, port int, user string, dbName string) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	host = m.activeHost
	if host == "" {
		host = m.cfg.DBHost
	}
	port = m.activePort
	if port <= 0 {
		port = m.cfg.DBPort
	}
	user = m.activeUser
	if user == "" {
		user = m.cfg.DBUser
	}
	dbName = m.activeDB
	if dbName == "" {
		dbName = m.cfg.DBName
	}
	return host, port, user, dbName
}

// LastError returns the most recent connection error message (without secrets)
func (m *DBManager) LastError() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lastErr
}

// Close terminates the pool
func (m *DBManager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pool != nil {
		m.pool.Close()
		m.pool = nil
	}
}

// SanitizeSQL provides an auxiliary keyword sanity check.
// Note: Primary read-only enforcement is guaranteed by PostgreSQL session configuration
// (SET default_transaction_read_only = on) and parameterized queries across all handlers.
// Keyword matching alone is not sufficient to prevent injection and should not be relied upon as the sole defense.
func SanitizeSQL(query string) error {
	q := strings.TrimSpace(strings.ToUpper(query))
	forbidden := []string{
		"INSERT ", "UPDATE ", "DELETE ", "DROP ", "ALTER ", "TRUNCATE ",
		"CREATE ", "GRANT ", "REVOKE ", "REPLACE ", "EXECUTE ",
	}
	for _, f := range forbidden {
		if strings.HasPrefix(q, f) || strings.Contains(q, " "+f) {
			return fmt.Errorf("forbidden SQL keyword '%s': bridge is strict read-only", strings.TrimSpace(f))
		}
	}
	return nil
}
