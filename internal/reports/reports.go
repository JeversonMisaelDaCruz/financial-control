package reports

import (
	"context"
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"time"

	"financial-control/internal/csvsafe"
)

type MonthlyPoint struct {
	Month        string `json:"month"`
	IncomeCents  int64  `json:"income_cents"`
	ExpenseCents int64  `json:"expense_cents"`
	BalanceCents int64  `json:"balance_cents"`
}

type TopExpense struct {
	ID           string `json:"id"`
	Description  string `json:"description"`
	CategoryName string `json:"category_name"`
	OriginCode   string `json:"origin_code"`
	Date         string `json:"date"`
	AmountCents  int64  `json:"amount_cents"`
}

type CategoryTotal struct {
	CategoryID   int64   `json:"category_id"`
	CategoryName string  `json:"category_name"`
	TotalCents   int64   `json:"total_cents"`
	Percent      float64 `json:"percent"`
}

type OriginComparison struct {
	OriginCode            string `json:"origin_code"`
	IncomeCents           int64  `json:"income_cents"`
	ExpenseCents          int64  `json:"expense_cents"`
	RealizedBalanceCents  int64  `json:"realized_balance_cents"`
	ProjectedBalanceCents int64  `json:"projected_balance_cents"`
}

type Report struct {
	Month       string             `json:"month"`
	Origin      string             `json:"origin"`
	Monthly     []MonthlyPoint     `json:"monthly"`
	TopExpenses []TopExpense       `json:"top_expenses"`
	Categories  []CategoryTotal    `json:"categories"`
	Comparison  []OriginComparison `json:"comparison"`
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Get(ctx context.Context, month string, origin string) (Report, error) {
	if _, err := time.Parse("2006-01", month); err != nil {
		return Report{}, fmt.Errorf("mês inválido")
	}
	if origin == "" {
		origin = "all"
	}
	if origin != "all" && origin != "cpf" && origin != "cnpj" {
		return Report{}, fmt.Errorf("origem inválida")
	}

	monthly, err := s.monthly(ctx, month, origin)
	if err != nil {
		return Report{}, err
	}
	topExpenses, err := s.topExpenses(ctx, month, origin)
	if err != nil {
		return Report{}, err
	}
	categories, err := s.categories(ctx, month, origin)
	if err != nil {
		return Report{}, err
	}
	comparison, err := s.comparison(ctx, month)
	if err != nil {
		return Report{}, err
	}
	return Report{Month: month, Origin: origin, Monthly: monthly, TopExpenses: topExpenses, Categories: categories, Comparison: comparison}, nil
}

func (s *Store) monthly(ctx context.Context, month string, origin string) ([]MonthlyPoint, error) {
	firstMonth := shiftMonth(month, -11)
	query := `
		SELECT substr(realized_date, 1, 7),
			COALESCE(SUM(CASE WHEN type = 'income' THEN realized_amount_cents ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type = 'expense' THEN realized_amount_cents ELSE 0 END), 0)
		FROM transactions
		WHERE deleted_at IS NULL AND status = 'realized' AND substr(realized_date, 1, 7) BETWEEN ? AND ?`
	args := []any{firstMonth, month}
	if origin != "all" {
		query += ` AND origin_code = ?`
		args = append(args, origin)
	}
	query += ` GROUP BY substr(realized_date, 1, 7) ORDER BY 1`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := map[string]MonthlyPoint{}
	for rows.Next() {
		var point MonthlyPoint
		if err := rows.Scan(&point.Month, &point.IncomeCents, &point.ExpenseCents); err != nil {
			return nil, err
		}
		point.BalanceCents = point.IncomeCents - point.ExpenseCents
		values[point.Month] = point
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	points := []MonthlyPoint{}
	for current := firstMonth; current <= month; current = shiftMonth(current, 1) {
		point, ok := values[current]
		if !ok {
			point = MonthlyPoint{Month: current}
		}
		points = append(points, point)
	}
	return points, nil
}

func (s *Store) topExpenses(ctx context.Context, month string, origin string) ([]TopExpense, error) {
	query := `
		SELECT t.id, t.description, c.name, t.origin_code, t.realized_date, t.realized_amount_cents
		FROM transactions t JOIN categories c ON c.id = t.category_id
		WHERE t.deleted_at IS NULL AND t.status = 'realized' AND t.type = 'expense' AND substr(t.realized_date, 1, 7) = ?`
	args := []any{month}
	if origin != "all" {
		query += ` AND t.origin_code = ?`
		args = append(args, origin)
	}
	query += ` ORDER BY t.realized_amount_cents DESC LIMIT 10`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []TopExpense{}
	for rows.Next() {
		var item TopExpense
		if err := rows.Scan(&item.ID, &item.Description, &item.CategoryName, &item.OriginCode, &item.Date, &item.AmountCents); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) categories(ctx context.Context, month string, origin string) ([]CategoryTotal, error) {
	query := `
		SELECT c.id, c.name, SUM(t.realized_amount_cents)
		FROM transactions t JOIN categories c ON c.id = t.category_id
		WHERE t.deleted_at IS NULL AND t.status = 'realized' AND t.type = 'expense' AND substr(t.realized_date, 1, 7) = ?`
	args := []any{month}
	if origin != "all" {
		query += ` AND t.origin_code = ?`
		args = append(args, origin)
	}
	query += ` GROUP BY c.id, c.name ORDER BY SUM(t.realized_amount_cents) DESC`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []CategoryTotal{}
	var total int64
	for rows.Next() {
		var item CategoryTotal
		if err := rows.Scan(&item.CategoryID, &item.CategoryName, &item.TotalCents); err != nil {
			return nil, err
		}
		total += item.TotalCents
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range items {
		if total > 0 {
			items[i].Percent = float64(items[i].TotalCents) / float64(total) * 100
		}
	}
	return items, nil
}

func (s *Store) comparison(ctx context.Context, month string) ([]OriginComparison, error) {
	items := []OriginComparison{}
	for _, origin := range []string{"cpf", "cnpj"} {
		query := `
			SELECT
				COALESCE(SUM(CASE WHEN status = 'realized' AND type = 'income' THEN realized_amount_cents ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN status = 'realized' AND type = 'expense' THEN realized_amount_cents ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN status = 'pending' AND type = 'income' THEN expected_amount_cents ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN status = 'pending' AND type = 'expense' THEN expected_amount_cents ELSE 0 END), 0)
			FROM transactions
			WHERE deleted_at IS NULL AND origin_code = ? AND (
				(status = 'realized' AND substr(realized_date, 1, 7) = ?)
				OR (status = 'pending' AND substr(expected_date, 1, 7) = ?)
			)`
		var income, expense, pendingIncome, pendingExpense int64
		if err := s.db.QueryRowContext(ctx, query, origin, month, month).Scan(&income, &expense, &pendingIncome, &pendingExpense); err != nil {
			return nil, err
		}
		realizedBalance := income - expense
		items = append(items, OriginComparison{
			OriginCode:            origin,
			IncomeCents:           income,
			ExpenseCents:          expense,
			RealizedBalanceCents:  realizedBalance,
			ProjectedBalanceCents: realizedBalance + pendingIncome - pendingExpense,
		})
	}
	return items, nil
}

func (s *Store) WriteCSV(ctx context.Context, month string, origin string, output io.Writer) error {
	report, err := s.Get(ctx, month, origin)
	if err != nil {
		return err
	}
	if _, err := output.Write([]byte("\xEF\xBB\xBF")); err != nil {
		return err
	}
	writer := csv.NewWriter(output)
	writer.Comma = ';'
	write := func(values ...string) error { return writer.Write(values) }

	if err := write("Evolução mensal"); err != nil {
		return err
	}
	if err := write("Mês", "Receitas", "Despesas", "Saldo"); err != nil {
		return err
	}
	for _, item := range report.Monthly {
		if err := write(item.Month, centsText(item.IncomeCents), centsText(item.ExpenseCents), centsText(item.BalanceCents)); err != nil {
			return err
		}
	}
	if err := write(); err != nil {
		return err
	}
	if err := write("Maiores despesas"); err != nil {
		return err
	}
	if err := write("Descrição", "Categoria", "Origem", "Data", "Valor"); err != nil {
		return err
	}
	for _, item := range report.TopExpenses {
		if err := write(csvsafe.Text(item.Description), csvsafe.Text(item.CategoryName), item.OriginCode, item.Date, centsText(item.AmountCents)); err != nil {
			return err
		}
	}
	if err := write(); err != nil {
		return err
	}
	if err := write("Categorias dominantes"); err != nil {
		return err
	}
	if err := write("Categoria", "Total", "Percentual"); err != nil {
		return err
	}
	for _, item := range report.Categories {
		if err := write(csvsafe.Text(item.CategoryName), centsText(item.TotalCents), fmt.Sprintf("%.2f%%", item.Percent)); err != nil {
			return err
		}
	}
	if err := write(); err != nil {
		return err
	}
	if err := write("Comparação CPF x CNPJ"); err != nil {
		return err
	}
	if err := write("Origem", "Receitas", "Despesas", "Saldo realizado", "Saldo projetado"); err != nil {
		return err
	}
	for _, item := range report.Comparison {
		if err := write(item.OriginCode, centsText(item.IncomeCents), centsText(item.ExpenseCents), centsText(item.RealizedBalanceCents), centsText(item.ProjectedBalanceCents)); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func centsText(value int64) string {
	if value < 0 {
		return "-" + centsText(-value)
	}
	return fmt.Sprintf("%d,%02d", value/100, value%100)
}

func shiftMonth(month string, delta int) string {
	parsed, err := time.Parse("2006-01", month)
	if err != nil {
		return month
	}
	return parsed.AddDate(0, delta, 0).Format("2006-01")
}
