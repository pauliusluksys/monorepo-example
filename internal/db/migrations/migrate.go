package migrations

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/httpfs"
)

// Migrate runs migrations on the given database.
func Migrate(dsn string, migrations fs.FS, path string) error {
	src, err := httpfs.New(http.FS(migrations), path)
	if err != nil {
		return fmt.Errorf("creating migration source: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("source", src, "mysql://"+dsn)
	if err != nil {
		return fmt.Errorf("creating migrate instance: %w", err)
	}

	err = m.Up()

	switch {
	case err == nil, errors.Is(err, migrate.ErrNoChange):
		// ok
	default:
		return err
	}

	var errs []error

	srcErr, dbErr := m.Close()
	if srcErr != nil {
		errs = append(errs, fmt.Errorf("closing source: %w", srcErr))
	}

	if dbErr != nil {
		errs = append(errs, fmt.Errorf("closing database: %w", dbErr))
	}

	if len(errs) > 0 {
		errs = append(errs, fmt.Errorf("closing migration instance"))
	}

	return errors.Join(errs...)
}
