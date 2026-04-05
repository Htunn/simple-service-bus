const API_BASE = "/api/v1";

function headers(apiKey?: string): HeadersInit {
  const h: HeadersInit = { "Content-Type": "application/json" };
  if (apiKey) h["X-API-Key"] = apiKey;
  return h;
}

export interface HealthResponse {
  status: string;
  timestamp: string;
}

export interface InfoResponse {
  name: string;
  version: string;
  broker?: string;
}

export interface Route {
  id: string;
  name: string;
  description: string;
  destinations: string[];
  priority: number;
  enabled: boolean;
}

export interface ConfigResponse {
  address: string;
  [key: string]: unknown;
}

async function fetchJSON<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, init);
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error || `HTTP ${res.status}`);
  }
  if (res.status === 204) return undefined as unknown as T;
  return res.json();
}

export const api = {
  health: () => fetchJSON<HealthResponse>(`${API_BASE}/health`),
  info: (key?: string) =>
    fetchJSON<InfoResponse>(`${API_BASE}/info`, { headers: headers(key) }),
  config: (key?: string) =>
    fetchJSON<ConfigResponse>(`${API_BASE}/config`, { headers: headers(key) }),
  listRoutes: (key?: string) =>
    fetchJSON<Route[]>(`${API_BASE}/routes`, { headers: headers(key) }),
  getRoute: (id: string, key?: string) =>
    fetchJSON<Route>(`${API_BASE}/routes/${encodeURIComponent(id)}`, {
      headers: headers(key),
    }),
  createRoute: (route: Omit<Route, never>, key?: string) =>
    fetchJSON<Route>(`${API_BASE}/routes`, {
      method: "POST",
      headers: headers(key),
      body: JSON.stringify(route),
    }),
  deleteRoute: (id: string, key?: string) =>
    fetchJSON<void>(`${API_BASE}/routes/${encodeURIComponent(id)}`, {
      method: "DELETE",
      headers: headers(key),
    }),
  publish: (topic: string, body: unknown, key?: string) =>
    fetchJSON<{ status: string; message_id: string }>(
      `${API_BASE}/publish/${encodeURIComponent(topic)}`,
      { method: "POST", headers: headers(key), body: JSON.stringify(body) }
    ),
};
