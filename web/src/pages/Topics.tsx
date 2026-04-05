import { useState } from "react";
import type { FormEvent } from "react";
import { api } from "../api";

interface PublishResult {
  topic: string;
  message_id: string;
  timestamp: string;
}

export default function Topics() {
  const [topic, setTopic] = useState("");
  const [body, setBody] = useState('{\n  "hello": "world"\n}');
  const [results, setResults] = useState<PublishResult[]>([]);
  const [error, setError] = useState("");

  const handlePublish = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    try {
      const parsed = JSON.parse(body);
      const res = await api.publish(topic, parsed);
      setResults((prev) => [
        { topic, message_id: res.message_id, timestamp: new Date().toISOString() },
        ...prev.slice(0, 49),
      ]);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Publish failed");
    }
  };

  return (
    <>
      <h1 className="page-title">Topics &amp; Publish</h1>

      <form className="card" onSubmit={handlePublish}>
        <div className="form-group">
          <label>Topic *</label>
          <input value={topic} onChange={(e) => setTopic(e.target.value)} required placeholder="orders.new" />
        </div>
        <div className="form-group">
          <label>Message Body (JSON) *</label>
          <textarea rows={6} value={body} onChange={(e) => setBody(e.target.value)} className="mono" required />
        </div>
        {error && <p className="error-msg mb-1">{error}</p>}
        <button type="submit" className="btn-primary">Publish Message</button>
      </form>

      {results.length > 0 && (
        <div className="card mt-2">
          <h3>Published Messages</h3>
          <table>
            <thead>
              <tr><th>Time</th><th>Topic</th><th>Message ID</th></tr>
            </thead>
            <tbody>
              {results.map((r, i) => (
                <tr key={i}>
                  <td className="mono">{r.timestamp}</td>
                  <td className="mono">{r.topic}</td>
                  <td className="mono">{r.message_id}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </>
  );
}
