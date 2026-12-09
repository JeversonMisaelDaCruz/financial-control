package transactions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) ListOrigins(ctx context.Context) ([]Origin, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT code, name, initial_balance_cents FROM origins ORDER BY code`)
	if err != nil {
		return nil, fmt.Errorf("listar origens: %w", err)
	}
	defer rows.Close()

	origins := []Origin{}
	for rows.Next() {
		var origin Origin
		if err := rows.Scan(&origin.Code, &origin.Name, &origin.InitialBalanceCents); err != nil {
			return nil, fmt.Errorf("ler origem: %w", err)
		}
		origins = append(origins, origin)
	}
	return origins, rows.Err()
}

func (s *Store) UpdateOrigin(ctx context.Context, code string, initialBalanceCents int64) (Origin, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	if code != "cpf" && code != "cnpj" {
		return Origin{}, FieldErrors{"code": "deve ser cpf ou cnpj"}
	}
	if initialBalanceCents < 0 {
		return Origin{}, FieldErrors{"initial_balance_cents": "deve ser maior ou igual a zero"}
	}

	result, err := s.db.ExecContext(ctx, `UPDATE origins SET initial_balance_cents = ? WHERE code = ?`, initialBalanceCents, code)
	if err != nil {
		return Origin{}, fmt.Errorf("atualizar origem: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return Origin{}, fmt.Errorf("verificar origem atualizada: %w", err)
	}
	if affected == 0 {
		return Origin{}, ErrNotFound
	}

	return Origin{Code: code, Name: strings.ToUpper(code), InitialBalanceCents: initialBalanceCents}, nil
}

func (s *Store) ListCategories(ctx context.Context) ([]Category, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, created_at, updated_at FROM categories ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("listar categorias: %w", err)
	}
	defer rows.Close()

	categories := []Category{}
	for rows.Next() {
		var category Category
		if err := rows.Scan(&category.ID, &category.Name, &category.CreatedAt, &category.UpdatedAt); err != nil {
			return nil, fmt.Errorf("ler categoria: %w", err)
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}

func (s *Store) CreateCategory(ctx context.Context, name string) (Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Category{}, FieldErrors{"name": "é obrigatório"}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	result, err := s.db.ExecContext(ctx, `INSERT INTO categories (name, created_at, updated_at) VALUES (?, ?, ?)`, name, now, now)
	if err != nil {
		if isUniqueCategoryError(err) {
			return Category{}, FieldErrors{"name": "já está em uso"}
		}
		return Category{}, fmt.Errorf("criar categoria: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Category{}, fmt.Errorf("obter categoria criada: %w", err)
	}
	return Category{ID: id, Name: name, CreatedAt: now, UpdatedAt: now}, nil
}

func (s *Store) UpdateCategory(ctx context.Context, id int64, name string) (Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Category{}, FieldErrors{"name": "é obrigatório"}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	result, err := s.db.ExecContext(ctx, `UPDATE categories SET name = ?, updated_at = ? WHERE id = ?`, name, now, id)
	if err != nil {
		if isUniqueCategoryError(err) {
			return Category{}, FieldErrors{"name": "já está em uso"}
		}
		return Category{}, fmt.Errorf("atualizar categoria: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return Category{}, fmt.Errorf("verificar categoria atualizada: %w", err)
	}
	if affected == 0 {
		return Category{}, ErrNotFound
	}
	return Category{ID: id, Name: name, UpdatedAt: now}, nil
}

func isUniqueCategoryError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed: categories.name")
}

func categoryExists(ctx context.Context, s *Store, id int64) error {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM categories WHERE id = ?`, id).Scan(&exists); err != nil {
		return fmt.Errorf("verificar categoria: %w", err)
	}
	if exists == 0 {
		return ErrNotFound
	}
	return nil
}

func originExists(ctx context.Context, s *Store, code string) error {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM origins WHERE code = ?`, code).Scan(&exists); err != nil {
		return fmt.Errorf("verificar origem: %w", err)
	}
	if exists == 0 {
		return ErrNotFound
	}
	return nil
}

func isNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows) || errors.Is(err, ErrNotFound)
}

const transactionColumns = `id, origin_code, type, class, category_id, (SELECT name FROM categories WHERE id = transactions.category_id), description, expected_amount_cents, expected_date, realized_amount_cents, realized_date, status, recurrence_id, recurrence_month, created_at, updated_at`

func (s *Store) ListTransactions(ctx context.Context, filter TransactionFilter) ([]Transaction, error) {
	query := `SELECT ` + transactionColumns + ` FROM transactions WHERE deleted_at IS NULL`
	args := []any{}
	if filter.Month != "" {
		query += ` AND substr(CASE WHEN status = 'realized' THEN realized_date ELSE expected_date END, 1, 7) = ?`
		args = append(args, filter.Month)
	}
	if filter.Origin != "" && filter.Origin != "all" {
		query += ` AND origin_code = ?`
		args = append(args, strings.ToLower(filter.Origin))
	}
	if filter.Type != "" {
		query += ` AND type = ?`
		args = append(args, filter.Type)
	}
	if filter.Class != "" {
		query += ` AND class = ?`
		args = append(args, filter.Class)
	}
	if filter.CategoryID > 0 {
		query += ` AND category_id = ?`
		args = append(args, filter.CategoryID)
	}
	if filter.Status != "" {
		query += ` AND status = ?`
		args = append(args, filter.Status)
	}
	if filter.RecurrenceID != "" {
		query += ` AND recurrence_id = ?`
		args = append(args, filter.RecurrenceID)
	}
	if strings.TrimSpace(filter.Search) != "" {
		query += ` AND (description LIKE ? OR (SELECT name FROM categories WHERE id = transactions.category_id) LIKE ?)`
		search := "%" + strings.TrimSpace(filter.Search) + "%"
		args = append(args, search, search)
	}
	query += ` ORDER BY CASE WHEN status = 'realized' THEN realized_date ELSE expected_date END DESC, created_at DESC`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listar lançamentos: %w", err)
	}
	defer rows.Close()

	transactions := []Transaction{}
	for rows.Next() {
		transaction, err := scanTransaction(rows)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, transaction)
	}
	return transactions, rows.Err()
}

func (s *Store) GetTransaction(ctx context.Context, id string) (Transaction, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+transactionColumns+` FROM transactions WHERE id = ? AND deleted_at IS NULL`, id)
	transaction, err := scanTransaction(row)
	if isNotFound(err) {
		return Transaction{}, ErrNotFound
	}
	return transaction, err
}

func (s *Store) CreateTransaction(ctx context.Context, input TransactionInput) (Transaction, error) {
	if strings.EqualFold(strings.TrimSpace(input.Class), "fixed") {
		return Transaction{}, FieldErrors{"class": "lançamentos fixos devem ser criados como recorrência"}
	}
	if err := s.validateTransactionInput(ctx, input); err != nil {
		return Transaction{}, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	id := uuid.NewString()
	var realizedAmount any
	var realizedDate any
	if input.RealizedAmountCents != nil {
		realizedAmount = *input.RealizedAmountCents
	}
	if input.RealizedDate != nil && *input.RealizedDate != "" {
		realizedDate = *input.RealizedDate
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO transactions (id, origin_code, type, class, category_id, description, expected_amount_cents, expected_date, realized_amount_cents, realized_date, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, strings.ToLower(strings.TrimSpace(input.OriginCode)), strings.ToLower(strings.TrimSpace(input.Type)), "variable", input.CategoryID, strings.TrimSpace(input.Description), input.ExpectedAmountCents, input.ExpectedDate, realizedAmount, realizedDate, strings.ToLower(strings.TrimSpace(input.Status)), now, now,
	)
	if err != nil {
		return Transaction{}, fmt.Errorf("criar lançamento: %w", err)
	}
	return s.GetTransaction(ctx, id)
}

func (s *Store) UpdateTransaction(ctx context.Context, id string, input TransactionInput) (Transaction, error) {
	existing, err := s.GetTransaction(ctx, id)
	if err != nil {
		return Transaction{}, err
	}
	if !strings.EqualFold(strings.TrimSpace(input.Status), existing.Status) {
		return Transaction{}, FieldErrors{"status": "a edição não pode alterar a situação financeira"}
	}
	if existing.RecurrenceID != nil && !strings.EqualFold(input.Class, "fixed") {
		return Transaction{}, FieldErrors{"class": "ocorrências fixas devem permanecer fixas"}
	}
	if existing.RecurrenceID == nil && strings.EqualFold(input.Class, "fixed") {
		return Transaction{}, FieldErrors{"class": "lançamentos fixos devem ser criados como recorrência"}
	}
	if err := s.validateTransactionInput(ctx, input); err != nil {
		return Transaction{}, err
	}

	var realizedAmount any
	var realizedDate any
	if input.RealizedAmountCents != nil {
		realizedAmount = *input.RealizedAmountCents
	}
	if input.RealizedDate != nil && *input.RealizedDate != "" {
		realizedDate = *input.RealizedDate
	}

	result, err := s.db.ExecContext(ctx, `
		UPDATE transactions
		SET origin_code = ?, type = ?, class = ?, category_id = ?, description = ?, expected_amount_cents = ?, expected_date = ?, realized_amount_cents = ?, realized_date = ?, status = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		strings.ToLower(strings.TrimSpace(input.OriginCode)), strings.ToLower(strings.TrimSpace(input.Type)), strings.ToLower(strings.TrimSpace(input.Class)), input.CategoryID, strings.TrimSpace(input.Description), input.ExpectedAmountCents, input.ExpectedDate, realizedAmount, realizedDate, strings.ToLower(strings.TrimSpace(input.Status)), time.Now().UTC().Format(time.RFC3339), id,
	)
	if err != nil {
		return Transaction{}, fmt.Errorf("atualizar lançamento: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected == 0 {
		return Transaction{}, ErrNotFound
	}
	return s.GetTransaction(ctx, id)
}

func (s *Store) DeleteTransaction(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE transactions SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`, time.Now().UTC().Format(time.RFC3339), id)
	if err != nil {
		return fmt.Errorf("excluir lançamento: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificar lançamento excluído: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ConfirmTransaction(ctx context.Context, id string, input ConfirmInput) (Transaction, error) {
	existing, err := s.GetTransaction(ctx, id)
	if err != nil {
		return Transaction{}, err
	}
	if existing.Status != "pending" {
		return Transaction{}, FieldErrors{"status": "somente lançamentos previstos podem ser confirmados"}
	}
	if input.RealizedAmountCents <= 0 {
		return Transaction{}, FieldErrors{"realized_amount_cents": "deve ser maior que zero"}
	}
	if !isValidDate(input.RealizedDate) {
		return Transaction{}, FieldErrors{"realized_date": "deve estar no formato AAAA-MM-DD"}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Transaction{}, fmt.Errorf("iniciar confirmação: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		UPDATE transactions
		SET realized_amount_cents = ?, realized_date = ?, status = 'realized', updated_at = ?
		WHERE id = ? AND deleted_at IS NULL AND status = 'pending'`,
		input.RealizedAmountCents, input.RealizedDate, time.Now().UTC().Format(time.RFC3339), id,
	)
	if err != nil {
		return Transaction{}, fmt.Errorf("confirmar lançamento: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected == 0 {
		return Transaction{}, ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return Transaction{}, fmt.Errorf("concluir confirmação: %w", err)
	}
	return s.GetTransaction(ctx, id)
}

func (s *Store) validateTransactionInput(ctx context.Context, input TransactionInput) error {
	fields := FieldErrors{}
	originCode := strings.ToLower(strings.TrimSpace(input.OriginCode))
	if originCode != "cpf" && originCode != "cnpj" {
		fields["origin_code"] = "deve ser cpf ou cnpj"
	}
	transactionType := strings.ToLower(strings.TrimSpace(input.Type))
	if transactionType != "income" && transactionType != "expense" {
		fields["type"] = "deve ser income ou expense"
	}
	class := strings.ToLower(strings.TrimSpace(input.Class))
	if class != "variable" && class != "fixed" {
		fields["class"] = "deve ser variable ou fixed"
	}
	if strings.TrimSpace(input.Description) == "" {
		fields["description"] = "é obrigatório"
	}
	if input.CategoryID <= 0 {
		fields["category_id"] = "é obrigatório"
	} else if err := categoryExists(ctx, s, input.CategoryID); err != nil {
		if errors.Is(err, ErrNotFound) {
			fields["category_id"] = "não existe"
		} else {
			return err
		}
	}
	if originCode == "cpf" || originCode == "cnpj" {
		if err := originExists(ctx, s, originCode); err != nil {
			if errors.Is(err, ErrNotFound) {
				fields["origin_code"] = "não existe"
			} else {
				return err
			}
		}
	}
	if input.ExpectedAmountCents <= 0 {
		fields["expected_amount_cents"] = "deve ser maior que zero"
	}
	if !isValidDate(input.ExpectedDate) {
		fields["expected_date"] = "deve estar no formato AAAA-MM-DD"
	}
	status := strings.ToLower(strings.TrimSpace(input.Status))
	if status != "pending" && status != "realized" {
		fields["status"] = "deve ser pending ou realized"
	}
	if status == "realized" {
		if input.RealizedAmountCents == nil || *input.RealizedAmountCents <= 0 {
			fields["realized_amount_cents"] = "deve ser maior que zero"
		}
		if input.RealizedDate == nil || !isValidDate(*input.RealizedDate) {
			fields["realized_date"] = "deve estar no formato AAAA-MM-DD"
		}
	}
	if status == "pending" && (input.RealizedAmountCents != nil || (input.RealizedDate != nil && *input.RealizedDate != "")) {
		fields["realized_amount_cents"] = "deve ficar vazio para lançamentos previstos"
	}
	if len(fields) > 0 {
		return fields
	}
	return nil
}

func isValidDate(value string) bool {
	_, err := time.Parse("2006-01-02", value)
	return err == nil
}

type transactionScanner interface {
	Scan(dest ...any) error
}

func scanTransaction(scanner transactionScanner) (Transaction, error) {
	var transaction Transaction
	var realizedAmount sql.NullInt64
	var realizedDate sql.NullString
	var recurrenceID sql.NullString
	var recurrenceMonth sql.NullString
	if err := scanner.Scan(
		&transaction.ID,
		&transaction.OriginCode,
		&transaction.Type,
		&transaction.Class,
		&transaction.CategoryID,
		&transaction.CategoryName,
		&transaction.Description,
		&transaction.ExpectedAmountCents,
		&transaction.ExpectedDate,
		&realizedAmount,
		&realizedDate,
		&transaction.Status,
		&recurrenceID,
		&recurrenceMonth,
		&transaction.CreatedAt,
		&transaction.UpdatedAt,
	); err != nil {
		return Transaction{}, fmt.Errorf("ler lançamento: %w", err)
	}
	if realizedAmount.Valid {
		value := realizedAmount.Int64
		transaction.RealizedAmountCents = &value
	}
	if realizedDate.Valid {
		value := realizedDate.String
		transaction.RealizedDate = &value
	}
	if recurrenceID.Valid {
		value := recurrenceID.String
		transaction.RecurrenceID = &value
	}
	if recurrenceMonth.Valid {
		value := recurrenceMonth.String
		transaction.RecurrenceMonth = &value
	}
	return transaction, nil
}

const recurrenceColumns = `id, origin_code, type, description, category_id, expected_amount_cents, day_of_month, start_month, end_month, active, created_at, updated_at`

func (s *Store) ListRecurrences(ctx context.Context) ([]Recurrence, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+recurrenceColumns+` FROM recurrence_templates ORDER BY start_month, description COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("listar recorrências: %w", err)
	}
	defer rows.Close()

	recurrences := []Recurrence{}
	for rows.Next() {
		recurrence, err := scanRecurrence(rows)
		if err != nil {
			return nil, err
		}
		recurrences = append(recurrences, recurrence)
	}
	return recurrences, rows.Err()
}

func (s *Store) GetRecurrence(ctx context.Context, id string) (Recurrence, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+recurrenceColumns+` FROM recurrence_templates WHERE id = ?`, id)
	recurrence, err := scanRecurrence(row)
	if isNotFound(err) {
		return Recurrence{}, ErrNotFound
	}
	return recurrence, err
}

func (s *Store) CreateRecurrence(ctx context.Context, input RecurrenceInput) (Recurrence, error) {
	if err := s.validateRecurrenceInput(ctx, input); err != nil {
		return Recurrence{}, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	id := uuid.NewString()
	var endMonth any
	if input.EndMonth != "" {
		endMonth = input.EndMonth
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Recurrence{}, fmt.Errorf("iniciar criação de recorrência: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO recurrence_templates (id, origin_code, type, description, category_id, expected_amount_cents, day_of_month, start_month, end_month, active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)`,
		id, strings.ToLower(strings.TrimSpace(input.OriginCode)), strings.ToLower(strings.TrimSpace(input.Type)), strings.TrimSpace(input.Description), input.CategoryID, input.ExpectedAmountCents, input.DayOfMonth, input.StartMonth, endMonth, now, now,
	)
	if err != nil {
		return Recurrence{}, fmt.Errorf("criar recorrência: %w", err)
	}

	recurrence := Recurrence{
		ID:                  id,
		OriginCode:          strings.ToLower(strings.TrimSpace(input.OriginCode)),
		Type:                strings.ToLower(strings.TrimSpace(input.Type)),
		Description:         strings.TrimSpace(input.Description),
		CategoryID:          input.CategoryID,
		ExpectedAmountCents: input.ExpectedAmountCents,
		DayOfMonth:          input.DayOfMonth,
		StartMonth:          input.StartMonth,
		EndMonth:            nil,
		Active:              true,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if input.EndMonth != "" {
		recurrence.EndMonth = &input.EndMonth
	}

	fromMonth := maxMonth(recurrence.StartMonth, currentMonth())
	toMonth := addMonths(fromMonth, 11)
	if recurrence.EndMonth != nil {
		toMonth = minMonth(toMonth, *recurrence.EndMonth)
	}
	if fromMonth <= toMonth {
		if err := generateOccurrences(ctx, tx, recurrence, fromMonth, toMonth); err != nil {
			return Recurrence{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Recurrence{}, fmt.Errorf("concluir criação de recorrência: %w", err)
	}
	return recurrence, nil
}

func (s *Store) EnsureRecurrences(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `SELECT `+recurrenceColumns+` FROM recurrence_templates WHERE active = 1`)
	if err != nil {
		return fmt.Errorf("listar recorrências ativas: %w", err)
	}
	defer rows.Close()

	recurrences := []Recurrence{}
	for rows.Next() {
		recurrence, err := scanRecurrence(rows)
		if err != nil {
			return err
		}
		recurrences = append(recurrences, recurrence)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	current := currentMonth()
	for _, recurrence := range recurrences {
		if recurrence.StartMonth > current {
			continue
		}
		toMonth := current
		if recurrence.EndMonth != nil {
			toMonth = minMonth(toMonth, *recurrence.EndMonth)
		}
		if recurrence.StartMonth <= toMonth {
			if err := generateOccurrences(ctx, s.db, recurrence, recurrence.StartMonth, toMonth); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Store) UpdateRecurrence(ctx context.Context, id string, input RecurrenceUpdateInput) (Recurrence, error) {
	if input.Scope != "current" && input.Scope != "current_and_future" {
		return Recurrence{}, FieldErrors{"scope": "deve ser current ou current_and_future"}
	}
	recurrence, err := s.GetRecurrence(ctx, id)
	if err != nil {
		return Recurrence{}, err
	}
	fromTransaction, err := s.recurrenceStartTransaction(ctx, id, input.FromTransactionID)
	if err != nil {
		return Recurrence{}, err
	}
	if input.Scope == "current" {
		return s.updateCurrentRecurrenceOccurrence(ctx, fromTransaction, input.RecurrenceInput)
	}
	return s.updateFutureRecurrences(ctx, recurrence, fromTransaction, input.RecurrenceInput)
}

func (s *Store) DeleteRecurrence(ctx context.Context, id string, input RecurrenceDeleteInput) error {
	if input.Scope != "current" && input.Scope != "current_and_future" {
		return FieldErrors{"scope": "deve ser current ou current_and_future"}
	}
	if _, err := s.GetRecurrence(ctx, id); err != nil {
		return err
	}
	fromTransaction, err := s.recurrenceStartTransaction(ctx, id, input.FromTransactionID)
	if err != nil {
		return err
	}
	if input.Scope == "current" {
		return s.DeleteTransaction(ctx, fromTransaction.ID)
	}

	startMonth := *fromTransaction.RecurrenceMonth
	if fromTransaction.Status == "realized" {
		startMonth = addMonths(startMonth, 1)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar exclusão de recorrência: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		UPDATE transactions
		SET deleted_at = ?, updated_at = ?
		WHERE recurrence_id = ? AND status = 'pending' AND deleted_at IS NULL AND recurrence_month >= ?`,
		now, now, id, startMonth,
	); err != nil {
		return fmt.Errorf("excluir ocorrências futuras: %w", err)
	}
	result, err := tx.ExecContext(ctx, `UPDATE recurrence_templates SET active = 0, updated_at = ? WHERE id = ?`, now, id)
	if err != nil {
		return fmt.Errorf("desativar recorrência: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

func (s *Store) recurrenceStartTransaction(ctx context.Context, recurrenceID string, transactionID string) (Transaction, error) {
	if strings.TrimSpace(transactionID) == "" {
		return Transaction{}, FieldErrors{"from_transaction_id": "é obrigatório"}
	}
	transaction, err := s.GetTransaction(ctx, transactionID)
	if err != nil {
		return Transaction{}, err
	}
	if transaction.RecurrenceID == nil || *transaction.RecurrenceID != recurrenceID {
		return Transaction{}, FieldErrors{"from_transaction_id": "não pertence à recorrência informada"}
	}
	return transaction, nil
}

func (s *Store) updateCurrentRecurrenceOccurrence(ctx context.Context, transaction Transaction, input RecurrenceInput) (Recurrence, error) {
	if transaction.RecurrenceID == nil {
		return Recurrence{}, FieldErrors{"from_transaction_id": "não pertence a uma recorrência"}
	}
	if err := s.validateRecurrenceInput(ctx, input); err != nil {
		return Recurrence{}, err
	}
	transactionInput := TransactionInput{
		OriginCode:          input.OriginCode,
		Type:                input.Type,
		Class:               "fixed",
		CategoryID:          input.CategoryID,
		Description:         input.Description,
		ExpectedAmountCents: input.ExpectedAmountCents,
		ExpectedDate:        clampedDate(*transaction.RecurrenceMonth, input.DayOfMonth),
		RealizedAmountCents: transaction.RealizedAmountCents,
		RealizedDate:        transaction.RealizedDate,
		Status:              transaction.Status,
	}
	if _, err := s.UpdateTransaction(ctx, transaction.ID, transactionInput); err != nil {
		return Recurrence{}, err
	}
	return s.GetRecurrence(ctx, *transaction.RecurrenceID)
}

func (s *Store) updateFutureRecurrences(ctx context.Context, recurrence Recurrence, fromTransaction Transaction, input RecurrenceInput) (Recurrence, error) {
	if err := s.validateRecurrenceInput(ctx, input); err != nil {
		return Recurrence{}, err
	}
	startMonth := *fromTransaction.RecurrenceMonth
	if fromTransaction.Status == "realized" {
		startMonth = addMonths(startMonth, 1)
	}

	endMonth := recurrence.EndMonth
	if input.EndMonth != "" {
		endMonth = &input.EndMonth
	}
	if endMonth != nil && *endMonth < startMonth {
		return Recurrence{}, FieldErrors{"end_month": "deve ser igual ou posterior ao mês selecionado"}
	}
	var endMonthValue any
	if endMonth != nil {
		endMonthValue = *endMonth
	}

	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Recurrence{}, fmt.Errorf("iniciar atualização de recorrência: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		UPDATE recurrence_templates
		SET origin_code = ?, type = ?, description = ?, category_id = ?, expected_amount_cents = ?, day_of_month = ?, start_month = ?, end_month = ?, updated_at = ?
		WHERE id = ?`,
		strings.ToLower(strings.TrimSpace(input.OriginCode)), strings.ToLower(strings.TrimSpace(input.Type)), strings.TrimSpace(input.Description), input.CategoryID, input.ExpectedAmountCents, input.DayOfMonth, startMonth, endMonthValue, now, recurrence.ID,
	)
	if err != nil {
		return Recurrence{}, fmt.Errorf("atualizar modelo de recorrência: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected == 0 {
		return Recurrence{}, ErrNotFound
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT id, recurrence_month
		FROM transactions
		WHERE recurrence_id = ? AND status = 'pending' AND deleted_at IS NULL AND recurrence_month >= ?
		ORDER BY recurrence_month`,
		recurrence.ID, startMonth,
	)
	if err != nil {
		return Recurrence{}, fmt.Errorf("listar ocorrências futuras: %w", err)
	}
	type occurrence struct {
		id    string
		month string
	}
	occurrences := []occurrence{}
	for rows.Next() {
		var item occurrence
		if err := rows.Scan(&item.id, &item.month); err != nil {
			rows.Close()
			return Recurrence{}, fmt.Errorf("ler ocorrência futura: %w", err)
		}
		occurrences = append(occurrences, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Recurrence{}, err
	}

	for _, item := range occurrences {
		_, err := tx.ExecContext(ctx, `
			UPDATE transactions
			SET origin_code = ?, type = ?, description = ?, category_id = ?, expected_amount_cents = ?, expected_date = ?, updated_at = ?
			WHERE id = ?`,
			strings.ToLower(strings.TrimSpace(input.OriginCode)), strings.ToLower(strings.TrimSpace(input.Type)), strings.TrimSpace(input.Description), input.CategoryID, input.ExpectedAmountCents, clampedDate(item.month, input.DayOfMonth), now, item.id,
		)
		if err != nil {
			return Recurrence{}, fmt.Errorf("atualizar ocorrência futura: %w", err)
		}
	}

	if endMonth != nil {
		if _, err := tx.ExecContext(ctx, `
			UPDATE transactions
			SET deleted_at = ?, updated_at = ?
			WHERE recurrence_id = ? AND status = 'pending' AND deleted_at IS NULL AND recurrence_month > ?`,
			now, now, recurrence.ID, *endMonth,
		); err != nil {
			return Recurrence{}, fmt.Errorf("remover ocorrências após o fim: %w", err)
		}
	}

	updatedRecurrence := recurrence
	updatedRecurrence.OriginCode = strings.ToLower(strings.TrimSpace(input.OriginCode))
	updatedRecurrence.Type = strings.ToLower(strings.TrimSpace(input.Type))
	updatedRecurrence.Description = strings.TrimSpace(input.Description)
	updatedRecurrence.CategoryID = input.CategoryID
	updatedRecurrence.ExpectedAmountCents = input.ExpectedAmountCents
	updatedRecurrence.DayOfMonth = input.DayOfMonth
	updatedRecurrence.StartMonth = startMonth
	updatedRecurrence.EndMonth = endMonth
	updatedRecurrence.UpdatedAt = now

	horizonEnd := addMonths(startMonth, 11)
	if endMonth != nil {
		horizonEnd = minMonth(horizonEnd, *endMonth)
	}
	if startMonth <= horizonEnd {
		if err := generateOccurrences(ctx, tx, updatedRecurrence, startMonth, horizonEnd); err != nil {
			return Recurrence{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Recurrence{}, fmt.Errorf("concluir atualização de recorrência: %w", err)
	}
	return s.GetRecurrence(ctx, recurrence.ID)
}

func (s *Store) validateRecurrenceInput(ctx context.Context, input RecurrenceInput) error {
	fields := FieldErrors{}
	originCode := strings.ToLower(strings.TrimSpace(input.OriginCode))
	if originCode != "cpf" && originCode != "cnpj" {
		fields["origin_code"] = "deve ser cpf ou cnpj"
	}
	transactionType := strings.ToLower(strings.TrimSpace(input.Type))
	if transactionType != "income" && transactionType != "expense" {
		fields["type"] = "deve ser income ou expense"
	}
	if strings.TrimSpace(input.Description) == "" {
		fields["description"] = "é obrigatório"
	}
	if input.CategoryID <= 0 {
		fields["category_id"] = "é obrigatório"
	} else if err := categoryExists(ctx, s, input.CategoryID); err != nil {
		if errors.Is(err, ErrNotFound) {
			fields["category_id"] = "não existe"
		} else {
			return err
		}
	}
	if originCode == "cpf" || originCode == "cnpj" {
		if err := originExists(ctx, s, originCode); err != nil {
			if errors.Is(err, ErrNotFound) {
				fields["origin_code"] = "não existe"
			} else {
				return err
			}
		}
	}
	if input.ExpectedAmountCents <= 0 {
		fields["expected_amount_cents"] = "deve ser maior que zero"
	}
	if input.DayOfMonth < 1 || input.DayOfMonth > 31 {
		fields["day_of_month"] = "deve estar entre 1 e 31"
	}
	if !isValidMonth(input.StartMonth) {
		fields["start_month"] = "deve estar no formato AAAA-MM"
	}
	if input.EndMonth != "" && !isValidMonth(input.EndMonth) {
		fields["end_month"] = "deve estar no formato AAAA-MM"
	}
	if isValidMonth(input.StartMonth) && input.EndMonth != "" && isValidMonth(input.EndMonth) && input.EndMonth < input.StartMonth {
		fields["end_month"] = "deve ser igual ou posterior ao mês inicial"
	}
	if len(fields) > 0 {
		return fields
	}
	return nil
}

type sqlExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func generateOccurrences(ctx context.Context, executor sqlExecutor, recurrence Recurrence, fromMonth string, toMonth string) error {
	month := fromMonth
	for month <= toMonth {
		_, err := executor.ExecContext(ctx, `
			INSERT INTO transactions (id, origin_code, type, class, category_id, description, expected_amount_cents, expected_date, status, recurrence_id, recurrence_month, created_at, updated_at)
			VALUES (?, ?, ?, 'fixed', ?, ?, ?, ?, 'pending', ?, ?, ?, ?)
			ON CONFLICT (recurrence_id, recurrence_month) DO NOTHING`,
			uuid.NewString(), recurrence.OriginCode, recurrence.Type, recurrence.CategoryID, recurrence.Description, recurrence.ExpectedAmountCents, clampedDate(month, recurrence.DayOfMonth), recurrence.ID, month, recurrence.CreatedAt, recurrence.UpdatedAt,
		)
		if err != nil {
			return fmt.Errorf("gerar ocorrência %s: %w", month, err)
		}
		month = addMonths(month, 1)
	}
	return nil
}

func scanRecurrence(scanner transactionScanner) (Recurrence, error) {
	var recurrence Recurrence
	var endMonth sql.NullString
	var active int
	if err := scanner.Scan(
		&recurrence.ID,
		&recurrence.OriginCode,
		&recurrence.Type,
		&recurrence.Description,
		&recurrence.CategoryID,
		&recurrence.ExpectedAmountCents,
		&recurrence.DayOfMonth,
		&recurrence.StartMonth,
		&endMonth,
		&active,
		&recurrence.CreatedAt,
		&recurrence.UpdatedAt,
	); err != nil {
		return Recurrence{}, fmt.Errorf("ler recorrência: %w", err)
	}
	if endMonth.Valid {
		value := endMonth.String
		recurrence.EndMonth = &value
	}
	recurrence.Active = active == 1
	return recurrence, nil
}

func isValidMonth(value string) bool {
	_, err := time.Parse("2006-01", value)
	return err == nil
}

func currentMonth() string {
	return time.Now().Format("2006-01")
}

func addMonths(monthValue string, delta int) string {
	year, _ := strconv.Atoi(monthValue[:4])
	month, _ := strconv.Atoi(monthValue[5:7])
	total := year*12 + int(time.Month(month)-1) + delta
	newYear := total / 12
	newMonth := total%12 + 1
	return fmt.Sprintf("%04d-%02d", newYear, newMonth)
}

func maxMonth(a string, b string) string {
	if a >= b {
		return a
	}
	return b
}

func minMonth(a string, b string) string {
	if a <= b {
		return a
	}
	return b
}

func clampedDate(monthValue string, day int) string {
	year, _ := strconv.Atoi(monthValue[:4])
	month, _ := strconv.Atoi(monthValue[5:7])
	monthTime := time.Month(month)
	lastDay := time.Date(year, monthTime+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(year, monthTime, day, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}

type RecurrencePreviewItem struct {
	Date        string `json:"date"`
	AmountCents int64  `json:"amount_cents"`
}

func (s *Store) SetRecurrenceActive(ctx context.Context, id string, active bool) (Recurrence, error) {
	recurrence, err := s.GetRecurrence(ctx, id)
	if err != nil {
		return Recurrence{}, err
	}
	if recurrence.Active == active {
		return recurrence, nil
	}

	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Recurrence{}, fmt.Errorf("iniciar alteração de recorrência: %w", err)
	}
	defer tx.Rollback()

	if !active {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM transactions
			WHERE recurrence_id = ? AND status = 'pending' AND recurrence_month >= ?`, id, currentMonth()); err != nil {
			return Recurrence{}, fmt.Errorf("remover projeções da recorrência pausada: %w", err)
		}
	}
	result, err := tx.ExecContext(ctx, `UPDATE recurrence_templates SET active = ?, updated_at = ? WHERE id = ?`, active, now, id)
	if err != nil {
		return Recurrence{}, fmt.Errorf("alterar situação da recorrência: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected == 0 {
		return Recurrence{}, ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return Recurrence{}, fmt.Errorf("concluir alteração de recorrência: %w", err)
	}
	if active {
		if err := s.EnsureRecurrences(ctx); err != nil {
			return Recurrence{}, err
		}
		fromMonth := maxMonth(recurrence.StartMonth, currentMonth())
		toMonth := addMonths(currentMonth(), 11)
		if recurrence.EndMonth != nil {
			toMonth = minMonth(toMonth, *recurrence.EndMonth)
		}
		if fromMonth <= toMonth {
			if err := generateOccurrences(ctx, s.db, recurrence, fromMonth, toMonth); err != nil {
				return Recurrence{}, err
			}
		}
	}
	return s.GetRecurrence(ctx, id)
}

func (s *Store) PreviewRecurrences(ctx context.Context, input RecurrenceInput) ([]RecurrencePreviewItem, error) {
	if err := s.validateRecurrenceInput(ctx, input); err != nil {
		return nil, err
	}
	items := []RecurrencePreviewItem{}
	month := maxMonth(input.StartMonth, currentMonth())
	for len(items) < 6 {
		if input.EndMonth != "" && month > input.EndMonth {
			break
		}
		items = append(items, RecurrencePreviewItem{Date: clampedDate(month, input.DayOfMonth), AmountCents: input.ExpectedAmountCents})
		month = addMonths(month, 1)
	}
	return items, nil
}

func (s *Store) FindDuplicateRecurrences(ctx context.Context, input RecurrenceInput) ([]Recurrence, error) {
	if err := s.validateRecurrenceInput(ctx, input); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+recurrenceColumns+`
		FROM recurrence_templates
		WHERE active = 1
			AND origin_code = ? AND type = ? AND category_id = ? AND day_of_month = ? AND expected_amount_cents = ?
			AND COALESCE(end_month, '9999-12') >= ?
			AND (? = '' OR start_month <= ?)
		ORDER BY start_month`,
		strings.ToLower(strings.TrimSpace(input.OriginCode)), strings.ToLower(strings.TrimSpace(input.Type)), input.CategoryID, input.DayOfMonth, input.ExpectedAmountCents, input.StartMonth, input.EndMonth, input.EndMonth,
	)
	if err != nil {
		return nil, fmt.Errorf("verificar recorrências duplicadas: %w", err)
	}
	defer rows.Close()
	items := []Recurrence{}
	for rows.Next() {
		item, err := scanRecurrence(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) UpdateRecurrenceModel(ctx context.Context, id string, input RecurrenceInput) (Recurrence, error) {
	if err := s.validateRecurrenceInput(ctx, input); err != nil {
		return Recurrence{}, err
	}
	existing, err := s.GetRecurrence(ctx, id)
	if err != nil {
		return Recurrence{}, err
	}
	var endMonth any
	if input.EndMonth != "" {
		endMonth = input.EndMonth
	}

	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Recurrence{}, fmt.Errorf("iniciar edição de recorrência: %w", err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		UPDATE recurrence_templates
		SET origin_code = ?, type = ?, description = ?, category_id = ?, expected_amount_cents = ?, day_of_month = ?, start_month = ?, end_month = ?, updated_at = ?
		WHERE id = ?`,
		strings.ToLower(strings.TrimSpace(input.OriginCode)), strings.ToLower(strings.TrimSpace(input.Type)), strings.TrimSpace(input.Description), input.CategoryID, input.ExpectedAmountCents, input.DayOfMonth, input.StartMonth, endMonth, now, id,
	)
	if err != nil {
		return Recurrence{}, fmt.Errorf("atualizar modelo: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected == 0 {
		return Recurrence{}, ErrNotFound
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT id, recurrence_month FROM transactions
		WHERE recurrence_id = ? AND status = 'pending' AND deleted_at IS NULL`, id)
	if err != nil {
		return Recurrence{}, err
	}
	type occurrence struct {
		id    string
		month string
	}
	occurrences := []occurrence{}
	for rows.Next() {
		var item occurrence
		if err := rows.Scan(&item.id, &item.month); err != nil {
			rows.Close()
			return Recurrence{}, err
		}
		occurrences = append(occurrences, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Recurrence{}, err
	}
	for _, item := range occurrences {
		outsidePeriod := item.month < input.StartMonth || (input.EndMonth != "" && item.month > input.EndMonth)
		if outsidePeriod {
			if _, err := tx.ExecContext(ctx, `UPDATE transactions SET deleted_at = ?, updated_at = ? WHERE id = ?`, now, now, item.id); err != nil {
				return Recurrence{}, err
			}
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE transactions
			SET origin_code = ?, type = ?, description = ?, category_id = ?, expected_amount_cents = ?, expected_date = ?, updated_at = ?
			WHERE id = ?`,
			strings.ToLower(strings.TrimSpace(input.OriginCode)), strings.ToLower(strings.TrimSpace(input.Type)), strings.TrimSpace(input.Description), input.CategoryID, input.ExpectedAmountCents, clampedDate(item.month, input.DayOfMonth), now, item.id,
		); err != nil {
			return Recurrence{}, err
		}
	}

	updated := Recurrence{
		ID:                  existing.ID,
		OriginCode:          strings.ToLower(strings.TrimSpace(input.OriginCode)),
		Type:                strings.ToLower(strings.TrimSpace(input.Type)),
		Description:         strings.TrimSpace(input.Description),
		CategoryID:          input.CategoryID,
		ExpectedAmountCents: input.ExpectedAmountCents,
		DayOfMonth:          input.DayOfMonth,
		StartMonth:          input.StartMonth,
		Active:              existing.Active,
		CreatedAt:           existing.CreatedAt,
		UpdatedAt:           now,
	}
	if input.EndMonth != "" {
		updated.EndMonth = &input.EndMonth
	}
	if existing.Active {
		horizonEnd := addMonths(input.StartMonth, 11)
		if input.EndMonth != "" {
			horizonEnd = minMonth(horizonEnd, input.EndMonth)
		}
		if input.StartMonth <= horizonEnd {
			if err := generateOccurrences(ctx, tx, updated, input.StartMonth, horizonEnd); err != nil {
				return Recurrence{}, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return Recurrence{}, fmt.Errorf("concluir edição de recorrência: %w", err)
	}
	return s.GetRecurrence(ctx, id)
}
