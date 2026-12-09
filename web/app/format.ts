import type { Transaction } from "./types";

const moneyFormatter = new Intl.NumberFormat("pt-BR", {
  style: "currency",
  currency: "BRL",
});

export function formatCents(value: number): string {
  return moneyFormatter.format(value / 100);
}

export function parseBRLInput(value: string): number | null {
  const raw = value.trim().replace(/\s/g, "").replace(/^R\$/i, "");
  let normalized = raw;
  if (raw.includes(",")) {
    normalized = raw.replace(/\./g, "").replace(",", ".");
  } else if (/^\d{1,3}(\.\d{3})+$/.test(raw)) {
    normalized = raw.replace(/\./g, "");
  }
  if (!/^\d+(\.\d{1,2})?$/.test(normalized)) {
    return null;
  }
  const cents = Math.round(Number(normalized) * 100);
  return Number.isSafeInteger(cents) ? cents : null;
}

export function centsToInput(value: number): string {
  return (value / 100).toFixed(2).replace(".", ",");
}

export function currentMonth(): string {
  return currentDate().slice(0, 7);
}

export function currentDate(): string {
  const date = new Date();
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

export function monthLabel(month: string): string {
  const date = new Date(`${month}-01T00:00:00Z`);
  const formatted = new Intl.DateTimeFormat("pt-BR", { month: "long", year: "numeric", timeZone: "UTC" }).format(date);
  return formatted.charAt(0).toUpperCase() + formatted.slice(1);
}

export function formatPercent(value: number): string {
  return `${new Intl.NumberFormat("pt-BR", { minimumFractionDigits: 1, maximumFractionDigits: 1 }).format(value)}%`;
}

export function formatDateBR(value: string): string {
  if (!value) {
    return "";
  }
  const [year, month, day] = value.split("-");
  return `${day}/${month}/${year}`;
}

export function typeLabel(value: string): string {
  return value === "income" ? "Receita" : "Despesa";
}

export function classLabel(value: string): string {
  return value === "fixed" ? "Fixo" : "Variável";
}

export function statusLabel(value: string): string {
  return value === "pending" ? "Previsto" : "Realizado";
}

export function originLabel(value: string): string {
  return value.toUpperCase();
}

export function transactionActiveDate(transaction: Transaction): string {
  if (transaction.status === "realized" && transaction.realized_date) {
    return transaction.realized_date;
  }
  return transaction.expected_date;
}

export function transactionActiveAmount(transaction: Transaction): number {
  if (transaction.status === "realized" && transaction.realized_amount_cents !== null) {
    return transaction.realized_amount_cents;
  }
  return transaction.expected_amount_cents;
}
