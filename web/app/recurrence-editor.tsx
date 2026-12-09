"use client";

import { useEffect, useMemo, useState } from "react";
import { api } from "./api";
import { centsToInput, currentDate, currentMonth, formatCents, formatDateBR, parseBRLInput } from "./format";
import type { Category, Recurrence, RecurrencePreviewItem } from "./types";

interface EditorForm {
  origin_code: string;
  type: string;
  category_id: string;
  description: string;
  amount: string;
  day_of_month: string;
  start_month: string;
  end_month: string;
}

export function RecurrenceEditor({ recurrence, categories, onClose, onSaved }: { recurrence: Recurrence | null; categories: Category[]; onClose: () => void; onSaved: () => Promise<void> | void }) {
  const [form, setForm] = useState<EditorForm>(() => recurrence ? {
    origin_code: recurrence.origin_code,
    type: recurrence.type,
    category_id: String(recurrence.category_id),
    description: recurrence.description,
    amount: centsToInput(recurrence.expected_amount_cents),
    day_of_month: String(recurrence.day_of_month),
    start_month: recurrence.start_month,
    end_month: recurrence.end_month ?? "",
  } : {
    origin_code: "cpf",
    type: "income",
    category_id: "",
    description: "",
    amount: "",
    day_of_month: String(Number(currentDate().slice(8, 10))),
    start_month: currentMonth(),
    end_month: "",
  });
  const [preview, setPreview] = useState<RecurrencePreviewItem[]>([]);
  const [duplicates, setDuplicates] = useState<Recurrence[]>([]);
  const [confirmDuplicate, setConfirmDuplicate] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const cents = useMemo(() => parseBRLInput(form.amount), [form.amount]);

  function update(patch: Partial<EditorForm>) {
    setForm((current) => ({ ...current, ...patch }));
  }

  function body(amountCents: number) {
    return {
      origin_code: form.origin_code,
      type: form.type,
      category_id: Number(form.category_id),
      description: form.description.trim(),
      expected_amount_cents: amountCents,
      day_of_month: Number(form.day_of_month),
      start_month: form.start_month,
      end_month: form.end_month,
    };
  }

  useEffect(() => {
    if (!form.category_id || !form.description.trim() || cents === null || cents <= 0 || !form.day_of_month || !form.start_month) {
      setPreview([]);
      return;
    }
    let active = true;
    const timeout = window.setTimeout(async () => {
      try {
        const result = await api<RecurrencePreviewItem[]>("/api/recurrences/preview", {
          method: "POST",
          body: JSON.stringify(body(cents)),
        });
        if (active) setPreview(result);
      } catch {
        if (active) setPreview([]);
      }
    }, 250);
    return () => {
      active = false;
      window.clearTimeout(timeout);
    };
  }, [form, cents]);

  async function submit(force = false) {
    setError("");
    if (!form.category_id || !form.description.trim() || cents === null || cents <= 0) {
      setError("Preencha categoria, descrição e um valor válido.");
      return;
    }
    setBusy(true);
    try {
      const payload = body(cents);
      if (!recurrence && !force) {
        const matches = await api<Recurrence[]>("/api/recurrences/check-duplicate", {
          method: "POST",
          body: JSON.stringify(payload),
        });
        if (matches.length > 0) {
          setDuplicates(matches);
          setConfirmDuplicate(true);
          return;
        }
      }
      if (recurrence) {
        await api(`/api/recurrences/${recurrence.id}`, { method: "PUT", body: JSON.stringify(payload) });
      } else {
        await api("/api/recurrences", { method: "POST", body: JSON.stringify(payload) });
      }
      await onSaved();
      onClose();
    } catch (submitError) {
      setError(submitError instanceof Error ? submitError.message : "Erro ao salvar recorrência");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="modal-backdrop" role="dialog" aria-modal="true">
      <div className="modal modal-large">
        <div className="panel-heading">
          <div>
            <p className="section-eyebrow">Modelo mensal</p>
            <h2>{recurrence ? "Editar recorrência" : "Nova recorrência"}</h2>
          </div>
          <button className="secondary" onClick={onClose} disabled={busy}>Cancelar</button>
        </div>
        {error && <div className="notice error">{error}</div>}
        <div className="form-grid">
          <label>Origem<select value={form.origin_code} onChange={(event) => update({ origin_code: event.target.value })}><option value="cpf">CPF</option><option value="cnpj">CNPJ</option></select></label>
          <label>Tipo<select value={form.type} onChange={(event) => update({ type: event.target.value })}><option value="income">Receita</option><option value="expense">Despesa</option></select></label>
          <label>Categoria<select value={form.category_id} onChange={(event) => update({ category_id: event.target.value })}><option value="">Selecione</option>{categories.map((category) => <option key={category.id} value={category.id}>{category.name}</option>)}</select></label>
          <label>Valor em reais<input inputMode="decimal" value={form.amount} onChange={(event) => update({ amount: event.target.value })} /></label>
          <label>Dia do mês<input type="number" min="1" max="31" value={form.day_of_month} onChange={(event) => update({ day_of_month: event.target.value })} /></label>
          <label>Mês inicial<input type="month" value={form.start_month} onChange={(event) => update({ start_month: event.target.value })} /></label>
          <label>Mês final opcional<input type="month" value={form.end_month} onChange={(event) => update({ end_month: event.target.value })} /></label>
          <label className="span-2">Descrição<input value={form.description} onChange={(event) => update({ description: event.target.value })} /></label>
        </div>

        <section className="recurrence-preview">
          <h3>Próximas seis ocorrências</h3>
          {preview.length === 0 ? <p>Preencha os campos para visualizar as datas.</p> : (
            <ul>{preview.map((item) => <li key={item.date}><span>{formatDateBR(item.date)}</span><strong>{formatCents(item.amount_cents)}</strong></li>)}</ul>
          )}
        </section>

        {confirmDuplicate && (
          <div className="duplicate-warning">
            <strong>Encontramos uma possível duplicidade</strong>
            <p>Os modelos abaixo têm origem, tipo, categoria, dia e valor equivalentes com períodos sobrepostos.</p>
            <ul>{duplicates.map((item) => <li key={item.id}>{item.description} — início em {item.start_month}</li>)}</ul>
            <div className="actions">
              <button className="secondary" onClick={() => setConfirmDuplicate(false)}>Revisar</button>
              <button className="primary" onClick={() => submit(true)} disabled={busy}>Criar mesmo assim</button>
            </div>
          </div>
        )}

        {!confirmDuplicate && (
          <div className="actions">
            <button className="secondary" onClick={onClose} disabled={busy}>Cancelar</button>
            <button className="primary" onClick={() => submit()} disabled={busy}>{busy ? "Salvando..." : recurrence ? "Salvar alterações" : "Criar recorrência"}</button>
          </div>
        )}
      </div>
    </div>
  );
}
