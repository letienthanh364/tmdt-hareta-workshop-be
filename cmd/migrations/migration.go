package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	var command string
	var steps int
	var name string

	flag.StringVar(&command, "cmd", "up", "Migration command: up, down, force, version, create")
	flag.IntVar(&steps, "steps", 0, "Number of migrations to run (0 = all)")
	flag.StringVar(&name, "name", "", "Migration name (for create command)")
	flag.Parse()

	dbURL := os.Getenv("DB_DSN_MIGRATE")
	if dbURL == "" {
		log.Fatal("DB_DSN_MIGRATE environment variable is required. Example: postgres://user:password@localhost:5432/dbname?sslmode=disable")
	}

	migrationsPath := getMigrationsPath()
	sourceURL := fmt.Sprintf("file://%s", migrationsPath)

	switch command {
	case "create":
		if name == "" {
			log.Fatal("Migration name is required for create command. Use -name flag")
		}
		createMigration(migrationsPath, name)
	case "up", "down", "force", "version":
		runMigration(sourceURL, dbURL, command, steps)
	default:
		log.Fatalf("Unknown command: %s. Available commands: up, down, force, version, create", command)
	}
}

func getMigrationsPath() string {
	execPath, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	execDir := filepath.Dir(execPath)

	possiblePaths := []string{
		filepath.Join(execDir, "..", "migrations", "sql"),
		filepath.Join(execDir, "..", "..", "migrations", "sql"),
		"migrations/sql",
		"./migrations/sql",
	}

	for _, p := range possiblePaths {
		absPath, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		if _, err := os.Stat(absPath); err == nil {
			return absPath
		}
	}

	log.Fatal("Could not find migrations/sql directory")
	return ""
}

func runMigration(sourceURL, dbURL, command string, steps int) {
	m, err := migrate.New(sourceURL, dbURL)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}
	defer m.Close()

	switch command {
	case "up":
		if steps > 0 {
			err = m.Steps(steps)
		} else {
			err = m.Up()
		}
		if err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("Migration up failed: %v", err)
		}
		log.Println("Migration up completed successfully")

	case "down":
		if steps > 0 {
			err = m.Steps(-steps)
		} else {
			err = m.Down()
		}
		if err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("Migration down failed: %v", err)
		}
		log.Println("Migration down completed successfully")

	case "force":
		if steps == 0 {
			log.Fatal("Version number is required for force command. Use -steps flag")
		}
		err = m.Force(steps)
		if err != nil {
			log.Fatalf("Force migration failed: %v", err)
		}
		log.Printf("Forced migration to version %d", steps)

	case "version":
		version, dirty, err := m.Version()
		if err != nil {
			if errors.Is(err, migrate.ErrNilVersion) {
				log.Println("No migrations have been applied yet")
				return
			}
			log.Fatalf("Failed to get version: %v", err)
		}
		log.Printf("Current version: %d, Dirty: %v", version, dirty)
	}
}

func createMigration(migrationsPath, name string) {
	timestamp := time.Now().Format("20060102150405")
	baseName := fmt.Sprintf("%s_%s", timestamp, name)

	upFile := filepath.Join(migrationsPath, baseName+".up.sql")
	downFile := filepath.Join(migrationsPath, baseName+".down.sql")

	if err := os.WriteFile(upFile, []byte("-- Add your migration SQL here\n"), 0644); err != nil {
		log.Fatalf("Failed to create up migration: %v", err)
	}

	if err := os.WriteFile(downFile, []byte("-- Add your rollback SQL here\n"), 0644); err != nil {
		log.Fatalf("Failed to create down migration: %v", err)
	}

	log.Printf("Created migration files:\n  %s\n  %s", upFile, downFile)
}
