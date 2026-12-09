package planning

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrNotFound = errors.New("registro não encontrado")

type FieldErrors map[string]string

func (e FieldErrors) Error() string {
	return "dados inválidos"
}

type Budget struct {
	ID           int64  `json:"id"`
	Month        string `json:"month"`
	CategoryID   int64  `json:"category_id"`
	CategoryName string `json:"category_name"`
	OriginCode   string `json:"origin_code"`
	LimitCents   int64  `json:"limit_cents"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

type SavingsGoal struct {
	ID          int64  `json:"id"`
	Month       string `json:"month"`
	OriginCode  string `json:"origin_code"`
	TargetCents int64  `json:"target_cents"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type BudgetInput struct {
	Month      string `json:"month"`
	CategoryID int64  `json:"category_id"`
	OriginCode string `json:"origin_code"`
	LimitCents int64  `json:"limit_cents"`
}

type GoalInput struct {
	Month       string `json:"month"`
	OriginCode  string `json:"origin_code"`
	TargetCents int64  `json:"target_cents"`
}

type BudgetProgress struct {
	Budget
	ConsumedCents  int64   `json:"consumed_cents"`
	RemainingCents int64   `json:"remaining_cents"`
	Percent        float64 `json:"percent"`
	Status         string  `json:"status"`
}

type GoalProgress struct {
	SavingsGoal
	ProgressCents  int64 `json:"progress_cents"`
	RemainingCents int64 `json:"remaining_cents"`
	Achieved       bool  `json:"achieved"`
}

type Planning struct {
	Month   string           `json:"month"`
	Origin  string           `json:"origin"`
	Budgets []BudgetProgress `json:"budgets"`
	Goal    *GoalProgress    `json:"goal"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateBudget(ctx context.Context, input BudgetInput) (Budget, error) {
	input.OriginCode = strings.ToLower(strings.TrimSpace(input.OriginCode))
	if err := s.validateBudget(ctx, input); err != nil {
		return Budget{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO budgets (month, category_id, origin_code, limit_cents, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`, input.Month, input.CategoryID, input.OriginCode, input.LimitCents, now, now)
	if err != nil {
		if isUniqueError(err, "budgets") {
			return Budget{}, FieldErrors{"budget": "já existe um orçamento para esse mês, categoria e origem"}
		}
		return Budget{}, fmt.Errorf("criar orçamento: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Budget{}, err
	}
	return s.GetBudget(ctx, id)
}

func (s *Store) UpdateBudget(ctx context.Context, id int64, input BudgetInput) (Budget, error) {
	input.OriginCode = strings.ToLower(strings.TrimSpace(input.OriginCode))
	if err := s.validateBudget(ctx, input); err != nil {
		return Budget{}, err
	}
	result, err := s.db.ExecContext(ctx, `
		UPDATE budgets
		SET month = ?, category_id = ?, origin_code = ?, limit_cents = ?, updated_at = ?
		WHERE id = ?`, input.Month, input.CategoryID, input.OriginCode, input.LimitCents, time.Now().UTC().Format(time.RFC3339), id)
	if err != nil {
		if isUniqueError(err, "budgets") {
			return Budget{}, FieldErrors{"budget": "já existe um orçamento para esse mês, categoria e origem"}
		}
		return Budget{}, fmt.Errorf("atualizar orçamento: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected == 0 {
		return Budget{}, ErrNotFound
	}
	return s.GetBudget(ctx, id)
}

func (s *Store) DeleteBudget(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM budgets WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("excluir orçamento: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) GetBudget(ctx context.Context, id int64) (Budget, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT b.id, b.month, b.category_id, c.name, b.origin_code, b.limit_cents, b.created_at, b.updated_at
		FROM budgets b JOIN categories c ON c.id = b.category_id WHERE b.id = ?`, id)
	var budget Budget
	if err := row.Scan(&budget.ID, &budget.Month, &budget.CategoryID, &budget.CategoryName, &budget.OriginCode, &budget.LimitCents, &budget.CreatedAt, &budget.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Budget{}, ErrNotFound
		}
		return Budget{}, err
	}
	return budget, nil
}

func (s *Store) ListBudgets(ctx context.Context, month string, origin string) ([]Budget, error) {
	query := `
		SELECT b.id, b.month, b.category_id, c.name, b.origin_code, b.limit_cents, b.created_at, b.updated_at
		FROM budgets b JOIN categories c ON c.id = b.category_id WHERE b.month = ?`
	args := []any{month}
	if origin != "" && origin != "all" {
		query += ` AND b.origin_code = ?`
		args = append(args, origin)
	}
	query += ` ORDER BY c.name COLLATE NOCASE`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	budgets := []Budget{}
	for rows.Next() {
		var budget Budget
		if err := rows.Scan(&budget.ID, &budget.Month, &budget.CategoryID, &budget.CategoryName, &budget.OriginCode, &budget.LimitCents, &budget.CreatedAt, &budget.UpdatedAt); err != nil {
			return nil, err
		}
		budgets = append(budgets, budget)
	}
	return budgets, rows.Err()
}

func (s *Store) UpsertGoal(ctx context.Context, input GoalInput) (SavingsGoal, error) {
	input.OriginCode = strings.ToLower(strings.TrimSpace(input.OriginCode))
	if err := validateGoal(input); err != nil {
		return SavingsGoal{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO savings_goals (month, origin_code, target_cents, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (month, origin_code) DO UPDATE SET target_cents = excluded.target_cents, updated_at = excluded.updated_at`, input.Month, input.OriginCode, input.TargetCents, now, now)
	if err != nil {
		return SavingsGoal{}, fmt.Errorf("salvar meta: %w", err)
	}
	return s.GetGoal(ctx, input.Month, input.OriginCode)
}

func (s *Store) GetGoal(ctx context.Context, month string, origin string) (SavingsGoal, error) {
	var goal SavingsGoal
	err := s.db.QueryRowContext(ctx, `SELECT id, month, origin_code, target_cents, created_at, updated_at FROM savings_goals WHERE month = ? AND origin_code = ?`, month, origin).
		Scan(&goal.ID, &goal.Month, &goal.OriginCode, &goal.TargetCents, &goal.CreatedAt, &goal.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return SavingsGoal{}, ErrNotFound
	}
	return goal, err
}

func (s *Store) validateBudget(ctx context.Context, input BudgetInput) error {
	if err := validatePeriodOrigin(input.Month, input.OriginCode); err != nil {
		return err
	}
	if input.LimitCents <= 0 {
		return FieldErrors{"limit_cents": "deve ser maior que zero"}
	}
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM categories WHERE id = ?`, input.CategoryID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return FieldErrors{"category_id": "não existe"}
	}
	return nil
}

func validateGoal(input GoalInput) error {
	if err := validatePeriodOrigin(input.Month, input.OriginCode); err != nil {
		return err
	}
	if input.TargetCents <= 0 {
		return FieldErrors{"target_cents": "deve ser maior que zero"}
	}
	return nil
}

func validatePeriodOrigin(month string, origin string) error {
	if _, err := time.Parse("2006-01", month); err != nil {
		return FieldErrors{"month": "deve estar no formato AAAA-MM"}
	}
	origin = strings.ToLower(strings.TrimSpace(origin))
	if origin != "all" && origin != "cpf" && origin != "cnpj" {
		return FieldErrors{"origin_code": "deve ser all, cpf ou cnpj"}
	}
	return nil
}

func isUniqueError(err error, table string) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed: "+table)
}

func (s *Store) GetPlanning(ctx context.Context, month string, origin string) (Planning, error) {
	if origin == "" {
		origin = "all"
	}
	origin = strings.ToLower(strings.TrimSpace(origin))
	if err := validatePeriodOrigin(month, origin); err != nil {
		return Planning{}, err
	}
	budgets, err := s.ListBudgets(ctx, month, origin)
	if err != nil {
		return Planning{}, err
	}
	result := Planning{Month: month, Origin: origin, Budgets: []BudgetProgress{}}
	for _, budget := range budgets {
		consumed, err := s.consumedByBudget(ctx, budget)
		if err != nil {
			return Planning{}, err
		}
		percent := float64(consumed) / float64(budget.LimitCents) * 100
		status := "normal"
		if percent > 100 {
			status = "exceeded"
		} else if percent >= 80 {
			status = "attention"
		}
		result.Budgets = append(result.Budgets, BudgetProgress{
			Budget:         budget,
			ConsumedCents:  consumed,
			RemainingCents: budget.LimitCents - consumed,
			Percent:        percent,
			Status:         status,
		})
	}

	goal, err := s.GetGoal(ctx, month, origin)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Planning{}, err
	}
	if err == nil {
		income, expense, err := s.realizedTotals(ctx, month, goal.OriginCode)
		if err != nil {
			return Planning{}, err
		}
		progress := income - expense
		result.Goal = &GoalProgress{
			SavingsGoal:    goal,
			ProgressCents:  progress,
			RemainingCents: goal.TargetCents - progress,
			Achieved:       progress >= goal.TargetCents,
		}
	}
	return result, nil
}

func (s *Store) consumedByBudget(ctx context.Context, budget Budget) (int64, error) {
	query := `
		SELECT COALESCE(SUM(realized_amount_cents), 0)
		FROM transactions
		WHERE deleted_at IS NULL AND status = 'realized' AND type = 'expense'
			AND category_id = ? AND substr(realized_date, 1, 7) = ?`
	args := []any{budget.CategoryID, budget.Month}
	if budget.OriginCode != "all" {
		query += ` AND origin_code = ?`
		args = append(args, budget.OriginCode)
	}
	var consumed int64
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&consumed); err != nil {
		return 0, err
	}
	return consumed, nil
}

func (s *Store) realizedTotals(ctx context.Context, month string, origin string) (int64, int64, error) {
	query := `
		SELECT COALESCE(SUM(CASE WHEN type = 'income' THEN realized_amount_cents ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type = 'expense' THEN realized_amount_cents ELSE 0 END), 0)
		FROM transactions
		WHERE deleted_at IS NULL AND status = 'realized' AND substr(realized_date, 1, 7) = ?`
	args := []any{month}
	if origin != "all" {
		query += ` AND origin_code = ?`
		args = append(args, origin)
	}
	var income int64
	var expense int64
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&income, &expense); err != nil {
		return 0, 0, err
	}
	return income, expense, nil
}
