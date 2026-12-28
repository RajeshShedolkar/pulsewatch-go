## Database Migrations

PulseWatch uses PostgreSQL and [golang-migrate](https://github.com/golang-migrate/migrate) to manage database schema changes.

### 1. Start Database

Start PostgreSQL using Docker Compose:

```bash
docker compose up -d postgres
```

Verify the container:

```bash
docker compose ps
```

### 2. Install Migration CLI

On macOS, install `golang-migrate` using Homebrew:

```bash
brew install golang-migrate
```

Verify installation:

```bash
migrate -version
```

### 3. Migration File Structure

Migration files are stored in the `migrations/` directory.

```text
migrations/
├── 000001_create_monitors.up.sql
├── 000001_create_monitors.down.sql
├── 000002_create_checks.up.sql
└── 000002_create_checks.down.sql
```

- `.up.sql` – Applies database schema changes.
- `.down.sql` – Reverts the corresponding schema changes.

### 4. Configure Database Connection

Set the PostgreSQL connection string:

```bash
export DATABASE_URL="postgres://pulsewatch:pulsewatch@localhost:5432/pulsewatch?sslmode=disable"
```

### 5. Run Migrations

Apply all pending migrations:

```bash
migrate -path ./migrations -database "$DATABASE_URL" up
```

### 6. Rollback Migration

Rollback the most recent migration:

```bash
migrate -path ./migrations -database "$DATABASE_URL" down 1
```

### 7. Check Migration Version

```bash
migrate -path ./migrations -database "$DATABASE_URL" version
```

### 8. Verify Database Tables

Connect to PostgreSQL:

```bash
docker compose exec postgres psql -U pulsewatch -d pulsewatch
```

List database tables:

```sql
\dt
```

Check migration status:

```sql
SELECT * FROM schema_migrations;
```

### Important Notes

- Always create both `.up.sql` and `.down.sql` files for every migration.
- Never modify an already-applied migration in a shared environment.
- Create a new migration whenever the database schema changes.
- Ensure PostgreSQL is running before executing migrations.
