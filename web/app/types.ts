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

export interface RecurrencePreviewItem {
  date: string;
  amount_cents: number;
}

export interface BudgetProgress {
  id: number;
  month: string;
  category_id: number;
  category_name: string;
  origin_code: string;
  limit_cents: number;
  consumed_cents: number;
  remaining_cents: number;
  percent: number;
  status: string;
}

export interface GoalProgress {
  id: number;
  month: string;
  origin_code: string;
  target_cents: number;
  progress_cents: number;
  remaining_cents: number;
  achieved: boolean;
}

export interface Planning {
  month: string;
  origin: string;
  budgets: BudgetProgress[];
  goal: GoalProgress | null;
}

export interface ReportMonthlyPoint {
  month: string;
  income_cents: number;
  expense_cents: number;
  balance_cents: number;
}

export interface ReportExpense {
  id: string;
  description: string;
  category_name: string;
  origin_code: string;
  date: string;
  amount_cents: number;
}

export interface ReportCategory {
  category_id: number;
  category_name: string;
  total_cents: number;
  percent: number;
}

export interface OriginComparison {
  origin_code: string;
  income_cents: number;
  expense_cents: number;
  realized_balance_cents: number;
  projected_balance_cents: number;
}

export interface FinancialReport {
  month: string;
  origin: string;
  monthly: ReportMonthlyPoint[];
  top_expenses: ReportExpense[];
  categories: ReportCategory[];
  comparison: OriginComparison[];
}
