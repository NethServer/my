# sync

CLI tool for complete Logto setup and RBAC synchronization. Provides zero-to-production deployment and ongoing management of Role-Based Access Control (RBAC) configuration.

## Key Features

### Complete Zero-to-Production Setup
- **`sync init`**: Complete Logto initialization from scratch
- **Auto-Configuration**: Generates all environment variables automatically
- **Full Setup**: Custom domains, applications, users, and complete RBAC
- **Security First**: Secure password generation and JIT provisioning

### RBAC Synchronization
- **Simplified RBAC Sync**: Clear separation between business hierarchy and technical capabilities
- **Business Hierarchy**: Organization roles (Owner, Distributor, Reseller, Customer)
- **Technical Capabilities**: User roles (Admin, Support, Backoffice, Reader; Staff and Owner for the Owner organization)
- **Third-Party Apps**: Automatic creation and management of external applications
- **Dry Run Mode**: Preview changes before applying
- **Cleanup Mode**: Remove resources/roles not in config

### Disaster Recovery
- **`sync pull`**: Reverse sync from Logto to local database
- **Owner Exclusion**: Automatically excludes Owner organizations and users (Logto-only)
- **Database Restoration**: Restores organizations and users from Logto for disaster recovery

### Data Cleanup
- **`sync prune`**: Complete cleanup of test data from Logto and database
- **Interactive Mode**: Prompts for confirmation before deleting Owner/owner
- **Force Mode**: Skip all confirmations for automated cleanup
- **Dry Run**: Preview what would be deleted without making changes

### Enterprise Features
- **Multiple Output Formats**: Text, JSON, and YAML
- **Safe Operations**: Preserves system entities and validates configurations
- **CI/CD Ready**: Structured output for automation

## Installation

```bash
# From source
make build

# Using Go
go install github.com/nethesis/my/sync/cmd/sync@latest
```

## Quick Start

### Prerequisites
- Go 1.24+
- Logto instance with M2M app configured

### Setup

> **Note:** The `pull`, `prune`, and `push` commands require PostgreSQL running (start with `cd backend && make dev-up`).

> **Note:** Email templates used by `sync push` are not tracked in this repo — they live in `backend/services/email/templates/`. Run `make sync-templates` once before building to copy them:

```bash
# Setup development environment
make dev-setup

# Copy email templates from backend (required before first build)
make sync-templates

# Build the sync tool
make build

# Run sync commands
./build/sync --help
```

### Environment Configuration

The sync tool loads environment variables from a `.env` file by default. You can specify a different environment file using the `--env-file` flag.

```bash
# Use default .env file
./build/sync sync

# Use custom environment file
./build/sync sync --env-file .env.production
./build/sync init --env-file .env.staging
./build/sync pull --env-file .env.staging
```

#### Required Environment Variables
```bash
# Logto tenant configuration
LOGTO_TENANT_ID=your-tenant-id
LOGTO_TENANT_DOMAIN=your-domain.com

# App URL configuration (required for init command)
APP_URL=https://your-app-domain.com

# Logto Management API (M2M app credentials)
LOGTO_BACKEND_APP_ID=your-backend-m2m-app-id
LOGTO_BACKEND_APP_SECRET=your-backend-m2m-app-secret

# Database connection (required for pull and prune commands)
DATABASE_URL=postgresql://noc_user:noc_password@localhost:5432/noc?sslmode=disable
```

### Complete Setup (Recommended)

1. **Create M2M Application in Logto**
   - Go to Logto Admin Console → Applications → Machine-to-Machine
   - Create app with full Management API access
   - Copy App ID and Secret

2. **Run Complete Initialization**
   ```bash
   make build

   ./build/sync init \
     --tenant-id your-tenant-id \
     --backend-app-id your-backend-app-id \
     --backend-app-secret your-secret-here \
     --logto-domain your-domain.com \
     --app-url https://your-app.com \
     --owner-username owner \
     --owner-email owner@example.com \
     --owner-name "System Owner"
   ```

3. **Copy Environment Variables**
   - Copy the auto-generated environment variables to your backend `.env`
   - Start your backend: `cd backend && make run`

### Manual RBAC Sync

```bash
# Create configuration
cp configs/config.yml my-config.yml

# Preview changes
./build/sync sync -c my-config.yml --dry-run --verbose

# Apply configuration
./build/sync sync -c my-config.yml
```

## Commands

All commands support `--dry-run`, `--verbose`, and `--output json|yaml|text` flags.
Run `./build/sync <command> --help` for the full flag reference.

### init

Complete Logto initialization (custom domain, M2M app, frontend SPA, owner user, RBAC, MFA). MFA is seeded as mandatory at every sign-in, with passkey or authenticator app as the factor, backup codes for recovery and 30-day trusted browsers; `sync sync` keeps it aligned through the `sign_in_experience.mfa` block. The bootstrap `owner` account is seeded here with the Owner user role, which is never assignable via the API afterwards:

```bash
./build/sync init \
  --tenant-id your-tenant-id \
  --backend-app-id your-backend-app-id \
  --backend-app-secret your-secret-here \
  --logto-domain your-domain.com \
  --app-url https://your-app.com \
  --owner-username owner \
  --owner-email owner@example.com

# Force re-initialization
./build/sync init --force ...
```

### sync

Push RBAC configuration from YAML to Logto:

```bash
./build/sync sync                                    # Default config
./build/sync sync -c configs/config.yml --dry-run    # Preview changes
./build/sync sync --cleanup                          # Remove undefined resources
```

### ensure-owner

Create the `owner` user, with the Owner user role and the Owner organization, when the tenant has none. An existing owner is left as it is, password included. A Logto development tenant deletes its users every three months: the end-to-end workflow runs this before `sync sync`, so that the owner comes back with the credentials of its secrets. The email and the password come from the environment, never from a flag:

```bash
OWNER_EMAIL=owner@example.com OWNER_PASSWORD='...' ./build/sync ensure-owner
```

### pull

Reverse sync from Logto to local database (disaster recovery):

```bash
./build/sync pull --verbose
./build/sync pull --dry-run
```

`--organizations-only`, `--users-only` and `--resources-only` limit the pull to one part. A pull that is not a dry run ends by refreshing the `unified_organizations` view, so the backend shows the right company names without a restart.

It skips the bootstrap owner (username `owner`, or the holder of the Owner user role), which lives in Logto only, and copies each user's suspension from Logto. An entity that cannot be read or written, such as a user whose organizations or roles Logto does not return, is left out and counted as an error. The others are still written, but the command exits non-zero when there is any error, so a script stops instead of going on with a partial database.

> **Warning:** do not run `sync pull` on production. It upserts every organization in Logto: it replaces `custom_data` as a whole, re-inserts organizations deleted locally but still in Logto, and treats an organization without a `type` as a customer. On production Logto is not the source of truth for `custom_data`, which has drifted from the database. Use it on local and development environments.

### prune

Delete all test data from Logto and local database:

```bash
./build/sync prune              # Interactive (prompts for Owner/owner)
./build/sync prune --dry-run    # Preview only
./build/sync prune --force      # Skip all confirmations (DANGEROUS, IRREVERSIBLE)
./build/sync prune --force --keep-owner  # Delete everything except Owner/owner
```

After pruning Owner/owner, run `sync init` to reinitialize.

## Configuration

RBAC configuration uses a YAML file with business/technical separation.
See [`configs/config.yml.example`](configs/config.yml.example) for the full
annotated reference — it carries the same roles, permissions and resources the
deployed tenants run on. The per-environment files (`configs/config.yml`,
`config.qa.yml`, `config.production.yml`) are gitignored: each of them holds
tenant ids, application URLs and SMTP credentials, so they live only on the
machine that runs the sync. Copy the example and fill those in.

`configs/config.ci.yml` is the one exception that is tracked: the vocabulary of
the CI tenant the end-to-end workflow drives, with no tenant ids, no
third-party applications and no credentials. `apitool authz provision` reads
the role definitions from a `config.yml`, and a CI checkout has none.

Key sections:
- `organization_roles` - Business hierarchy (Owner, Distributor, Reseller, Customer)
- `user_roles` - Technical capabilities (Admin, Support, Backoffice, Reader, plus Staff and Owner for the Owner organization). `Owner` is the
  break-glass role of the bootstrap `owner` account: `sync init` creates it and
  assigns it, `sync sync` gives it its permissions, and the backend never
  offers it through `GET /api/roles`
- `resources` - API resources and actions
- `third_party_apps` - External application access control, plus the consent
  page icons in `configs/apps/` (optional, see
  [`configs/apps/README.md`](configs/apps/README.md)). `access_control` is the
  role filter the portal applies; `access_control.idp_enforced: true` also asks
  the backend to mirror its organization dimension into Logto app-level access
  control, so the application refuses at sign-in any organization the portal
  would not offer it to (`false` keeps Logto disabled, omitted leaves Logto
  alone). The backend applies it after organization changes, periodically and
  on `POST /third-party-applications/reconcile-access`. Enable it one
  application at a time, checking the dry run first.
- `sign_in_experience` - Branding, colors, sign-in methods (optional)
- `connectors` - SMTP email connector for password reset (optional)

## Development

### Development Commands
```bash
# Setup development environment
make dev-setup

# Build and run
make build
make run init
make run sync

# Code quality
make fmt
make lint

# Testing
make test
make test-coverage

# Test specific package
go test ./internal/config
```

## CI/CD Integration

```bash
# JSON output for automation
./build/sync init --output json | jq '.backend_app.environment_vars'

# Extract environment variables directly
./build/sync init --output json | jq -r '.backend_app.environment_vars | to_entries[] | "\(.key)=\(.value)"' > backend/.env

# Use different environment files
./build/sync sync --env-file .env.production --dry-run
```

## Project Structure
```
sync/
├── cmd/sync/           # CLI entry point
├── internal/
│   ├── cli/            # Command implementations
│   ├── client/         # Logto API client
│   ├── config/         # Configuration loading
│   ├── logger/         # Structured logging
│   └── sync/           # Synchronization engine
├── configs/            # Example configurations
└── Makefile           # Build automation
```

## Related
- [openapi.yaml](../backend/openapi.yaml) - API specification
- [Backend](../backend/README.md) - API server
- [Collect](../collect/README.md) - Collect server
- [Project Overview](../README.md) - Main documentation