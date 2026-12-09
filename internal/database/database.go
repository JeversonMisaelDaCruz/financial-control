package database

import (
	"context"
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

const schemaMigration = `
CREATE TABLE IF NOT EXISTS schema_migrations (
	id INTEGER PRIMARY KEY,
	applied_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS origins (
	code TEXT PRIMARY KEY CHECK (code IN ('cpf', 'cnpj')),
	name TEXT NOT NULL,
	initial_balance_cents INTEGER NOT NULL DEFAULT 0 CHECK (initial_balance_cents >= 0)
);

CREATE TABLE IF NOT EXISTS categories (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE COLLATE NOCASE,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS recurrence_templates (
	id TEXT PRIMARY KEY,
	origin_code TEXT NOT NULL REFERENCES origins(code),
	type TEXT NOT NULL CHECK (type IN ('income', 'expense')),
	description TEXT NOT NULL,
	category_id INTEGER NOT NULL REFERENCES categories(id),
	expected_amount_cents INTEGER NOT NULL CHECK (expected_amount_cents > 0),
	day_of_month INTEGER NOT NULL CHECK (day_of_month BETWEEN 1 AND 31),
	start_month TEXT NOT NULL,
	end_month TEXT,
	active INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1)),
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS transactions (
	id TEXT PRIMARY KEY,
	origin_code TEXT NOT NULL REFERENCES origins(code),
	type TEXT NOT NULL CHECK (type IN ('income', 'expense')),
	class TEXT NOT NULL CHECK (class IN ('fixed', 'variable')),
	category_id INTEGER NOT NULL REFERENCES categories(id),
	description TEXT NOT NULL,
	expected_amount_cents INTEGER NOT NULL CHECK (expected_amount_cents > 0),
	expected_date TEXT NOT NULL,
	realized_amount_cents INTEGER CHECK (realized_amount_cents IS NULL OR realized_amount_cents > 0),
	realized_date TEXT,
	status TEXT NOT NULL CHECK (status IN ('pending', 'realized')),
	recurrence_id TEXT REFERENCES recurrence_templates(id),
	recurrence_month TEXT,
	deleted_at TEXT,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	UNIQUE (recurrence_id, recurrence_month),
	CHECK ((status = 'realized' AND realized_amount_cents IS NOT NULL AND realized_date IS NOT NULL) OR (status = 'pending' AND realized_amount_cents IS NULL AND realized_date IS NULL))
);

CREATE INDEX IF NOT EXISTS idx_transactions_reporting ON transactions(deleted_at, status, origin_code);
CREATE INDEX IF NOT EXISTS idx_transactions_realized_date ON transactions(realized_date);
CREATE INDEX IF NOT EXISTS idx_transactions_expected_date ON transactions(expected_date);
CREATE INDEX IF NOT EXISTS idx_transactions_category ON transactions(category_id);
CREATE INDEX IF NOT EXISTS idx_transactions_recurrence ON transactions(recurrence_id, recurrence_month);

INSERT INTO origins (code, name)
VALUES ('cpf', 'CPF'), ('cnpj', 'CNPJ')
ON CONFLICT (code) DO NOTHING;

INSERT INTO schema_migrations (id, applied_at)
VALUES (1, strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS budgets (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	month TEXT NOT NULL,
	category_id INTEGER NOT NULL REFERENCES categories(id),
	origin_code TEXT NOT NULL CHECK (origin_code IN ('all', 'cpf', 'cnpj')),
	limit_cents INTEGER NOT NULL CHECK (limit_cents > 0),
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	UNIQUE (month, category_id, origin_code)
);

CREATE TABLE IF NOT EXISTS savings_goals (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	month TEXT NOT NULL,
	origin_code TEXT NOT NULL CHECK (origin_code IN ('all', 'cpf', 'cnpj')),
	target_cents INTEGER NOT NULL CHECK (target_cents > 0),
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	UNIQUE (month, origin_code)
);

CREATE INDEX IF NOT EXISTS idx_budgets_month_origin ON budgets(month, origin_code, category_id);
CREATE INDEX IF NOT EXISTS idx_goals_month_origin ON savings_goals(month, origin_code);

INSERT INTO schema_migrations (id, applied_at)
VALUES (2, strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
ON CONFLICT (id) DO NOTHING;

INSERT INTO schema_migrations (id, applied_at)
VALUES (3, strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
ON CONFLICT (id) DO NOTHING;
`

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("abrir SQLite: %w", err)
	}
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(`PRAGMA busy_timeout = 5000`); err != nil {
		db.Close()
		return nil, fmt.Errorf("configurar busy_timeout: %w", err)
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		db.Close()
		return nil, fmt.Errorf("ativar chaves estrangeiras: %w", err)
	}
	if _, err := db.Exec(`PRAGMA journal_mode = WAL`); err != nil {
		db.Close()
		return nil, fmt.Errorf("ativar WAL: %w", err)
	}
	if _, err := db.Exec(`PRAGMA synchronous = NORMAL`); err != nil {
		db.Close()
		return nil, fmt.Errorf("configurar synchronous: %w", err)
	}

	if err := Migrate(context.Background(), db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar migração: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, schemaMigration); err != nil {
		return fmt.Errorf("aplicar migração inicial: %w", err)
	}
	return tx.Commit()
}
