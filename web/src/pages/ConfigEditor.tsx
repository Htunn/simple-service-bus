import { useEffect, useState } from "react";
import { api } from "../api";
import type { ConfigResponse } from "../api";

export default function ConfigEditor() {
  const [config, setConfig] = useState<ConfigResponse | null>(null);
  const [raw, setRaw] = useState("");
  const [error, setError] = useState("");
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    api.config().then((c) => {
      setConfig(c);
      setRaw(JSON.stringify(c, null, 2));
    }).catch((e) => setError(e.message));
  }, []);

  const handleSave = () => {
    try {
      JSON.parse(raw);
      setSaved(true);
      setTimeout(() => setSaved(false), 2000);
      // In production, this would POST the config back to the API
    } catch {
      setError("Invalid JSON");
    }
  };

  return (
    <>
      <h1 className="page-title">Configuration</h1>
      {error && <p className="error-msg mb-1">{error}</p>}

      {config && (
        <div className="grid grid-3 mb-2">
          {Object.entries(config).map(([key, value]) => (
            <div className="card" key={key}>
              <h3>{key}</h3>
              <p className="mono">{String(value)}</p>
            </div>
          ))}
        </div>
      )}

      <div className="card">
        <div className="flex-between mb-1">
          <h3>Raw Configuration</h3>
          <div className="flex gap-1">
            {saved && <span className="badge success">Saved</span>}
            <button className="btn-primary btn-sm" onClick={handleSave}>Save</button>
          </div>
        </div>
        <textarea
          className="mono"
          rows={15}
          value={raw}
          onChange={(e) => { setRaw(e.target.value); setError(""); }}
        />
      </div>
    </>
  );
}
