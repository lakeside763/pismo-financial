#!/bin/bash

#Permission to execute: chmod +x scripts/migrate.sh

# Migration helper script
# Usage: 
#   ./scripts/migrate.sh create <migration_name>
#   ./scripts/migrate.sh up [N]
#   ./scripts/migrate.sh down [N] 
#   ./scripts/migrate.sh status

if [ "$#" -lt 1 ]; then
    echo "Usage: $0 <command> [args...]"
    echo ""
    echo "Commands:"
    echo "  create <name>     - Create a new migration"
    echo "  up [N]           - Apply all or N migrations"
    echo "  down [N]         - Rollback all or N migrations"
    echo "  status           - Show current migration status"
    echo "  force <version>  - Set version without running migration"
    echo "  goto <version>   - Migrate to specific version"
    echo ""
    echo "Examples:"
    echo "  $0 create create_users_table"
    echo "  $0 up"
    echo "  $0 down 1"
    echo "  $0 status"
    exit 1
fi

cd tools && go run db_migrate.go "$@"