"use client";

import { useCallback, useEffect, useState } from "react";
import { Download } from "lucide-react";
import { api } from "./api";
import { formatCents, formatDateBR, formatPercent, monthLabel } from "./format";
import type { FinancialReport } from "./types";

export function ReportsView({ month, origin, refreshKey }: { month: string; origin: string; refreshKey: number }) {
  const [report, setReport] = useState<FinancialReport | null>(null);
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    try {
      const result = await api<FinancialReport>(`/api/reports?month=${month}&origin=${origin}`);
      setReport(result);
      setError("");
    } catch (loadError) {
      setError(loadError instanceof Error ? loadError.message : "Erro ao carregar relatório");
    }
  }, [month, origin, refreshKey]);

  useEffect(() => {
    void load();
  }, [load]);

  if (error) return <div className="notice error">{error}</div>;
  if (!report) return <div className="panel loading">Carregando relatório...</div>;

  return (
    <>
      <section className="panel report-header">
        <div>
          <p className="section-eyebrow">{monthLabel(report.month)}</p>
          <h2>Relatório financeiro</h2>
        </div>
        <a className="button secondary" href={`/api/reports.csv?month=${report.month}&origin=${report.origin}`}><Download size={16} />Exportar relatório CSV</a>
      </section>

      <section className="panel">
        <div className="panel-heading"><div><p className="section-eyebrow">Últimos doze meses</p><h2>Evolução mensal</h2></div></div>
        <MonthlyBars report={report} />
      </section>

      <div className="report-grid">
        <section className="panel">
          <div className="panel-heading"><div><p className="section-eyebrow">Ranking</p><h2>Maiores despesas</h2></div></div>
          {report.top_expenses.length === 0 ? <div className="empty-state">Nenhuma despesa realizada no período.</div> : (
            <ol className="expense-ranking">
              {report.top_expenses.map((expense) => (
                <li key={expense.id}>
                  <div><strong>{expense.description}</strong><span>{expense.category_name} · {expense.origin_code.toUpperCase()} · {formatDateBR(expense.date)}</span></div>
                  <strong>{formatCents(expense.amount_cents)}</strong>
                </li>
              ))}
            </ol>
          )}
        </section>

        <section className="panel">
          <div className="panel-heading"><div><p className="section-eyebrow">Participação</p><h2>Categorias dominantes</h2></div></div>
          {report.categories.length === 0 ? <div className="empty-state">Nenhuma categoria com despesas no período.</div> : (
            <div className="category-report">
              {report.categories.map((category) => (
                <div className="category-report-row" key={category.category_id}>
                  <div><strong>{category.category_name}</strong><span>{formatCents(category.total_cents)} · {formatPercent(category.percent)}</span></div>
                  <div className="progress-track"><div className="progress-fill" style={{ width: `${category.percent}%` }} /></div>
                </div>
              ))}
            </div>
          )}
        </section>
      </div>

      <section className="panel">
        <div className="panel-heading"><div><p className="section-eyebrow">Comparativo</p><h2>CPF × CNPJ</h2></div></div>
        <div className="comparison-grid">
          {report.comparison.map((item) => (
            <article className="comparison-card" key={item.origin_code}>
              <h3>{item.origin_code.toUpperCase()}</h3>
              <dl>
                <div><dt>Receitas realizadas</dt><dd>{formatCents(item.income_cents)}</dd></div>
                <div><dt>Despesas realizadas</dt><dd>{formatCents(item.expense_cents)}</dd></div>
                <div><dt>Saldo realizado</dt><dd>{formatCents(item.realized_balance_cents)}</dd></div>
                <div><dt>Saldo projetado</dt><dd>{formatCents(item.projected_balance_cents)}</dd></div>
              </dl>
            </article>
          ))}
        </div>
      </section>
    </>
  );
}

function MonthlyBars({ report }: { report: FinancialReport }) {
  const maxValue = Math.max(1, ...report.monthly.flatMap((point) => [point.income_cents, point.expense_cents]));
  return (
    <div className="report-bars" role="img" aria-label="Evolução mensal de receitas e despesas">
      {report.monthly.map((point) => (
        <div className="report-bar-group" key={point.month} title={`${monthLabel(point.month)}: receitas ${formatCents(point.income_cents)}, despesas ${formatCents(point.expense_cents)}`}>
          <div className="report-bar-pair">
            <div className="report-bar income" style={{ height: `${point.income_cents / maxValue * 100}%` }} />
            <div className="report-bar expense" style={{ height: `${point.expense_cents / maxValue * 100}%` }} />
          </div>
          <span>{monthLabel(point.month).split(" ")[0].toLowerCase()}</span>
          <strong>{formatCents(point.balance_cents)}</strong>
        </div>
      ))}
    </div>
  );
}
