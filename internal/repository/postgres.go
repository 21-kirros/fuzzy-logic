package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"lab3/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepo(pool *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{pool: pool}
}

func (r *PostgresRepo) Migrate(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS variables (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL UNIQUE
	);
	CREATE TABLE IF NOT EXISTS variable_values (
		id SERIAL PRIMARY KEY,
		variable_id INT NOT NULL REFERENCES variables(id) ON DELETE CASCADE,
		text_value TEXT NOT NULL DEFAULT '',
		num_value DOUBLE PRECISION
	);
	CREATE TABLE IF NOT EXISTS actions (
		id SERIAL PRIMARY KEY,
		description TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS rules (
		id SERIAL PRIMARY KEY,
		raw_expression TEXT NOT NULL,
		parsed_json JSONB NOT NULL
	);`
	_, err := r.pool.Exec(ctx, query)
	return err
}

// --- Variables ---

func (r *PostgresRepo) CreateVariable(ctx context.Context, name string) (domain.Variable, error) {
	var v domain.Variable
	err := r.pool.QueryRow(ctx, `INSERT INTO variables (name) VALUES ($1) RETURNING id, name`, name).Scan(&v.ID, &v.Name)
	return v, err
}

func (r *PostgresRepo) ListVariables(ctx context.Context) ([]domain.Variable, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name FROM variables ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []domain.Variable
	for rows.Next() {
		var v domain.Variable
		if err := rows.Scan(&v.ID, &v.Name); err != nil {
			return nil, err
		}
		res = append(res, v)
	}
	return res, rows.Err()
}

// --- Variable Values ---

func (r *PostgresRepo) CreateValue(ctx context.Context, val domain.VariableValue) (domain.VariableValue, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO variable_values (variable_id, text_value, num_value) VALUES ($1, $2, $3) RETURNING id`,
		val.VariableID, val.TextValue, val.NumValue,
	).Scan(&val.ID)
	return val, err
}

func (r *PostgresRepo) ListValuesByVariable(ctx context.Context, varID int) ([]domain.VariableValue, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, variable_id, text_value, num_value FROM variable_values WHERE variable_id = $1 ORDER BY id`, varID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []domain.VariableValue
	for rows.Next() {
		var v domain.VariableValue
		if err := rows.Scan(&v.ID, &v.VariableID, &v.TextValue, &v.NumValue); err != nil {
			return nil, err
		}
		res = append(res, v)
	}
	return res, rows.Err()
}

func (r *PostgresRepo) ListAllValues(ctx context.Context) ([]domain.VariableValue, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, variable_id, text_value, num_value FROM variable_values ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []domain.VariableValue
	for rows.Next() {
		var v domain.VariableValue
		if err := rows.Scan(&v.ID, &v.VariableID, &v.TextValue, &v.NumValue); err != nil {
			return nil, err
		}
		res = append(res, v)
	}
	return res, rows.Err()
}

func (r *PostgresRepo) DeleteValue(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM variable_values WHERE id = $1`, id)
	return err
}

// --- Actions ---

func (r *PostgresRepo) CreateAction(ctx context.Context, desc string) (domain.Action, error) {
	var a domain.Action
	err := r.pool.QueryRow(ctx, `INSERT INTO actions (description) VALUES ($1) RETURNING id, description`, desc).Scan(&a.ID, &a.Description)
	return a, err
}

func (r *PostgresRepo) ListActions(ctx context.Context) ([]domain.Action, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, description FROM actions ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []domain.Action
	for rows.Next() {
		var a domain.Action
		if err := rows.Scan(&a.ID, &a.Description); err != nil {
			return nil, err
		}
		res = append(res, a)
	}
	return res, rows.Err()
}

func (r *PostgresRepo) DeleteAction(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM actions WHERE id = $1`, id)
	return err
}

// --- Rules ---

func (r *PostgresRepo) CreateRule(ctx context.Context, raw string, parsed domain.ParsedRule) (domain.Rule, error) {
	data, err := json.Marshal(parsed)
	if err != nil {
		return domain.Rule{}, err
	}
	var rule domain.Rule
	rule.RawExpression = raw
	rule.Parsed = parsed
	err = r.pool.QueryRow(ctx,
		`INSERT INTO rules (raw_expression, parsed_json) VALUES ($1, $2) RETURNING id`,
		raw, data,
	).Scan(&rule.ID)
	return rule, err
}

func (r *PostgresRepo) ListRules(ctx context.Context) ([]domain.Rule, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, raw_expression, parsed_json FROM rules ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []domain.Rule
	for rows.Next() {
		var rule domain.Rule
		var rawJSON []byte
		if err := rows.Scan(&rule.ID, &rule.RawExpression, &rawJSON); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(rawJSON, &rule.Parsed); err != nil {
			return nil, fmt.Errorf("unmarshal rule %d: %w", rule.ID, err)
		}
		res = append(res, rule)
	}
	return res, rows.Err()
}

func (r *PostgresRepo) DeleteRule(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM rules WHERE id = $1`, id)
	return err
}
