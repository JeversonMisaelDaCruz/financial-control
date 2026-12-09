export interface Origin {
  code: string;
  name: string;
  initial_balance_cents: number;
}

export interface Category {
  id: number;
  name: string;
}

export interface Transaction {
  id: string;
  origin_code: string;
  type: string;
  class: string;
  category_id: number;
  category_name: string;
  description: string;
  expected_amount_cents: number;
  expected_date: string;
  realized_amount_cents: number | null;
  realized_date: string | null;
  status: string;
  recurrence_id: string | null;
  recurrence_month: string | null;
}

export interface Recurrence {
  id: string;
  origin_code: string;
  type: string;
  description: string;
  category_id: number;
  expected_amount_cents: number;
  day_of_month: number;
  start_month: string;
  end_month: string | null;
  active: boolean;
}

export interface MonthlyPoint {
  month: string;
  realized_income_cents: number;
  realized_expense_cents: number;
}

export interface Dashboard {
  month: string;
  origin: string;
  realized_income_cents: number;
  realized_expense_cents: number;
  realized_balance_cents: number;
  pending_income_cents: number;
  pending_expense_cents: number;
  projected_balance_cents: number;
  accumulated_balance_cents: number;
  monthly: MonthlyPoint[];
}

export interface TransactionFilters {
  search: string;
  type: string;
  class: string;
  category_id: string;
  status: string;
  recurrence_id: string;
}

export interface TransactionFormState {
  origin_code: string;
  type: string;
  category_id: string;
  description: string;
  amount: string;
  date: string;
  status: string;
  recurrence: boolean;
  end_month: string;
}

export interface RecurrencePayload {
  origin_code: string;
  type: string;
  description: string;
  category_id: number;
  expected_amount_cents: number;
  day_of_month: number;
  start_month: string;
  end_month: string;
}

export interface ScopeAction {
  kind: "edit" | "delete";
  transaction: Transaction;
  payload?: RecurrencePayload;
}

export interface ConfirmState {
  transaction: Transaction;
  amount: string;
  date: string;
}
