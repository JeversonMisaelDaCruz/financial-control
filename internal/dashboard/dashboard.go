package dashboard

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type MonthlyPoint struct {
	Month                string `json:"month"`
	RealizedIncomeCents  int64  `json:"realized_income_cents"`
	RealizedExpenseCents int64  `json:"realized_expense_cents"`
}

type Dashboard struct {
	Month                   string         `json:"month"`
	Origin                  string         `json:"origin"`
	RealizedIncomeCents     int64          `json:"realized_income_cents"`
	RealizedExpenseCents    int64          `json:"realized_expense_cents"`
	RealizedBalanceCents    int64          `json:"realized_balance_cents"`
	PendingIncomeCents      int64          `json:"pending_income_cents"`
	PendingExpenseCents     int64          `json:"pending_expense_cents"`
	ProjectedBalanceCents   int64          `json:"projected_balance_cents"`
	AccumulatedBalanceCents int64          `json:"accumulated_balance_cents"`
	Monthly                 []MonthlyPoint `json:"monthly"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Get(ctx context.Context, month string, origin string) (Dashboard, error) {
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	if _, err := time.Parse("2006-01", month); err != nil {
		return Dashboard{}, fmt.Errorf("mês inválido")
	}
	if origin == "" {
		origin = "all"
	}
	originCode := ""
	if origin != "all" {
		originCode = origin
		if originCode != "cpf" && originCode != "cnpj" {
			return Dashboard{}, fmt.Errorf("origem inválida")
		}
	}

	realizedIncome, realizedExpense, err := s.monthTotals(ctx, month, originCode, "realized")
	if err != nil {
		return Dashboard{}, err
	}
	pendingIncome, pendingExpense, err := s.monthTotals(ctx, month, originCode, "pending")
	if err != nil {
		return Dashboard{}, err
	}
	accumulated, err := s.accumulatedBalance(ctx, month, originCode)
	if err != nil {
		return Dashboard{}, err
	}
	monthly, err := s.monthlySeries(ctx, month, originCode)
	if err != nil {
		return Dashboard{}, err
	}

	realizedBalance := realizedIncome - realizedExpense
	return Dashboard{
		Month:                   month,
		Origin:                  origin,
		RealizedIncomeCents:     realizedIncome,
		RealizedExpenseCents:    realizedExpense,
		RealizedBalanceCents:    realizedBalance,
		PendingIncomeCents:      pendingIncome,
		PendingExpenseCents:     pendingExpense,
		ProjectedBalanceCents:   realizedBalance + pendingIncome - pendingExpense,
		AccumulatedBalanceCents: accumulated,
		Monthly:                 monthly,
	}, nil
}

func (s *Store) monthTotals(ctx context.Context, month string, originCode string, status string) (int64, int64, error) {
	dateColumn := "expected_date"
	amountColumn := "expected_amount_cents"
	if status == "realized" {
		dateColumn = "realized_date"
		amountColumn = "realized_amount_cents"
	}
	query := fmt.Sprintf(`
		SELECT
			COALESCE(SUM(CASE WHEN type = 'income' THEN %s ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type = 'expense' THEN %s ELSE 0 END), 0)
		FROM transactions
		WHERE deleted_at IS NULL AND status = ? AND substr(%s, 1, 7) = ?`, amountColumn, amountColumn, dateColumn)
	args := []any{status, month}
	if originCode != "" {
		query += ` AND origin_code = ?`
		args = append(args, originCode)
	}

	var income int64
	var expense int64
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&income, &expense); err != nil {
		return 0, 0, fmt.Errorf("calcular totais: %w", err)
	}
	return income, expense, nil
}

func (s *Store) accumulatedBalance(ctx context.Context, month string, originCode string) (int64, error) {
	query := `
		SELECT COALESCE((
			SELECT SUM(initial_balance_cents)
			FROM origins
			WHERE (? = '' OR code = ?)
		), 0) + COALESCE(SUM(CASE WHEN type = 'income' THEN realized_amount_cents ELSE 0 END), 0) - COALESCE(SUM(CASE WHEN type = 'expense' THEN realized_amount_cents ELSE 0 END), 0)
		FROM transactions
		WHERE deleted_at IS NULL AND status = 'realized' AND realized_date <= ?`
	args := []any{originCode, originCode, month + "-31"}
	if originCode != "" {
		query += ` AND origin_code = ?`
		args = append(args, originCode)
	}

	var balance int64
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&balance); err != nil {
		return 0, fmt.Errorf("calcular saldo acumulado: %w", err)
	}
	return balance, nil
}

func (s *Store) monthlySeries(ctx context.Context, month string, originCode string) ([]MonthlyPoint, error) {
	firstMonth := shiftMonth(month, -5)
	query := `
		SELECT substr(realized_date, 1, 7),
			COALESCE(SUM(CASE WHEN type = 'income' THEN realized_amount_cents ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type = 'expense' THEN realized_amount_cents ELSE 0 END), 0)
		FROM transactions
		WHERE deleted_at IS NULL AND status = 'realized' AND substr(realized_date, 1, 7) BETWEEN ? AND ?`
	args := []any{firstMonth, month}
	if originCode != "" {
		query += ` AND origin_code = ?`
		args = append(args, originCode)
	}
	query += ` GROUP BY substr(realized_date, 1, 7) ORDER BY 1`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("consultar série mensal: %w", err)
	}
	defer rows.Close()

	values := map[string]MonthlyPoint{}
	for rows.Next() {
		var point MonthlyPoint
		if err := rows.Scan(&point.Month, &point.RealizedIncomeCents, &point.RealizedExpenseCents); err != nil {
			return nil, fmt.Errorf("ler ponto mensal: %w", err)
		}
		values[point.Month] = point
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	series := []MonthlyPoint{}
	for current := firstMonth; current <= month; current = shiftMonth(current, 1) {
		point, ok := values[current]
		if !ok {
			point = MonthlyPoint{Month: current}
		}
		series = append(series, point)
	}
	return series, nil
}

func shiftMonth(month string, delta int) string {
	parsed, err := time.Parse("2006-01", month)
	if err != nil {
		return month
	}
	return parsed.AddDate(0, delta, 0).Format("2006-01")
}
