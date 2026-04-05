import { useEffect, useState } from "react";
import { api } from "../api";
import type { HealthResponse, InfoResponse, Route } from "../api";

export default function Dashboard() {
  const [health, setHealth] = useState<HealthResponse | null>(null);
  const [info, setInfo] = useState<InfoResponse | null>(null);
  const [routes, setRoutes] = useState<Route[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    api.health().then(setHealth).catch(() => setError("Cannot reach API"));
    api.info().then(setInfo).catch(() => { });
    api.listRoutes().then(setRoutes).catch(() => { });
  }, []);

  const healthy = health?.status === "healthy";

  return (
    <>
      <h1 className="page-title">Dashboard</h1>
      {error && <p className="error-msg">{error}</p>}
      <div className="grid grid-4">
        <div className="card">
          <h3>Status</h3>
          <span className={`badge ${healthy ? "success" : "danger"}`}>
            {healthy ? "Healthy" : "Unhealthy"}
          </span>
        </div>
        <div className="card">
          <h3>Version</h3>
          <p className="stat">{info?.version ?? "—"}</p>
        </div>
        <div className="card">
          <h3>Broker</h3>
          <p className="stat">{info?.broker ?? "—"}</p>
        </div>
        <div className="card">
          <h3>Routes</h3>
          <p className="stat">{routes.length}</p>
        </div>
      </div>

      <div className="card mt-2">
        <h3>Active Routes</h3>
        {routes.length === 0 ? (
          <p style={{ color: "var(--text-secondary)" }}>No routes configured</p>
        ) : (
          <table>
            <thead>
              <tr><th>ID</th><th>Name</th><th>Destinations</th><th>Priority</th><th>Enabled</th></tr>
            </thead>
            <tbody>
              {routes.map((r) => (
                <tr key={r.id}>
                  <td className="mono">{r.id}</td>
                  <td>{r.name || "—"}</td>
                  <td className="mono">{r.destinations?.join(", ")}</td>
                  <td>{r.priority}</td>
                  <td><span className={`badge ${r.enabled ? "success" : "warning"}`}>{r.enabled ? "Yes" : "No"}</span></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {health && (
        <div className="card mt-2">
          <h3>Last Health Check</h3>
          <p className="mono">{health.timestamp}</p>
        </div>
      )}
    </>
  );
}
