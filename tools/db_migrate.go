package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

//go:generate go run db_migrate.go create -ext sql -dir ../internal/infra/migrations -seq

func main() {
	if len(os.Args) < 2 {
		showUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	// Get current working directory and find project root
	wd, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting working directory: %v\n", err)
		os.Exit(1)
	}

	// If we're in the tools directory, go up one level to project root
	projectRoot := wd
	if filepath.Base(wd) == "tools" {
		projectRoot = filepath.Dir(wd)
	}

	migrationsDir := filepath.Join(projectRoot, "internal", "infra", "migrations")

	switch command {
	case "create":
		handleCreate(migrationsDir)
	case "up":
		handleUp(migrationsDir)
	case "down":
		handleDown(migrationsDir)
	case "status", "version":
		handleStatus(migrationsDir)
	case "force":
		handleForce(migrationsDir)
	case "goto":
		handleGoto(migrationsDir)
	default:
		fmt.Printf("Unknown command: %s\n", command)
		showUsage()
		os.Exit(1)
	}
}

func showUsage() {
	fmt.Println("Migration Tool Usage:")
	fmt.Println("  create <name>     - Create a new migration")
	fmt.Println("  up [N]           - Apply all or N migrations")
	fmt.Println("  down [N]         - Rollback all or N migrations")
	fmt.Println("  status           - Show current migration status")
	fmt.Println("  force <version>  - Set version without running migration")
	fmt.Println("  goto <version>   - Migrate to specific version")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  go run db_migrate.go create create_users_table")
	fmt.Println("  go run db_migrate.go up")
	fmt.Println("  go run db_migrate.go down 1")
	fmt.Println("  go run db_migrate.go status")
	fmt.Println()
	fmt.Println("Note: Requires DATABASE_URL environment variable for up/down operations")
}

func handleCreate(migrationsDir string) {
	if len(os.Args) < 3 {
		fmt.Println("Migration name required")
		fmt.Println("Usage: go run db_migrate.go create <migration_name>")
		os.Exit(1)
	}

	migrationName := os.Args[2]

	// Create migrations directory if it doesn't exist
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		fmt.Printf("Error creating migrations directory: %v\n", err)
		os.Exit(1)
	}

	// Use golang-migrate CLI tool
	cmd := exec.Command("migrate", "create", "-ext", "sql", "-dir", migrationsDir, "-seq", migrationName)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("Creating migration: %s\n", migrationName)

	if err := cmd.Run(); err != nil {
		fmt.Printf("Error running migrate command: %v\n", err)
		showInstallInstructions()
		os.Exit(1)
	}

	fmt.Printf("Migration created successfully in: %s\n", migrationsDir)
}

func handleUp(migrationsDir string) {
	databaseURL := getDatabaseURL()

	var args []string
	if len(os.Args) >= 3 {
		// Apply specific number of migrations
		n := os.Args[2]
		if _, err := strconv.Atoi(n); err != nil {
			fmt.Printf("Invalid number: %s\n", n)
			os.Exit(1)
		}
		args = []string{"-path", migrationsDir, "-database", databaseURL, "up", n}
	} else {
		// Apply all pending migrations
		args = []string{"-path", migrationsDir, "-database", databaseURL, "up"}
	}

	cmd := exec.Command("migrate", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println("Running migrations up...")
	if err := cmd.Run(); err != nil {
		fmt.Printf("Error running migrate up: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Migrations applied successfully!")
}

func handleDown(migrationsDir string) {
	databaseURL := getDatabaseURL()

	var args []string
	if len(os.Args) >= 3 {
		// Rollback specific number of migrations
		n := os.Args[2]
		if _, err := strconv.Atoi(n); err != nil {
			fmt.Printf("Invalid number: %s\n", n)
			os.Exit(1)
		}
		args = []string{"-path", migrationsDir, "-database", databaseURL, "down", n}
	} else {
		// Rollback all migrations (dangerous!)
		fmt.Println("WARNING: This will rollback ALL migrations!")
		fmt.Print("Are you sure? (yes/no): ")
		var response string
		fmt.Scanln(&response)
		if strings.ToLower(response) != "yes" {
			fmt.Println("Operation cancelled")
			return
		}
		args = []string{"-path", migrationsDir, "-database", databaseURL, "down", "-all"}
	}

	cmd := exec.Command("migrate", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println("Running migrations down...")
	if err := cmd.Run(); err != nil {
		fmt.Printf("Error running migrate down: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Migrations rolled back successfully!")
}

func handleStatus(migrationsDir string) {
	databaseURL := getDatabaseURL()

	cmd := exec.Command("migrate", "-path", migrationsDir, "-database", databaseURL, "version")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Println("Current migration status:")
	if err := cmd.Run(); err != nil {
		fmt.Printf("Error getting migration status: %v\n", err)
		os.Exit(1)
	}
}

func handleForce(migrationsDir string) {
	if len(os.Args) < 3 {
		fmt.Println("Version required")
		fmt.Println("Usage: go run db_migrate.go force <version>")
		os.Exit(1)
	}

	version := os.Args[2]
	if _, err := strconv.Atoi(version); err != nil {
		fmt.Printf("Invalid version number: %s\n", version)
		os.Exit(1)
	}

	databaseURL := getDatabaseURL()

	cmd := exec.Command("migrate", "-path", migrationsDir, "-database", databaseURL, "force", version)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("Forcing migration version to: %s\n", version)
	if err := cmd.Run(); err != nil {
		fmt.Printf("Error forcing migration version: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Migration version forced successfully!")
}

func handleGoto(migrationsDir string) {
	if len(os.Args) < 3 {
		fmt.Println("Version required")
		fmt.Println("Usage: go run db_migrate.go goto <version>")
		os.Exit(1)
	}

	version := os.Args[2]
	if _, err := strconv.Atoi(version); err != nil {
		fmt.Printf("Invalid version number: %s\n", version)
		os.Exit(1)
	}

	databaseURL := getDatabaseURL()

	cmd := exec.Command("migrate", "-path", migrationsDir, "-database", databaseURL, "goto", version)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("Migrating to version: %s\n", version)
	if err := cmd.Run(); err != nil {
		fmt.Printf("Error migrating to version %s: %v\n", version, err)
		os.Exit(1)
	}
	fmt.Printf("Successfully migrated to version %s!\n", version)
}

func getDatabaseURL() string {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		fmt.Println("Error: DATABASE_URL environment variable is required for migration operations")
		fmt.Println("Example: export DATABASE_URL='postgres://user:password@localhost/dbname?sslmode=disable'")
		os.Exit(1)
	}
	return databaseURL
}

func showInstallInstructions() {
	fmt.Println("\nMake sure golang-migrate is installed:")
	fmt.Println("brew install golang-migrate")
	fmt.Println("or")
	fmt.Println("go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest")
}

