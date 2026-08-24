package sqlite

import (
	"database/sql"
	"fmt"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	msqlite "github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/mattn/go-sqlite3"
)

type Database struct{ DB *sql.DB }

func Open(path, migrationsPath string) (*Database, error) {
	db, err := sql.Open("sqlite3", fmt.Sprintf("file:%s?_foreign_keys=on", path))
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	database := &Database{DB: db}
	if err = database.RunMigrations(migrationsPath); err != nil {
		db.Close()
		return nil, err
	}
	return database, nil
}

func (d *Database) RunMigrations(migrationsPath string) error {
	abs, err := filepath.Abs(migrationsPath)
	if err != nil {
		return err
	}
	driver, err := msqlite.WithInstance(d.DB, &msqlite.Config{})
	if err != nil {
		return err
	}
	migrator, err := migrate.NewWithDatabaseInstance("file://"+abs, "sqlite3", driver)
	if err != nil {
		return err
	}
	err = migrator.Up()
	if err == migrate.ErrNoChange {
		return nil
	}
	return err
}

func (d *Database) Close() error { return d.DB.Close() }
