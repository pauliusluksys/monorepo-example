package db

import (
	"database/sql"
	"log/slog"
	"time"

	"github.com/go-sql-driver/mysql"
)

// _defaultConfig contains default configuration.
var _defaultConfig = Config{
	Driver:          "mysql",
	Timezone:        `"+00:00"`,
	MaxOpenConns:    new(50),
	ConnMaxLifetime: new(1 * time.Minute),
}

type Config struct {
	DSN             string
	Driver          string
	Timezone        string
	MaxOpenConns    *int
	ConnMaxLifetime *time.Duration
}

// SetupConnection sets up a connection with the database without pinging it.
func SetupConnection(config Config) (*sql.DB, func(), error) {
	config.setDefaults()

	cfg, err := mysql.ParseDSN(config.DSN)
	if err != nil {
		return nil, nil, err
	}

	if cfg.Params == nil {
		cfg.Params = make(map[string]string)
	}

	if config.Timezone != "" {
		cfg.Params["time_zone"] = config.Timezone
		cfg.ParseTime = true
	}

	db, err := sql.Open(config.Driver, cfg.FormatDSN())
	if err != nil {
		return nil, nil, err
	}

	db.SetMaxOpenConns(*config.MaxOpenConns)
	db.SetMaxIdleConns(*config.MaxOpenConns)
	db.SetConnMaxLifetime(*config.ConnMaxLifetime)

	close := func() {
		if err := db.Close(); err != nil {
			slog.Error("closing database instance", slog.Any("error", err))
		}
	}

	return db, close, nil
}

func (c *Config) setDefaults() {
	if c.Driver == "" {
		c.Driver = _defaultConfig.Driver
	}

	if c.Timezone == "" {
		c.Timezone = _defaultConfig.Timezone
	}

	if c.MaxOpenConns == nil {
		c.MaxOpenConns = _defaultConfig.MaxOpenConns
	}

	if c.ConnMaxLifetime == nil {
		c.ConnMaxLifetime = _defaultConfig.ConnMaxLifetime
	}
}
