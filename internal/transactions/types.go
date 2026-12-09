package transactions

import "errors"

var ErrNotFound = errors.New("registro não encontrado")

type FieldErrors map[string]string

func (e FieldErrors) Error() string {
	return "dados inválidos"
}

type Origin struct {
	Code                string `json:"code"`
	Name                string `json:"name"`
	InitialBalanceCents int64  `json:"initial_balance_cents"`
}

type Category struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type Transaction struct {
	ID                  string  `json:"id"`
	OriginCode          string  `json:"origin_code"`
	Type                string  `json:"type"`
	Class               string  `json:"class"`
	CategoryID          int64   `json:"category_id"`
	CategoryName        string  `json:"category_name"`
	Description         string  `json:"description"`
	ExpectedAmountCents int64   `json:"expected_amount_cents"`
	ExpectedDate        string  `json:"expected_date"`
	RealizedAmountCents *int64  `json:"realized_amount_cents"`
	RealizedDate        *string `json:"realized_date"`
	Status              string  `json:"status"`
	RecurrenceID        *string `json:"recurrence_id"`
	RecurrenceMonth     *string `json:"recurrence_month"`
	CreatedAt           string  `json:"created_at"`
	UpdatedAt           string  `json:"updated_at"`
}

type TransactionInput struct {
	OriginCode          string  `json:"origin_code"`
	Type                string  `json:"type"`
	Class               string  `json:"class"`
	CategoryID          int64   `json:"category_id"`
	Description         string  `json:"description"`
	ExpectedAmountCents int64   `json:"expected_amount_cents"`
	ExpectedDate        string  `json:"expected_date"`
	RealizedAmountCents *int64  `json:"realized_amount_cents"`
	RealizedDate        *string `json:"realized_date"`
	Status              string  `json:"status"`
}

type TransactionFilter struct {
	Month        string
	Origin       string
	Type         string
	Class        string
	CategoryID   int64
	Status       string
	Search       string
	RecurrenceID string
}

type ConfirmInput struct {
	RealizedAmountCents int64  `json:"realized_amount_cents"`
	RealizedDate        string `json:"realized_date"`
}

type Recurrence struct {
	ID                  string  `json:"id"`
	OriginCode          string  `json:"origin_code"`
	Type                string  `json:"type"`
	Description         string  `json:"description"`
	CategoryID          int64   `json:"category_id"`
	ExpectedAmountCents int64   `json:"expected_amount_cents"`
	DayOfMonth          int     `json:"day_of_month"`
	StartMonth          string  `json:"start_month"`
	EndMonth            *string `json:"end_month"`
	Active              bool    `json:"active"`
	CreatedAt           string  `json:"created_at"`
	UpdatedAt           string  `json:"updated_at"`
}

type RecurrenceInput struct {
	OriginCode          string `json:"origin_code"`
	Type                string `json:"type"`
	Description         string `json:"description"`
	CategoryID          int64  `json:"category_id"`
	ExpectedAmountCents int64  `json:"expected_amount_cents"`
	DayOfMonth          int    `json:"day_of_month"`
	StartMonth          string `json:"start_month"`
	EndMonth            string `json:"end_month"`
}

type RecurrenceUpdateInput struct {
	Scope             string `json:"scope"`
	FromTransactionID string `json:"from_transaction_id"`
	RecurrenceInput
}

type RecurrenceDeleteInput struct {
	Scope             string `json:"scope"`
	FromTransactionID string `json:"from_transaction_id"`
}
