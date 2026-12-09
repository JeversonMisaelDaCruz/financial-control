"use client";

import { useCallback, useEffect, useState } from "react";
import { Pencil, Plus, Target, Trash2 } from "lucide-react";
import { api } from "./api";
import { centsToInput, formatCents, formatPercent, parseBRLInput } from "./format";
import type { Category, Planning } from "./types";

interface BudgetForm {
  month: string;
  category_id: string;
  origin_code: string;
  limit: string;
}

export function PlanningView({ month, origin, categories, onChanged, refreshKey }: { month: string; origin: string; categories: Category[]; onChanged: () => Promise<void> | void; refreshKey: number }) {
  const [planning, setPlanning] = useState<Planning | null>(null);
  const [budgetForm, setBudgetForm] = useState<BudgetForm>({ month, category_id: "", origin_code: origin, limit: "" });
  const [editingBudget, setEditingBudget] = useState<number | null>(null);
  const [goalTarget, setGoalTarget] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    try {
      const result = await api<Planning>(`/api/planning?month=${month}&origin=${origin}`);
      setPlanning(result);
      setGoalTarget(result.goal ? centsToInput(result.goal.target_cents) : "");
      setError("");
    } catch (loadError) {
      setError(loadError instanceof Error ? loadError.message : "Erro ao carregar planejamento");
    }
  }, [month, origin, refreshKey]);

  useEffect(() => {
    setBudgetForm((current) => ({ ...current, month, origin_code: origin }));
    void load();
  }, [month, origin, load]);

  async function submitBudget() {
    const limitCents = parseBRLInput(budgetForm.limit);
    if (!budgetForm.category_id || limitCents === null || limitCents <= 0) {
      setError("Informe categoria e limite válido.");
      return;
    }
    setBusy(true);
    try {
      const payload = {
        month: budgetForm.month,
        category_id: Number(budgetForm.category_id),
        origin_code: budgetForm.origin_code,
        limit_cents: limitCents,
      };
      await api(editingBudget ? `/api/budgets/${editingBudget}` : "/api/budgets", {
        method: editingBudget ? "PUT" : "POST",
        body: JSON.stringify(payload),
      });
      setEditingBudget(null);
      setBudgetForm({ month, category_id: "", origin_code: origin, limit: "" });
      await load();
      await onChanged();
    } catch (submitError) {
      setError(submitError instanceof Error ? submitError.message : "Erro ao salvar orçamento");
    } finally {
      setBusy(false);
    }
  }

  async function deleteBudget(id: number) {
    if (!window.confirm("Excluir este orçamento?")) return;
    setBusy(true);
    try {
      await api(`/api/budgets/${id}`, { method: "DELETE" });
      await load();
    } catch (deleteError) {
      setError(deleteError instanceof Error ? deleteError.message : "Erro ao excluir orçamento");
    } finally {
      setBusy(false);
    }
  }

  async function submitGoal() {
    const targetCents = parseBRLInput(goalTarget);
    if (targetCents === null || targetCents <= 0) {
      setError("Informe uma meta válida.");
      return;
    }
    setBusy(true);
    try {
      await api("/api/savings-goals", {
        method: "PUT",
        body: JSON.stringify({ month, origin_code: origin, target_cents: targetCents }),
      });
      await load();
      await onChanged();
    } catch (goalError) {
      setError(goalError instanceof Error ? goalError.message : "Erro ao salvar meta");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="planning-layout">
      <section className="panel">
        <div className="panel-heading">
          <div><p className="section-eyebrow">Limites por categoria</p><h2>Orçamentos do mês</h2></div>
        </div>
        {error && <div className="notice error">{error}</div>}
        <div className="form-grid planning-form">
          <label>Categoria<select value={budgetForm.category_id} onChange={(event) => setBudgetForm({ ...budgetForm, category_id: event.target.value })}><option value="">Selecione</option>{categories.map((category) => <option key={category.id} value={category.id}>{category.name}</option>)}</select></label>
          <label>Origem<select value={budgetForm.origin_code} onChange={(event) => setBudgetForm({ ...budgetForm, origin_code: event.target.value })}><option value="all">Consolidado</option><option value="cpf">CPF</option><option value="cnpj">CNPJ</option></select></label>
          <label>Limite em reais<input inputMode="decimal" value={budgetForm.limit} onChange={(event) => setBudgetForm({ ...budgetForm, limit: event.target.value })} /></label>
          <div className="form-action"><button className="primary" onClick={submitBudget} disabled={busy}><Plus size={16} />{editingBudget ? "Salvar alterações" : "Adicionar orçamento"}</button></div>
        </div>

        <div className="budget-grid">
          {planning?.budgets.map((budget) => (
            <article className={`budget-card ${budget.status}`} key={budget.id}>
              <div className="budget-heading">
                <div><strong>{budget.category_name}</strong><span>{budget.origin_code === "all" ? "Consolidado" : budget.origin_code.toUpperCase()}</span></div>
                <div className="row-actions"><button onClick={() => { setEditingBudget(budget.id); setBudgetForm({ month: budget.month, category_id: String(budget.category_id), origin_code: budget.origin_code, limit: centsToInput(budget.limit_cents) }); }}><Pencil size={14} />Editar</button><button className="danger-text" onClick={() => deleteBudget(budget.id)}><Trash2 size={14} />Excluir</button></div>
              </div>
              <div className="budget-values"><strong>{formatCents(budget.consumed_cents)}</strong><span>de {formatCents(budget.limit_cents)}</span></div>
              <div className="progress-track"><div className="progress-fill" style={{ width: `${Math.min(100, budget.percent)}%` }} /></div>
              <div className="budget-footer"><span>{formatPercent(budget.percent)} consumido</span><span>{budget.remaining_cents < 0 ? "Excedido em " : "Restante "}{formatCents(Math.abs(budget.remaining_cents))}</span></div>
              <span className={`budget-status ${budget.status}`}>{budget.status === "normal" ? "Dentro do limite" : budget.status === "attention" ? "Atenção ao limite" : "Limite excedido"}</span>
            </article>
          ))}
          {planning && planning.budgets.length === 0 && <div className="empty-state">Nenhum orçamento nesta visão. Adicione um limite para acompanhar seus gastos.</div>}
        </div>
      </section>

      <section className="panel goal-panel">
        <div className="panel-heading"><div><p className="section-eyebrow">Meta mensal</p><h2>Economia</h2></div><Target size={22} /></div>
        <label>Valor da meta em reais<input inputMode="decimal" value={goalTarget} onChange={(event) => setGoalTarget(event.target.value)} /></label>
        <button className="primary full-width" onClick={submitGoal} disabled={busy}>Salvar meta</button>
        {planning?.goal ? (
          <div className="goal-result">
            <div className="goal-values"><span>Progresso</span><strong>{formatCents(planning.goal.progress_cents)}</strong></div>
            <div className="progress-track"><div className="progress-fill goal" style={{ width: `${Math.min(100, Math.max(0, planning.goal.progress_cents / planning.goal.target_cents * 100))}%` }} /></div>
            {planning.goal.achieved ? <p className="goal-achieved">Meta atingida.</p> : <p>Faltam <strong>{formatCents(planning.goal.remaining_cents)}</strong> para atingir a meta.</p>}
          </div>
        ) : <p className="empty-state">Defina uma meta para acompanhar quanto deseja economizar neste mês.</p>}
      </section>
    </div>
  );
}
