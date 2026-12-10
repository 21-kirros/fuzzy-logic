package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"lab3/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepo(db *pgxpool.Pool) *PostgresRepo {
	return &PostgresRepo{db: db}
}

func (r *PostgresRepo) Migrate(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS variables (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL UNIQUE,
		range_start DOUBLE PRECISION NOT NULL DEFAULT 0,
		range_end DOUBLE PRECISION NOT NULL DEFAULT 100,
		is_output BOOLEAN NOT NULL DEFAULT FALSE
	);

	ALTER TABLE variables ADD COLUMN IF NOT EXISTS range_start DOUBLE PRECISION NOT NULL DEFAULT 0;
	ALTER TABLE variables ADD COLUMN IF NOT EXISTS range_end DOUBLE PRECISION NOT NULL DEFAULT 100;
	ALTER TABLE variables ADD COLUMN IF NOT EXISTS is_output BOOLEAN NOT NULL DEFAULT FALSE;

	CREATE TABLE IF NOT EXISTS fuzzy_terms (
		id SERIAL PRIMARY KEY,
		variable_id INT NOT NULL REFERENCES variables(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		func_type TEXT NOT NULL DEFAULT 'trapezoid',
		params JSONB NOT NULL
	);

	CREATE TABLE IF NOT EXISTS fuzzy_rules (
		id SERIAL PRIMARY KEY,
		raw_expression TEXT NOT NULL,
		parsed_json JSONB NOT NULL
	);
	`
	_, err := r.db.Exec(ctx, query)
	return err
}

func (r *PostgresRepo) CreateVariable(ctx context.Context, name string, start, end float64, isOutput bool) (domain.Variable, error) {
	var v domain.Variable
	err := r.db.QueryRow(ctx, `
		INSERT INTO variables (name, range_start, range_end, is_output)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, range_start, range_end, is_output
	`, name, start, end, isOutput).Scan(&v.ID, &v.Name, &v.RangeStart, &v.RangeEnd, &v.IsOutput)
	return v, err
}

func (r *PostgresRepo) DeleteVariable(ctx context.Context, id int) error {
	res, err := r.db.Exec(ctx, `DELETE FROM variables WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("переменная с id=%d не найдена", id)
	}
	return nil
}

func (r *PostgresRepo) CreateTerm(ctx context.Context, varID int, name, funcType string, params []float64) (domain.Term, error) {
	rawParams, err := json.Marshal(params)
	if err != nil {
		return domain.Term{}, err
	}
	var t domain.Term
	var rawOut []byte
	err = r.db.QueryRow(ctx, `
		INSERT INTO fuzzy_terms (variable_id, name, func_type, params)
		VALUES ($1, $2, $3, $4::jsonb)
		RETURNING id, variable_id, name, func_type, params
	`, varID, name, funcType, string(rawParams)).Scan(&t.ID, &t.VariableID, &t.Name, &t.FuncType, &rawOut)
	if err != nil {
		return domain.Term{}, err
	}
	if err := json.Unmarshal(rawOut, &t.Params); err != nil {
		return domain.Term{}, err
	}
	return t, nil
}

func (r *PostgresRepo) DeleteTerm(ctx context.Context, termID int) error {
	res, err := r.db.Exec(ctx, `DELETE FROM fuzzy_terms WHERE id = $1`, termID)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("терм с id=%d не найден", termID)
	}
	return nil
}

func (r *PostgresRepo) ListVariablesWithTerms(ctx context.Context) ([]domain.Variable, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, range_start, range_end, is_output
		FROM variables
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vars := make([]domain.Variable, 0)
	varMap := make(map[int]int)
	for rows.Next() {
		var v domain.Variable
		if err := rows.Scan(&v.ID, &v.Name, &v.RangeStart, &v.RangeEnd, &v.IsOutput); err != nil {
			return nil, err
		}
		v.Terms = make([]domain.Term, 0)
		varMap[v.ID] = len(vars)
		vars = append(vars, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tRows, err := r.db.Query(ctx, `
		SELECT id, variable_id, name, func_type, params
		FROM fuzzy_terms
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer tRows.Close()

	for tRows.Next() {
		var t domain.Term
		var rawParams []byte
		if err := tRows.Scan(&t.ID, &t.VariableID, &t.Name, &t.FuncType, &rawParams); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(rawParams, &t.Params); err != nil {
			return nil, err
		}
		if idx, ok := varMap[t.VariableID]; ok {
			vars[idx].Terms = append(vars[idx].Terms, t)
		}
	}
	return vars, tRows.Err()
}

func (r *PostgresRepo) CreateRule(ctx context.Context, rawExpr string, parsed domain.ParsedFuzzyRule) (domain.FuzzyRule, error) {
	rawJSON, err := json.Marshal(parsed)
	if err != nil {
		return domain.FuzzyRule{}, err
	}
	var rule domain.FuzzyRule
	var outJSON []byte
	err = r.db.QueryRow(ctx, `
		INSERT INTO fuzzy_rules (raw_expression, parsed_json)
		VALUES ($1, $2::jsonb)
		RETURNING id, raw_expression, parsed_json
	`, rawExpr, string(rawJSON)).Scan(&rule.ID, &rule.RawExpression, &outJSON)
	if err != nil {
		return domain.FuzzyRule{}, err
	}
	if err := json.Unmarshal(outJSON, &rule.Parsed); err != nil {
		return domain.FuzzyRule{}, err
	}
	return rule, nil
}

func (r *PostgresRepo) DeleteRule(ctx context.Context, ruleID int) error {
	res, err := r.db.Exec(ctx, `DELETE FROM fuzzy_rules WHERE id = $1`, ruleID)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("правило с id=%d не найдено", ruleID)
	}
	return nil
}

func (r *PostgresRepo) ListRules(ctx context.Context) ([]domain.FuzzyRule, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, raw_expression, parsed_json
		FROM fuzzy_rules
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rules := make([]domain.FuzzyRule, 0)
	for rows.Next() {
		var rule domain.FuzzyRule
		var rawJSON []byte
		if err := rows.Scan(&rule.ID, &rule.RawExpression, &rawJSON); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(rawJSON, &rule.Parsed); err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}
