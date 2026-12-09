"use client";

import type { ReactNode } from "react";
import type { Category, ConfirmState, Dashboard, ScopeAction, Transaction, TransactionFormState } from "./types";
import { centsToInput, classLabel, formatCents, formatDateBR, monthLabel, originLabel, statusLabel, typeLabel } from "./format";

export function SummaryCard({ title, value, tone = "neutral", icon }: { title: string; value: string; tone?: "neutral" | "good" | "bad" | "info"; icon?: ReactNode }) {
  return (
    <article className={`summary-card ${tone}`}>
      <div className="summary-card-top">
        <span>{title}</span>
        {icon && <span className="summary-icon">{icon}</span>}
      </div>
      <strong>{value}</strong>
    </article>
  );
}

export function MonthlyChart({ dashboard }: { dashboard: Dashboard }) {
  const width = 720;
  const height = 220;
  const chartTop = 16;
  const chartBottom = 38;
  const chartHeight = height - chartTop - chartBottom;
  const groupWidth = width / dashboard.monthly.length;
  const barWidth = Math.min(18, groupWidth / 3);
  const maxValue = Math.max(1, ...dashboard.monthly.flatMap((point) => [point.realized_income_cents, point.realized_expense_cents]));
  const hasData = dashboard.monthly.some((point) => point.realized_income_cents > 0 || point.realized_expense_cents > 0);

  if (!hasData) {
    return (
      <section className="panel chart-panel">
        <div className="panel-heading">
          <h2>Últimos seis meses</h2>
        </div>
        <div className="chart-empty">Ainda não há receitas ou despesas realizadas para exibir no gráfico.</div>
      </section>
    );
  }

  return (
    <section className="panel chart-panel">
      <div className="panel-heading">
        <h2>Últimos seis meses</h2>
        <div className="chart-legend">
          <span className="legend income">Receitas</span>
          <span className="legend expense">Despesas</span>
        </div>
      </div>
      <svg className="monthly-chart" viewBox={`0 0 ${width} ${height}`} role="img" aria-label="Comparação de receitas e despesas realizadas">
        {dashboard.monthly.map((point, index) => {
          const groupX = index * groupWidth;
          const incomeHeight = (point.realized_income_cents / maxValue) * chartHeight;
          const expenseHeight = (point.realized_expense_cents / maxValue) * chartHeight;
          const centerX = groupX + groupWidth / 2;
          return (
            <g key={point.month}>
              <rect className="chart-bar income" x={centerX - barWidth - 2} y={chartTop + chartHeight - incomeHeight} width={barWidth} height={incomeHeight} rx="3" />
              <rect className="chart-bar expense" x={centerX + 2} y={chartTop + chartHeight - expenseHeight} width={barWidth} height={expenseHeight} rx="3" />
              <text className="chart-value" x={centerX} y={chartTop + chartHeight - Math.max(incomeHeight, expenseHeight) - 5} textAnchor="middle">
                {formatCents(point.realized_income_cents - point.realized_expense_cents)}
              </text>
              <text className="chart-label" x={centerX} y={height - 14} textAnchor="middle">
                {monthLabel(point.month).split(" ")[0].toLowerCase()}
              </text>
            </g>
          );
        })}
        <line x1="0" x2={width} y1={chartTop + chartHeight} y2={chartTop + chartHeight} className="chart-axis" />
      </svg>
    </section>
  );
}

interface TransactionFormProps {
  form: TransactionFormState;
  categories: Category[];
  editing: Transaction | null;
  busy: boolean;
  onChange: (patch: Partial<TransactionFormState>) => void;
  onSubmit: () => void;
  onCancel: () => void;
}

export function TransactionForm({ form, categories, editing, busy, onChange, onSubmit, onCancel }: TransactionFormProps) {
  return (
    <section className="panel form-panel">
      <div className="panel-heading">
        <h2>{editing ? "Editar lançamento" : "Novo lançamento"}</h2>
        <button className="secondary" onClick={onCancel} disabled={busy}>Cancelar</button>
      </div>
      <div className="form-grid">
        <label>
          Origem
          <select value={form.origin_code} onChange={(event) => onChange({ origin_code: event.target.value })}>
            <option value="cpf">CPF</option>
            <option value="cnpj">CNPJ</option>
          </select>
        </label>
        <label>
          Tipo
          <select value={form.type} onChange={(event) => onChange({ type: event.target.value })}>
            <option value="income">Receita</option>
            <option value="expense">Despesa</option>
          </select>
        </label>
        <label>
          Categoria
          <select value={form.category_id} onChange={(event) => onChange({ category_id: event.target.value })}>
            <option value="">Selecione</option>
            {categories.map((category) => (
              <option key={category.id} value={category.id}>{category.name}</option>
            ))}
          </select>
        </label>
        <label>
          Valor em reais
          <input inputMode="decimal" placeholder="1.234,56" value={form.amount} onChange={(event) => onChange({ amount: event.target.value })} />
        </label>
        <label>
          Data
          <input type="date" value={form.date} onChange={(event) => onChange({ date: event.target.value })} />
        </label>
        <label>
          Situação
          <select value={form.status} onChange={(event) => onChange({ status: event.target.value })} disabled={form.recurrence || Boolean(editing?.recurrence_id)}>
            <option value="pending">Previsto</option>
            <option value="realized">Realizado</option>
          </select>
        </label>
        {!editing && (
          <label className="checkbox-label">
            <input type="checkbox" checked={form.recurrence} onChange={(event) => onChange({ recurrence: event.target.checked })} />
            Recorrência mensal fixa
          </label>
        )}
        {form.recurrence && !editing && (
          <label>
            Mês final opcional
            <input type="month" value={form.end_month} onChange={(event) => onChange({ end_month: event.target.value })} />
          </label>
        )}
        <label className="span-2">
          Descrição
          <input value={form.description} onChange={(event) => onChange({ description: event.target.value })} />
        </label>
      </div>
      <div className="actions">
        <button className="primary" onClick={onSubmit} disabled={busy}>{busy ? "Salvando..." : editing ? "Salvar alterações" : "Salvar lançamento"}</button>
      </div>
    </section>
  );
}

export function ScopeModal({ action, choice, setChoice, busy, onSubmit, onCancel }: { action: ScopeAction; choice: string; setChoice: (value: string) => void; busy: boolean; onSubmit: () => void; onCancel: () => void }) {
  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true">
      <div className="modal">
        <h2>{action.kind === "edit" ? "Aplicar alteração" : "Confirmar exclusão"}</h2>
        <p>
          O lançamento <strong>{action.transaction.description}</strong> faz parte de uma recorrência.
        </p>
        <div className="scope-options">
          <label>
            <input type="radio" name="scope" value="current" checked={choice === "current"} onChange={() => setChoice("current")} />
            Somente esta ocorrência
          </label>
          <label>
            <input type="radio" name="scope" value="current_and_future" checked={choice === "current_and_future"} onChange={() => setChoice("current_and_future")} />
            Esta e próximas ocorrências
          </label>
        </div>
        <div className="actions">
          <button className="secondary" onClick={onCancel} disabled={busy}>Cancelar</button>
          <button className={action.kind === "delete" ? "danger" : "primary"} onClick={onSubmit} disabled={busy}>{busy ? "Processando..." : "Confirmar"}</button>
        </div>
      </div>
    </div>
  );
}

export function ConfirmModal({ state, setState, busy, onSubmit, onCancel }: { state: ConfirmState; setState: (state: ConfirmState) => void; busy: boolean; onSubmit: () => void; onCancel: () => void }) {
  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true">
      <div className="modal">
        <h2>Confirmar lançamento</h2>
        <p>{state.transaction.description}</p>
        <div className="form-grid compact">
          <label>
            Valor efetivo em reais
            <input inputMode="decimal" value={state.amount} onChange={(event) => setState({ ...state, amount: event.target.value })} />
          </label>
          <label>
            Data efetiva
            <input type="date" value={state.date} onChange={(event) => setState({ ...state, date: event.target.value })} />
          </label>
        </div>
        <div className="actions">
          <button className="secondary" onClick={onCancel} disabled={busy}>Cancelar</button>
          <button className="primary" onClick={onSubmit} disabled={busy}>{busy ? "Confirmando..." : "Confirmar"}</button>
        </div>
      </div>
    </div>
  );
}

export function TransactionTable({ transactions, busy, onConfirm, onEdit, onDelete }: { transactions: Transaction[]; busy: boolean; onConfirm: (transaction: Transaction) => void; onEdit: (transaction: Transaction) => void; onDelete: (transaction: Transaction) => void }) {
  if (transactions.length === 0) {
    return <div className="empty-state">Nenhum lançamento encontrado para os filtros atuais.</div>;
  }

  return (
    <div className="table-wrap">
      <table className="transactions-table">
        <thead>
          <tr>
            <th>Data</th>
            <th>Origem</th>
            <th>Tipo</th>
            <th>Classe</th>
            <th>Categoria</th>
            <th>Descrição</th>
            <th>Valor</th>
            <th>Situação</th>
            <th>Ações</th>
          </tr>
        </thead>
        <tbody>
          {transactions.map((transaction) => (
            <tr key={transaction.id}>
              <td data-label="Data">{formatDateBR(transaction.status === "realized" && transaction.realized_date ? transaction.realized_date : transaction.expected_date)}</td>
              <td data-label="Origem">{originLabel(transaction.origin_code)}</td>
              <td data-label="Tipo">{typeLabel(transaction.type)}</td>
              <td data-label="Classe">{classLabel(transaction.class)}</td>
              <td data-label="Categoria">{transaction.category_name}</td>
              <td data-label="Descrição">{transaction.description}</td>
              <td data-label="Valor">{formatCents(transaction.status === "realized" && transaction.realized_amount_cents !== null ? transaction.realized_amount_cents : transaction.expected_amount_cents)}</td>
              <td data-label="Situação"><span className={`badge ${transaction.status}`}>{statusLabel(transaction.status)}</span></td>
              <td data-label="Ações" className="row-actions">
                {transaction.status === "pending" && <button onClick={() => onConfirm(transaction)} disabled={busy}>Confirmar</button>}
                <button onClick={() => onEdit(transaction)} disabled={busy}>Editar</button>
                <button className="danger-text" onClick={() => onDelete(transaction)} disabled={busy}>Excluir</button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export function centsFieldValue(value: number | null): string {
  return value === null ? "" : centsToInput(value);
}

export function CashflowChart({ dashboard }: { dashboard: Dashboard }) {
  const width = 760;
  const height = 270;
  const left = 18;
  const right = 18;
  const top = 20;
  const bottom = 48;
  const chartWidth = width - left - right;
  const chartHeight = height - top - bottom;
  const hasData = dashboard.monthly.some((point) => point.realized_income_cents > 0 || point.realized_expense_cents > 0);

  if (!hasData) {
    return (
      <section className="panel chart-panel">
        <div className="panel-heading">
          <div>
            <p className="section-eyebrow">Fluxo realizado</p>
            <h2>Receitas e despesas</h2>
          </div>
        </div>
        <div className="chart-empty">Ainda não há valores realizados. Crie ou confirme um lançamento para começar.</div>
      </section>
    );
  }

  const maxValue = Math.max(1, ...dashboard.monthly.flatMap((point) => [point.realized_income_cents, point.realized_expense_cents]));
  const pointX = (index: number) => left + (index / Math.max(1, dashboard.monthly.length - 1)) * chartWidth;
  const pointY = (value: number) => top + chartHeight - (value / maxValue) * chartHeight;
  const linePath = (key: "income" | "expense") => dashboard.monthly.map((point, index) => {
    const value = key === "income" ? point.realized_income_cents : point.realized_expense_cents;
    return `${index === 0 ? "M" : "L"}${pointX(index)},${pointY(value)}`;
  }).join(" ");
  const areaPath = (key: "income" | "expense") => `${linePath(key)} L${pointX(dashboard.monthly.length - 1)},${top + chartHeight} L${left},${top + chartHeight} Z`;

  return (
    <section className="panel chart-panel">
      <div className="panel-heading">
        <div>
          <p className="section-eyebrow">Fluxo realizado</p>
          <h2>Receitas e despesas</h2>
        </div>
        <div className="chart-legend">
          <span className="legend income">Receitas</span>
          <span className="legend expense">Despesas</span>
        </div>
      </div>
      <svg className="cashflow-chart" viewBox={`0 0 ${width} ${height}`} role="img" aria-label="Receitas e despesas realizadas nos últimos seis meses">
        <defs>
          <linearGradient id="income-area" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#0f9f82" stopOpacity="0.22" />
            <stop offset="100%" stopColor="#0f9f82" stopOpacity="0" />
          </linearGradient>
          <linearGradient id="expense-area" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#e05a66" stopOpacity="0.16" />
            <stop offset="100%" stopColor="#e05a66" stopOpacity="0" />
          </linearGradient>
        </defs>
        {[0, 0.25, 0.5, 0.75, 1].map((ratio) => (
          <line key={ratio} className="chart-grid-line" x1={left} x2={width - right} y1={top + chartHeight * ratio} y2={top + chartHeight * ratio} />
        ))}
        <path d={areaPath("income")} fill="url(#income-area)" />
        <path d={areaPath("expense")} fill="url(#expense-area)" />
        <path className="chart-line income" d={linePath("income")} />
        <path className="chart-line expense" d={linePath("expense")} />
        {dashboard.monthly.map((point, index) => (
          <g key={point.month}>
            <circle className="chart-dot income" cx={pointX(index)} cy={pointY(point.realized_income_cents)} r="4" />
            <circle className="chart-dot expense" cx={pointX(index)} cy={pointY(point.realized_expense_cents)} r="4" />
            <text className="chart-label" x={pointX(index)} y={height - 18} textAnchor="middle">
              {monthLabel(point.month).split(" ")[0].toLowerCase()}
            </text>
          </g>
        ))}
      </svg>
      <div className="chart-summary">
        <span>Máximo do período: <strong>{formatCents(maxValue)}</strong></span>
        <span>Saldo realizado: <strong>{formatCents(dashboard.realized_balance_cents)}</strong></span>
      </div>
    </section>
  );
}
