import { useState } from "react";

interface DLQMessage {
  id: string;
  originalTopic: string;
  error: string;
  timestamp: string;
  retries: number;
  body: string;
}

const DEMO_MESSAGES: DLQMessage[] = [
  {
    id: "dlq-001",
    originalTopic: "payments.process",
    error: "timeout: payment gateway unreachable",
    timestamp: new Date(Date.now() - 300000).toISOString(),
    retries: 3,
    body: '{"orderId":"ORD-123","amount":49.99}',
  },
  {
    id: "dlq-002",
    originalTopic: "orders.validate",
    error: "validation failed: missing required field 'address'",
    timestamp: new Date(Date.now() - 600000).toISOString(),
    retries: 1,
    body: '{"orderId":"ORD-456"}',
  },
];

export default function DLQViewer() {
  const [messages] = useState<DLQMessage[]>(DEMO_MESSAGES);
  const [selected, setSelected] = useState<DLQMessage | null>(null);

  const handleRetry = (id: string) => {
    alert(`Retrying message ${id} — would re-publish to original topic`);
  };

  const handleDiscard = (id: string) => {
    alert(`Discarding message ${id} — would permanently remove from DLQ`);
  };

  return (
    <>
      <h1 className="page-title">Dead Letter Queue</h1>

      <div className="card">
        <div className="flex-between mb-1">
          <h3>Failed Messages ({messages.length})</h3>
        </div>
        {messages.length === 0 ? (
          <p style={{ color: "var(--text-secondary)" }}>No dead letters — all messages processed successfully</p>
        ) : (
          <table>
            <thead>
              <tr><th>ID</th><th>Topic</th><th>Error</th><th>Retries</th><th>Time</th><th></th></tr>
            </thead>
            <tbody>
              {messages.map((m) => (
                <tr key={m.id} style={{ cursor: "pointer" }} onClick={() => setSelected(m)}>
                  <td className="mono">{m.id}</td>
                  <td className="mono">{m.originalTopic}</td>
                  <td style={{ color: "var(--danger)", maxWidth: 200, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap" }}>{m.error}</td>
                  <td>{m.retries}</td>
                  <td className="mono">{new Date(m.timestamp).toLocaleTimeString()}</td>
                  <td className="flex gap-1">
                    <button className="btn-sm btn-primary" onClick={(e) => { e.stopPropagation(); handleRetry(m.id); }}>Retry</button>
                    <button className="btn-sm btn-danger" onClick={(e) => { e.stopPropagation(); handleDiscard(m.id); }}>Discard</button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {selected && (
        <div className="card mt-2">
          <div className="flex-between mb-1">
            <h3>Message Detail: {selected.id}</h3>
            <button className="btn-sm" onClick={() => setSelected(null)}>Close</button>
          </div>
          <p className="mb-1"><strong>Original Topic:</strong> <span className="mono">{selected.originalTopic}</span></p>
          <p className="mb-1"><strong>Error:</strong> <span style={{ color: "var(--danger)" }}>{selected.error}</span></p>
          <p className="mb-1"><strong>Retries:</strong> {selected.retries}</p>
          <p className="mb-1"><strong>Body:</strong></p>
          <pre className="log-container">{JSON.stringify(JSON.parse(selected.body), null, 2)}</pre>
        </div>
      )}
    </>
  );
}
