"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  ArrowDownLeft,
  ArrowUpRight,
  BarChart3,
  CircleDollarSign,
  Download,
  LayoutDashboard,
  List,
  Plus,
  Repeat2,
  Settings2,
  TrendingUp,
  Target,
  Wallet,
} from "lucide-react";
import { CashflowChart, ConfirmModal, ScopeModal, SummaryCard, TransactionForm, TransactionTable } from "./components";
import type { Category, ConfirmState, Dashboard, Origin, Recurrence, RecurrencePayload, ScopeAction, Transaction, TransactionFilters, TransactionFormState } from "./types";
import { api } from "./api";
import { RecurrenceEditor } from "./recurrence-editor";
import { PlanningView } from "./planning";
import { ReportsView } from "./reports";
import { centsToInput, classLabel, currentDate, currentMonth, formatCents, monthLabel, parseBRLInput, typeLabel } from "./format";

type View = "overview" | "transactions" | "recurrences" | "planning" | "reports" | "settings";

const emptyFilters: TransactionFilters = {
  search: "",
  type: "",
  class: "",
  category_id: "",
  status: "",
  recurrence_id: "",
};

const viewTitles: Record<View, { title: string; description: string }> = {
  overview: { title: "Visão geral", description: "Acompanhe o que entrou, o que saiu e o que vem pela frente." },
  transactions: { title: "Lançamentos", description: "Consulte, filtre e atualize suas movimentações financeiras." },
  recurrences: { title: "Recorrências", description: "Gerencie os modelos que alimentam suas receitas e despesas fixas." },
  planning: { title: "Planejamento", description: "Defina limites de gastos e metas de economia para o mês." },
  reports: { title: "Relatórios", description: "Analise a evolução, as despesas e a comparação entre CPF e CNPJ." },
  settings: { title: "Configurações", description: "Organize categorias e saldos iniciais de CPF e CNPJ." },
};

function defaultForm(type = "income", recurrence = false): TransactionFormState {
  return {
    origin_code: "cpf",
    type,
    category_id: "",
    description: "",
    amount: "",
    date: currentDate(),
    status: "pending",
    recurrence,
    end_month: "",
  };
}

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : "Erro inesperado";
}

export default function Home() {
  const [activeView, setActiveView] = useState<View>("overview");
  const [month, setMonth] = useState(currentMonth());
  const [origin, setOrigin] = useState("all");
  const [filters, setFilters] = useState<TransactionFilters>(emptyFilters);
  const [searchInput, setSearchInput] = useState("");
  const [origins, setOrigins] = useState<Origin[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [recurrences, setRecurrences] = useState<Recurrence[]>([]);
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [dashboard, setDashboard] = useState<Dashboard | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState<TransactionFormState>(defaultForm());
  const [editing, setEditing] = useState<Transaction | null>(null);
  const [categoryName, setCategoryName] = useState("");
  const [editingCategory, setEditingCategory] = useState<Category | null>(null);
  const [categoryEditName, setCategoryEditName] = useState("");
  const [originInputs, setOriginInputs] = useState<Record<string, string>>({});
  const [scopeAction, setScopeAction] = useState<ScopeAction | null>(null);
  const [scopeChoice, setScopeChoice] = useState("current");
  const [confirming, setConfirming] = useState<ConfirmState | null>(null);
  const [recurrenceEditor, setRecurrenceEditor] = useState<{ recurrence: Recurrence | null } | null>(null);
  const [dataVersion, setDataVersion] = useState(0);
  const requestVersion = useRef(0);

  useEffect(() => {
    const storedMonth = window.localStorage.getItem("fc-month");
    const storedOrigin = window.localStorage.getItem("fc-origin");
    const storedView = window.localStorage.getItem("fc-view") as View | null;
    if (storedMonth && /^\d{4}-\d{2}$/.test(storedMonth)) setMonth(storedMonth);
    if (storedOrigin && ["all", "cpf", "cnpj"].includes(storedOrigin)) setOrigin(storedOrigin);
    if (storedView && storedView in viewTitles) setActiveView(storedView);
  }, []);

  useEffect(() => {
    window.localStorage.setItem("fc-month", month);
    window.localStorage.setItem("fc-origin", origin);
    window.localStorage.setItem("fc-view", activeView);
  }, [month, origin, activeView]);

  const transactionQuery = useMemo(() => {
    const params = new URLSearchParams({ month, origin });
    Object.entries(filters).forEach(([key, value]) => {
      if (value) params.set(key, value);
    });
    return params;
  }, [month, origin, filters]);

  const csvHref = useMemo(() => `/api/transactions.csv?${transactionQuery.toString()}`, [transactionQuery]);

  const loadStatic = useCallback(async () => {
    try {
      const [originData, categoryData, recurrenceData] = await Promise.all([
        api<Origin[]>("/api/origins"),
        api<Category[]>("/api/categories"),
        api<Recurrence[]>("/api/recurrences"),
      ]);
      setOrigins(originData);
      setCategories(categoryData);
      setRecurrences(recurrenceData);
      setOriginInputs((current) => {
        const next = { ...current };
        originData.forEach((item) => {
          if (next[item.code] === undefined) next[item.code] = centsToInput(item.initial_balance_cents);
        });
        return next;
      });
      setError("");
    } catch (loadError) {
      setError(errorMessage(loadError));
    }
  }, []);

  const load = useCallback(async () => {
    const version = ++requestVersion.current;
    setLoading(true);
    try {
      const [dashboardData, transactionData] = await Promise.all([
        api<Dashboard>(`/api/dashboard?month=${month}&origin=${origin}`),
        api<Transaction[]>(`/api/transactions?${transactionQuery.toString()}`),
      ]);
      if (version !== requestVersion.current) return;
      setDashboard(dashboardData);
      setTransactions(transactionData);
      setError("");
    } catch (loadError) {
      if (version === requestVersion.current) setError(errorMessage(loadError));
    } finally {
      if (version === requestVersion.current) setLoading(false);
    }
  }, [month, origin, transactionQuery]);

  async function refreshAll() {
    await Promise.all([loadStatic(), load()]);
    setDataVersion((current) => current + 1);
  }

  useEffect(() => {
    void loadStatic();
  }, [loadStatic]);

  useEffect(() => {
    void load();
    return () => {
      requestVersion.current += 1;
    };
  }, [load]);

  useEffect(() => {
    const timeout = window.setTimeout(() => {
      setFilters((current) => current.search === searchInput ? current : { ...current, search: searchInput });
    }, 350);
    return () => window.clearTimeout(timeout);
  }, [searchInput]);

  function selectView(view: View) {
    setActiveView(view);
  }

  function updateForm(patch: Partial<TransactionFormState>) {
    setForm((current) => ({ ...current, ...patch }));
  }

  function startNew(type: string, recurrence = false) {
    setEditing(null);
    setForm(defaultForm(type, recurrence));
    setShowForm(true);
    setMessage("");
  }

  function startEdit(transaction: Transaction) {
    const amount = transaction.status === "realized" && transaction.realized_amount_cents !== null
      ? transaction.realized_amount_cents
      : transaction.expected_amount_cents;
    const date = transaction.status === "realized" && transaction.realized_date ? transaction.realized_date : transaction.expected_date;
    setEditing(transaction);
    setForm({
      origin_code: transaction.origin_code,
      type: transaction.type,
      category_id: String(transaction.category_id),
      description: transaction.description,
      amount: centsToInput(amount),
      date,
      status: transaction.status,
      recurrence: Boolean(transaction.recurrence_id),
      end_month: "",
    });
    setShowForm(true);
    setMessage("");
  }

  function buildRecurrencePayload(cents: number): RecurrencePayload | null {
    if (!form.date) return null;
    return {
      origin_code: form.origin_code,
      type: form.type,
      description: form.description.trim(),
      category_id: Number(form.category_id),
      expected_amount_cents: cents,
      day_of_month: Number(form.date.slice(8, 10)),
      start_month: form.date.slice(0, 7),
      end_month: form.end_month,
    };
  }

  function transactionBody(cents: number, status: string) {
    const realized = status === "realized";
    return {
      origin_code: form.origin_code,
      type: form.type,
      class: "variable",
      category_id: Number(form.category_id),
      description: form.description.trim(),
      expected_amount_cents: cents,
      expected_date: form.date,
      realized_amount_cents: realized ? cents : null,
      realized_date: realized ? form.date : null,
      status,
    };
  }

  async function submitTransaction() {
    setMessage("");
    setError("");
    const parsedCents = parseBRLInput(form.amount);
    if (!form.category_id || !form.description.trim() || !form.date || parsedCents === null || parsedCents <= 0) {
      setError("Preencha categoria, descrição, data e um valor válido em reais.");
      return;
    }

    setBusy(true);
    try {
      if (editing) {
        if (editing.recurrence_id) {
          const payload = buildRecurrencePayload(parsedCents);
          if (!payload) throw new Error("Informe uma data válida.");
          setScopeAction({ kind: "edit", transaction: editing, payload });
          setScopeChoice("current");
          return;
        }
        await api<Transaction>(`/api/transactions/${editing.id}`, {
          method: "PATCH",
          body: JSON.stringify(transactionBody(parsedCents, editing.status)),
        });
      } else if (form.recurrence) {
        const payload = buildRecurrencePayload(parsedCents);
        if (!payload) throw new Error("Informe uma data válida para a recorrência.");
        await api("/api/recurrences", { method: "POST", body: JSON.stringify(payload) });
      } else {
        await api("/api/transactions", { method: "POST", body: JSON.stringify(transactionBody(parsedCents, form.status)) });
      }
      setMessage(editing ? "Lançamento atualizado." : "Lançamento criado.");
      setShowForm(false);
      setEditing(null);
      setForm(defaultForm());
      await refreshAll();
    } catch (submitError) {
      setError(errorMessage(submitError));
    } finally {
      setBusy(false);
    }
  }

  async function submitScopeAction() {
    if (!scopeAction || !scopeAction.transaction.recurrence_id) return;
    setBusy(true);
    try {
      if (scopeAction.kind === "edit" && scopeAction.payload) {
        await api(`/api/recurrences/${scopeAction.transaction.recurrence_id}`, {
          method: "PATCH",
          body: JSON.stringify({ ...scopeAction.payload, scope: scopeChoice, from_transaction_id: scopeAction.transaction.id }),
        });
      } else {
        await api(`/api/recurrences/${scopeAction.transaction.recurrence_id}`, {
          method: "DELETE",
          body: JSON.stringify({ scope: scopeChoice, from_transaction_id: scopeAction.transaction.id }),
        });
      }
      setMessage(scopeAction.kind === "edit" ? "Recorrência atualizada." : "Recorrência excluída.");
      setScopeAction(null);
      setShowForm(false);
      setEditing(null);
      setForm(defaultForm());
      await refreshAll();
    } catch (scopeError) {
      setError(errorMessage(scopeError));
    } finally {
      setBusy(false);
    }
  }

  function openConfirm(transaction: Transaction) {
    setConfirming({
      transaction,
      amount: centsToInput(transaction.expected_amount_cents),
      date: transaction.expected_date,
    });
  }

  async function submitConfirm() {
    if (!confirming) return;
    const cents = parseBRLInput(confirming.amount);
    if (cents === null || cents <= 0 || !confirming.date) {
      setError("Informe valor e data efetiva válidos.");
      return;
    }
    setBusy(true);
    try {
      await api(`/api/transactions/${confirming.transaction.id}/confirm`, {
        method: "POST",
        body: JSON.stringify({ realized_amount_cents: cents, realized_date: confirming.date }),
      });
      setMessage("Lançamento confirmado.");
      setConfirming(null);
      await load();
    } catch (confirmError) {
      setError(errorMessage(confirmError));
    } finally {
      setBusy(false);
    }
  }

  async function deleteTransaction(transaction: Transaction) {
    setMessage("");
    setError("");
    if (transaction.recurrence_id) {
      setScopeAction({ kind: "delete", transaction });
      setScopeChoice("current");
      return;
    }
    if (!window.confirm(`Excluir "${transaction.description}"?`)) return;
    setBusy(true);
    try {
      await api(`/api/transactions/${transaction.id}`, { method: "DELETE" });
      setMessage("Lançamento excluído.");
      await load();
    } catch (deleteError) {
      setError(errorMessage(deleteError));
    } finally {
      setBusy(false);
    }
  }

  async function submitCategory() {
    if (!categoryName.trim()) {
      setError("Informe o nome da categoria.");
      return;
    }
    setBusy(true);
    try {
      await api("/api/categories", { method: "POST", body: JSON.stringify({ name: categoryName.trim() }) });
      setCategoryName("");
      setMessage("Categoria criada.");
      await refreshAll();
    } catch (categoryError) {
      setError(errorMessage(categoryError));
    } finally {
      setBusy(false);
    }
  }

  async function submitCategoryEdit() {
    if (!editingCategory || !categoryEditName.trim()) {
      setError("Informe o nome da categoria.");
      return;
    }
    setBusy(true);
    try {
      await api(`/api/categories/${editingCategory.id}`, {
        method: "PATCH",
        body: JSON.stringify({ name: categoryEditName.trim() }),
      });
      setMessage("Categoria atualizada.");
      setEditingCategory(null);
      setCategoryEditName("");
      await refreshAll();
    } catch (categoryError) {
      setError(errorMessage(categoryError));
    } finally {
      setBusy(false);
    }
  }

  async function saveOrigin(originCode: string) {
    const cents = parseBRLInput(originInputs[originCode] ?? "0");
    if (cents === null || cents < 0) {
      setError("Informe um saldo inicial válido.");
      return;
    }
    setBusy(true);
    try {
      await api(`/api/origins/${originCode}`, { method: "PUT", body: JSON.stringify({ initial_balance_cents: cents }) });
      setMessage("Saldo inicial atualizado.");
      await refreshAll();
    } catch (originError) {
      setError(errorMessage(originError));
    } finally {
      setBusy(false);
    }
  }

  async function toggleRecurrence(recurrence: Recurrence) {
    setBusy(true);
    try {
      await api(`/api/recurrences/${recurrence.id}/status`, {
        method: "PATCH",
        body: JSON.stringify({ active: !recurrence.active }),
      });
      setMessage(recurrence.active ? "Recorrência pausada." : "Recorrência reativada.");
      await refreshAll();
    } catch (toggleError) {
      setError(errorMessage(toggleError));
    } finally {
      setBusy(false);
    }
  }

  function showFixedTransactions(recurrenceID: string) {
    setSearchInput("");
    setFilters({ ...emptyFilters, class: "fixed", recurrence_id: recurrenceID });
    selectView("transactions");
  }

  const currentView = viewTitles[activeView];
  const visibleRecurrences = origin === "all" ? recurrences : recurrences.filter((item) => item.origin_code === origin);
  const recentTransactions = transactions.slice(0, 6);

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <span className="brand-mark"><CircleDollarSign size={22} /></span>
          <span className="brand-name">Finanças</span>
        </div>
        <nav className="main-nav" aria-label="Navegação principal">
          <button className={activeView === "overview" ? "nav-item active" : "nav-item"} onClick={() => selectView("overview")}>
            <LayoutDashboard size={18} /><span>Visão geral</span>
          </button>
          <button className={activeView === "transactions" ? "nav-item active" : "nav-item"} onClick={() => selectView("transactions")}>
            <List size={18} /><span>Lançamentos</span>
          </button>
          <button className={activeView === "recurrences" ? "nav-item active" : "nav-item"} onClick={() => selectView("recurrences")}>
            <Repeat2 size={18} /><span>Recorrências</span>
            <span className="nav-count">{recurrences.length}</span>
          </button>
          <button className={activeView === "planning" ? "nav-item active" : "nav-item"} onClick={() => selectView("planning")}>
            <Target size={18} /><span>Planejamento</span>
          </button>
          <button className={activeView === "reports" ? "nav-item active" : "nav-item"} onClick={() => selectView("reports")}>
            <BarChart3 size={18} /><span>Relatórios</span>
          </button>
          <button className={activeView === "settings" ? "nav-item active" : "nav-item"} onClick={() => selectView("settings")}>
            <Settings2 size={18} /><span>Configurações</span>
          </button>
        </nav>
        <div className="sidebar-footer">
          <span className="status-dot" />
          <div>
            <strong>Modo local</strong>
            <span>Seus dados ficam neste dispositivo</span>
          </div>
        </div>
      </aside>

      <div className="app-main">
        <header className="topbar">
          <div>
            <p className="eyebrow">Espaço financeiro</p>
            <h1>{currentView.title}</h1>
            <p>{currentView.description}</p>
          </div>
          <div className="topbar-controls">
            <label>
              Mês
              <input type="month" value={month} onChange={(event) => setMonth(event.target.value)} />
            </label>
            <label>
              Origem
              <select value={origin} onChange={(event) => setOrigin(event.target.value)}>
                <option value="all">Consolidado</option>
                <option value="cpf">CPF</option>
                <option value="cnpj">CNPJ</option>
              </select>
            </label>
            <button className="primary new-entry" onClick={() => startNew("income")} disabled={busy}><Plus size={18} />Novo lançamento</button>
          </div>
        </header>

        <main className="workspace">
          {message && <div className="notice success">{message}</div>}
          {error && <div className="notice error">{error}</div>}

          {loading && !dashboard ? (
            <div className="panel loading">Carregando dados...</div>
          ) : dashboard ? (
            <>
              {activeView === "overview" && (
                <>
                  <section className="metric-grid">
                    <SummaryCard title="Receitas realizadas" value={formatCents(dashboard.realized_income_cents)} tone="good" icon={<ArrowUpRight size={20} />} />
                    <SummaryCard title="Despesas realizadas" value={formatCents(dashboard.realized_expense_cents)} tone="bad" icon={<ArrowDownLeft size={20} />} />
                    <SummaryCard title="Saldo projetado" value={formatCents(dashboard.projected_balance_cents)} tone="info" icon={<TrendingUp size={20} />} />
                    <SummaryCard title="Acumulado" value={formatCents(dashboard.accumulated_balance_cents)} icon={<Wallet size={20} />} />
                  </section>
                  <div className="dashboard-grid">
                    <CashflowChart dashboard={dashboard} />
                    <section className="panel month-insights">
                      <div className="panel-heading">
                        <div>
                          <p className="section-eyebrow">{monthLabel(month)}</p>
                          <h2>Resumo do mês</h2>
                        </div>
                        <BarChart3 size={20} />
                      </div>
                      <dl className="insight-list">
                        <div><dt>Saldo realizado</dt><dd>{formatCents(dashboard.realized_balance_cents)}</dd></div>
                        <div><dt>Receitas pendentes</dt><dd className="text-good">{formatCents(dashboard.pending_income_cents)}</dd></div>
                        <div><dt>Despesas pendentes</dt><dd className="text-bad">{formatCents(dashboard.pending_expense_cents)}</dd></div>
                        <div><dt>Saldo projetado</dt><dd>{formatCents(dashboard.projected_balance_cents)}</dd></div>
                      </dl>
                      <button className="secondary full-width" onClick={() => selectView("transactions")}>Ver todos os lançamentos</button>
                    </section>
                  </div>
                  <section className="panel">
                    <div className="panel-heading">
                      <div>
                        <p className="section-eyebrow">Atividade recente</p>
                        <h2>Últimos lançamentos</h2>
                      </div>
                      <button className="secondary" onClick={() => selectView("transactions")}>Ver todos</button>
                    </div>
                    <TransactionTable transactions={recentTransactions} busy={busy} onConfirm={openConfirm} onEdit={startEdit} onDelete={deleteTransaction} />
                  </section>
                </>
              )}

              {activeView === "transactions" && (
                <section className="panel">
                  <div className="panel-heading">
                    <div>
                      <p className="section-eyebrow">Movimentações</p>
                      <h2>{transactions.length} lançamentos</h2>
                    </div>
                    <div className="header-actions">
                      <a className="button secondary" href={csvHref}><Download size={16} />Exportar CSV</a>
                      <button className="primary" onClick={() => startNew("income")} disabled={busy}><Plus size={16} />Adicionar</button>
                    </div>
                  </div>
                  <div className="filters transaction-filters">
                    <input className="search-input" placeholder="Buscar descrição ou categoria" value={searchInput} onChange={(event) => setSearchInput(event.target.value)} />
                    <select value={filters.type} onChange={(event) => setFilters({ ...filters, type: event.target.value })}>
                      <option value="">Todos os tipos</option>
                      <option value="income">Receitas</option>
                      <option value="expense">Despesas</option>
                    </select>
                    <select value={filters.class} onChange={(event) => setFilters({ ...filters, class: event.target.value })}>
                      <option value="">Todas as classes</option>
                      <option value="fixed">Fixos</option>
                      <option value="variable">Variáveis</option>
                    </select>
                    <select value={filters.category_id} onChange={(event) => setFilters({ ...filters, category_id: event.target.value })}>
                      <option value="">Todas as categorias</option>
                      {categories.map((category) => <option key={category.id} value={category.id}>{category.name}</option>)}
                    </select>
                    <select value={filters.status} onChange={(event) => setFilters({ ...filters, status: event.target.value })}>
                      <option value="">Todas as situações</option>
                      <option value="pending">Previstos</option>
                      <option value="realized">Realizados</option>
                    </select>
                    <button className="secondary" onClick={() => { setSearchInput(""); setFilters(emptyFilters); }}>Limpar filtros</button>
                  </div>
                  <TransactionTable transactions={transactions} busy={busy} onConfirm={openConfirm} onEdit={startEdit} onDelete={deleteTransaction} />
                </section>
              )}

              {activeView === "recurrences" && (
                <section className="panel">
                  <div className="panel-heading">
                    <div>
                      <p className="section-eyebrow">Modelos mensais</p>
                      <h2>{visibleRecurrences.length} recorrências</h2>
                    </div>
                    <button className="primary" onClick={() => setRecurrenceEditor({ recurrence: null })} disabled={busy}><Plus size={16} />Nova recorrência</button>
                  </div>
                  {visibleRecurrences.length === 0 ? (
                    <div className="empty-state">Nenhuma recorrência cadastrada. Crie uma para automatizar seus lançamentos fixos.</div>
                  ) : (
                    <div className="table-wrap">
                      <table className="transactions-table recurrence-table">
                        <thead><tr><th>Descrição</th><th>Origem</th><th>Tipo</th><th>Dia</th><th>Valor</th><th>Início</th><th>Situação</th><th></th></tr></thead>
                        <tbody>
                          {visibleRecurrences.map((recurrence) => (
                            <tr key={recurrence.id}>
                              <td data-label="Descrição">{recurrence.description}</td>
                              <td data-label="Origem">{recurrence.origin_code.toUpperCase()}</td>
                              <td data-label="Tipo">{typeLabel(recurrence.type)}</td>
                              <td data-label="Dia">Dia {recurrence.day_of_month}</td>
                              <td data-label="Valor">{formatCents(recurrence.expected_amount_cents)}</td>
                              <td data-label="Início">{monthLabel(recurrence.start_month)}</td>
                              <td data-label="Situação"><span className={recurrence.active ? "badge realized" : "badge pending"}>{recurrence.active ? "Ativa" : "Inativa"}</span></td>
                              <td className="row-actions"><button onClick={() => showFixedTransactions(recurrence.id)}>Ver ocorrências</button><button onClick={() => setRecurrenceEditor({ recurrence })}>Editar</button><button onClick={() => toggleRecurrence(recurrence)} disabled={busy}>{recurrence.active ? "Pausar" : "Reativar"}</button></td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  )}
                </section>
              )}

              {activeView === "planning" && <PlanningView month={month} origin={origin} categories={categories} onChanged={refreshAll} refreshKey={dataVersion} />}
              {activeView === "reports" && <ReportsView month={month} origin={origin} refreshKey={dataVersion} />}
              {activeView === "settings" && (
                <div className="settings-grid">
                  <section className="panel">
                    <div className="panel-heading">
                      <div>
                        <p className="section-eyebrow">Organização</p>
                        <h2>Categorias</h2>
                      </div>
                    </div>
                    <div className="inline-form">
                      <input placeholder="Nova categoria" value={categoryName} onChange={(event) => setCategoryName(event.target.value)} />
                      <button className="primary" onClick={submitCategory} disabled={busy}><Plus size={16} />Adicionar</button>
                    </div>
                    <ul className="simple-list">
                      {categories.map((category) => (
                        <li key={category.id}>
                          {editingCategory?.id === category.id ? (
                            <div className="inline-form">
                              <input value={categoryEditName} onChange={(event) => setCategoryEditName(event.target.value)} />
                              <button className="primary" onClick={submitCategoryEdit} disabled={busy}>Salvar</button>
                              <button className="secondary" onClick={() => setEditingCategory(null)} disabled={busy}>Cancelar</button>
                            </div>
                          ) : (
                            <div className="category-row">
                              <span>{category.name}</span>
                              <button className="secondary" onClick={() => { setEditingCategory(category); setCategoryEditName(category.name); }} disabled={busy}>Editar</button>
                            </div>
                          )}
                        </li>
                      ))}
                    </ul>
                  </section>
                  <section className="panel">
                    <div className="panel-heading">
                      <div>
                        <p className="section-eyebrow">Ponto de partida</p>
                        <h2>Saldos iniciais</h2>
                      </div>
                    </div>
                    <div className="origin-list">
                      {origins.map((item) => (
                        <div className="origin-item" key={item.code}>
                          <strong>{item.name}</strong>
                          <label>
                            Saldo inicial
                            <input inputMode="decimal" value={originInputs[item.code] ?? centsToInput(item.initial_balance_cents)} onChange={(event) => setOriginInputs({ ...originInputs, [item.code]: event.target.value })} />
                          </label>
                          <button className="secondary" onClick={() => saveOrigin(item.code)} disabled={busy}>Salvar saldo</button>
                        </div>
                      ))}
                    </div>
                  </section>
                </div>
              )}
            </>
          ) : null}
        </main>
      </div>

      {showForm && (
        <div className="modal-backdrop" role="dialog" aria-modal="true">
          <div className="modal modal-large">
            <TransactionForm form={form} categories={categories} editing={editing} busy={busy} onChange={updateForm} onSubmit={submitTransaction} onCancel={() => { setShowForm(false); setEditing(null); setForm(defaultForm()); }} />
          </div>
        </div>
      )}
      {scopeAction && <ScopeModal action={scopeAction} choice={scopeChoice} setChoice={setScopeChoice} busy={busy} onSubmit={submitScopeAction} onCancel={() => setScopeAction(null)} />}
      {confirming && <ConfirmModal state={confirming} setState={setConfirming} busy={busy} onSubmit={submitConfirm} onCancel={() => setConfirming(null)} />}
      {recurrenceEditor && (
        <RecurrenceEditor
          key={recurrenceEditor.recurrence?.id ?? "new"}
          recurrence={recurrenceEditor.recurrence}
          categories={categories}
          onClose={() => setRecurrenceEditor(null)}
          onSaved={refreshAll}
        />
      )}
    </div>
  );
}
