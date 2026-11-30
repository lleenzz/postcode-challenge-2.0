package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
)

const runtimePassword = "/var/lib/postpremium-auth/password" // #nosec G101 -- file path, not its contents.

// Only the migration container has write access. The API reads the same volume.
func configureRole(ctx context.Context, db *sql.DB) error {
	if os.Getenv("PROVISION_API_ROLE") != "1" {
		return nil
	}
	password, err := os.ReadFile(runtimePassword)
	if errors.Is(err, os.ErrNotExist) {
		password = []byte(rand.Text())
		tmp, err := os.CreateTemp(filepath.Dir(runtimePassword), "role-*")
		if err != nil {
			return err
		}
		defer func() { _ = os.Remove(tmp.Name()) }()
		_, writeErr := tmp.Write(password)
		closeErr := tmp.Close()
		if err := errors.Join(writeErr, closeErr); err != nil {
			return err
		}
		if err := os.Link(tmp.Name(), runtimePassword); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
		password, err = os.ReadFile(runtimePassword)
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if len(password) < 24 {
		return errors.New("invalid runtime credential")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, "SELECT set_config('postpremium.runtime_password',$1,true)", string(password)); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DO $$ BEGIN EXECUTE format('ALTER ROLE postpremium_api LOGIN PASSWORD %L',current_setting('postpremium.runtime_password')); END $$`); err != nil {
		return errors.New("could not configure runtime role")
	}
	return tx.Commit()
}
