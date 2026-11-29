package segment

import (
	"context"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5"
)

// Rows is satisfied by pgxpool.Pool and pgx.Tx.
type Rows interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// LoadCities reads the canonical city list.
func LoadCities(ctx context.Context, q Rows) ([]City, error) {
	rows, err := q.Query(ctx, "SELECT code, display, aliases FROM cities ORDER BY code")
	if err != nil {
		return nil, fmt.Errorf("load cities: %w", err)
	}
	cities, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (City, error) {
		var c City
		err := row.Scan(&c.Code, &c.Display, &c.Aliases)
		return c, err
	})
	if err != nil {
		return nil, fmt.Errorf("load cities: %w", err)
	}
	return cities, nil
}

// Catalog loads the cities on first use and caches the validator, so the
// API starts even while the database is still unreachable (R35e).
type Catalog struct {
	db Rows

	mu     sync.Mutex
	cities []City
	v      *Validator
}

// NewCatalog returns a lazy catalog over db.
func NewCatalog(db Rows) *Catalog { return &Catalog{db: db} }

// Validator returns the cached validator, loading it if needed.
func (c *Catalog) Validator(ctx context.Context) (*Validator, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.v != nil {
		return c.v, nil
	}
	cities, err := LoadCities(ctx, c.db)
	if err != nil {
		return nil, err
	}
	v, err := NewValidator(cities)
	if err != nil {
		return nil, err
	}
	c.cities, c.v = cities, v
	return v, nil
}

// Cities returns the cached city list, loading it if needed.
func (c *Catalog) Cities(ctx context.Context) ([]City, error) {
	if _, err := c.Validator(ctx); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cities, nil
}
