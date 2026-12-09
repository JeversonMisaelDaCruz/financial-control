export async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    ...init,
    headers: {
      ...(init?.body ? { "Content-Type": "application/json" } : {}),
      ...(init?.headers ?? {}),
    },
  });
  if (response.status === 204) {
    return undefined as T;
  }
  const text = await response.text();
  let payload: unknown = null;
  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = text;
    }
  }
  if (!response.ok) {
    const errors = typeof payload === "object" && payload !== null && "errors" in payload
      ? (payload as { errors?: Record<string, string> }).errors
      : undefined;
    const detail = errors ? Object.entries(errors).map(([field, message]) => `${field}: ${message}`).join(" ") : String(payload ?? `Erro ${response.status}`);
    throw new Error(detail);
  }
  return payload as T;
}
