// Package db opens Postgres connection pools.
//
// Connection settings are always built from explicit parts. pgx would
// otherwise fill unset settings from PG* environment variables, which would
// bypass the config registry.
package db

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Defaults of the compose deployment.
const (
	DefaultHost = "postgres"
	DefaultPort = 5432
	DefaultName = "scc"
)

// Database roles (D16).
const (
	RoleMigrator = "scc_migrator" // admin: DDL and role management, used only by migrate-seed
	RoleApp      = "scc_app"      // api and worker
	RoleMock     = "scc_mock"     // mock-provider, mock_provider schema only
)

// ConnInfo describes one database connection.
type ConnInfo struct {
	Host     string
	Port     int
	Database string
	User     string
	Password string
}

// Compose returns the connection info of the compose database for a role.
func Compose(user, password string) ConnInfo {
	return ConnInfo{Host: DefaultHost, Port: DefaultPort, Database: DefaultName, User: user, Password: password}
}

// URL returns the connection URL, including the password.
func (c ConnInfo) URL() string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   net.JoinHostPort(c.Host, strconv.Itoa(c.Port)),
		Path:   "/" + c.Database,
	}
	q := url.Values{}
	q.Set("sslmode", "disable") // internal compose network only (D16)
	q.Set("application_name", applicationName)
	q.Set("connect_timeout", "5")
	u.RawQuery = q.Encode()
	return u.String()
}

// String describes the connection without the password, for logs.
func (c ConnInfo) String() string {
	return fmt.Sprintf("%s@%s/%s", c.User, net.JoinHostPort(c.Host, strconv.Itoa(c.Port)), c.Database)
}

// WithDatabase returns a copy pointing at another database.
func (c ConnInfo) WithDatabase(name string) ConnInfo {
	c.Database = name
	return c
}

const applicationName = "scc"

// ConnConfig parses c into a pgx connection config (one connection, as used
// by the migrations).
func ConnConfig(c ConnInfo) (*pgx.ConnConfig, error) {
	cfg, err := pgx.ParseConfig(c.URL())
	if err != nil {
		return nil, fmt.Errorf("db config for %s: %w", c, err)
	}
	onlyExplicit(cfg)
	return cfg, nil
}

func poolConfig(c ConnInfo, maxConns int32) (*pgxpool.Config, error) {
	cfg, err := pgxpool.ParseConfig(c.URL())
	if err != nil {
		return nil, fmt.Errorf("db config for %s: %w", c, err)
	}
	cfg.MaxConns = maxConns
	onlyExplicit(cfg.ConnConfig)
	return cfg, nil
}

// onlyExplicit resets what pgx takes from PG* environment variables when the
// URL leaves it unset: session options, the time zone and target session
// attributes. Host, port, user, password, database, sslmode and the timeout
// are in the URL, which pgx prefers over the environment.
func onlyExplicit(cc *pgx.ConnConfig) {
	cc.RuntimeParams = map[string]string{"application_name": applicationName}
	cc.ValidateConnect = nil
	cc.Fallbacks = nil
}

// NewPool creates a lazily connecting pool.
func NewPool(ctx context.Context, c ConnInfo, maxConns int32) (*pgxpool.Pool, error) {
	cfg, err := poolConfig(c, maxConns)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db pool for %s: %w", c, err)
	}
	return pool, nil
}

// WaitReady pings until the database answers or timeout passes.
func WaitReady(ctx context.Context, pool *pgxpool.Pool, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := pool.Ping(pingCtx)
		cancel()
		if err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("database not ready after %s: %w", timeout, err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}
