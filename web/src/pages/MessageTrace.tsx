import { useState } from "react";
import type { FormEvent } from "react";

interface TraceEntry {
  id: string;
  topic: string;
  timestamp: string;
  headers: Record<string, string>;
  body: string;
  status: "delivered" | "pending" | "failed";
}

export default function MessageTrace() {
  const [messageId, setMessageId] = useState("");
  const [traces, setTraces] = useState<TraceEntry[]>([]);
  const [searched, setSearched] = useState(false);

  const handleSearch = (e: FormEvent) => {
    e.preventDefault();
    setSearched(true);
    // Demo: in production this would call a trace API endpoint
    if (messageId) {
      setTraces([
        {
          id: messageId,
          topic: "orders.new",
          timestamp: new Date().toISOString(),
          headers: { "Content-Type": "application/json", "X-Trace-ID": messageId },
          body: '{"demo": true}',
          status: "delivered",
        },
      ]);
    } else {
      setTraces([]);
    }
  };

  const handleReplay = (id: string) => {
    alert(`Replay message ${id} — would re-publish to original topic`);
  };

  return (
    <>
      <h1 className="page-title">Message Trace</h1>

      <form className="card" onSubmit={handleSearch}>
        <div className="form-group">
          <label>Message ID</label>
          <input value={messageId} onChange={(e) => setMessageId(e.target.value)} placeholder="Enter message UUID" />
        </div>
        <button type="submit" className="btn-primary">Search</button>
      </form>

      {searched && (
        <div className="card mt-2">
          <h3>Trace Results</h3>
          {traces.length === 0 ? (
            <p style={{ color: "var(--text-secondary)" }}>No messages found</p>
          ) : (
            traces.map((t) => (
              <div key={t.id} className="card" style={{ border: "1px solid var(--border)" }}>
                <div className="flex-between mb-1">
                  <span className="mono">{t.id}</span>
                  <span className={`badge ${t.status === "delivered" ? "success" : t.status === "failed" ? "danger" : "warning"}`}>
                    {t.status}
                  </span>
                </div>
                <p className="mb-1"><strong>Topic:</strong> <span className="mono">{t.topic}</span></p>
                <p className="mb-1"><strong>Time:</strong> <span className="mono">{t.timestamp}</span></p>
                <p className="mb-1"><strong>Headers:</strong></p>
                <pre className="mono" style={{ background: "var(--bg)", padding: "0.5rem", borderRadius: "4px", marginBottom: "0.5rem" }}>
                  {JSON.stringify(t.headers, null, 2)}
                </pre>
                <p className="mb-1"><strong>Body:</strong></p>
                <pre className="mono" style={{ background: "var(--bg)", padding: "0.5rem", borderRadius: "4px", marginBottom: "0.5rem" }}>
                  {t.body}
                </pre>
                <button className="btn-sm" onClick={() => handleReplay(t.id)}>Replay</button>
              </div>
            ))
          )}
        </div>
      )}
    </>
  );
}
