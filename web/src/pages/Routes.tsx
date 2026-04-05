import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { api } from "../api";
import type { Route } from "../api";

export default function RoutesPage() {
  const [routes, setRoutes] = useState<Route[]>([]);
  const [error, setError] = useState("");
  const [showForm, setShowForm] = useState(false);

  const [formId, setFormId] = useState("");
  const [formName, setFormName] = useState("");
  const [formDesc, setFormDesc] = useState("");
  const [formDests, setFormDests] = useState("");
  const [formPriority, setFormPriority] = useState("10");
  const [formEnabled, setFormEnabled] = useState(true);

  const load = () => {
    api.listRoutes().then(setRoutes).catch((e) => setError(e.message));
  };

  useEffect(load, []);

  const handleCreate = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    try {
      await api.createRoute({
        id: formId,
        name: formName,
        description: formDesc,
        destinations: formDests.split(",").map((d) => d.trim()).filter(Boolean),
        priority: parseInt(formPriority) || 0,
        enabled: formEnabled,
      });
      setShowForm(false);
      setFormId(""); setFormName(""); setFormDesc(""); setFormDests(""); setFormPriority("10");
      load();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Failed");
    }
  };

  const handleDelete = async (id: string) => {
    if (!confirm(`Delete route "${id}"?`)) return;
    try {
      await api.deleteRoute(id);
      load();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Failed");
    }
  };

  return (
    <>
      <div className="flex-between mb-2">
        <h1 className="page-title" style={{ marginBottom: 0 }}>Routes</h1>
        <button className="btn-primary" onClick={() => setShowForm(!showForm)}>
          {showForm ? "Cancel" : "+ New Route"}
        </button>
      </div>
      {error && <p className="error-msg mb-1">{error}</p>}

      {showForm && (
        <form className="card mb-2" onSubmit={handleCreate}>
          <div className="grid grid-2">
            <div className="form-group">
              <label>ID *</label>
              <input value={formId} onChange={(e) => setFormId(e.target.value)} required />
            </div>
            <div className="form-group">
              <label>Name</label>
              <input value={formName} onChange={(e) => setFormName(e.target.value)} />
            </div>
            <div className="form-group">
              <label>Destinations * (comma-separated)</label>
              <input value={formDests} onChange={(e) => setFormDests(e.target.value)} required placeholder="topic1, topic2" />
            </div>
            <div className="form-group">
              <label>Priority</label>
              <input type="number" value={formPriority} onChange={(e) => setFormPriority(e.target.value)} />
            </div>
          </div>
          <div className="form-group">
            <label>Description</label>
            <input value={formDesc} onChange={(e) => setFormDesc(e.target.value)} />
          </div>
          <div className="form-group">
            <label>
              <input type="checkbox" checked={formEnabled} onChange={(e) => setFormEnabled(e.target.checked)} style={{ width: "auto", marginRight: "0.5rem" }} />
              Enabled
            </label>
          </div>
          <button type="submit" className="btn-primary">Create Route</button>
        </form>
      )}

      <div className="card">
        {routes.length === 0 ? (
          <p style={{ color: "var(--text-secondary)" }}>No routes. Click "+ New Route" to create one.</p>
        ) : (
          <table>
            <thead>
              <tr><th>ID</th><th>Name</th><th>Destinations</th><th>Priority</th><th>Status</th><th></th></tr>
            </thead>
            <tbody>
              {routes.map((r) => (
                <tr key={r.id}>
                  <td className="mono">{r.id}</td>
                  <td>{r.name || "—"}</td>
                  <td className="mono">{r.destinations?.join(", ")}</td>
                  <td>{r.priority}</td>
                  <td><span className={`badge ${r.enabled ? "success" : "warning"}`}>{r.enabled ? "Active" : "Disabled"}</span></td>
                  <td><button className="btn-danger btn-sm" onClick={() => handleDelete(r.id)}>Delete</button></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </>
  );
}
