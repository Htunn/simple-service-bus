import { useState, useEffect, useRef } from "react";

function fakeLogLine(): string {
  const levels = ["INFO", "DEBUG", "WARN", "ERROR"];
  const components = ["broker", "router", "transport.http", "middleware.auth", "middleware.metrics", "discovery"];
  const messages = [
    "message published to orders.new",
    "route matched: express-orders",
    "health check OK",
    "middleware chain executed in 2.3ms",
    "new subscriber connected",
    "rate limit check passed",
    "circuit breaker: closed",
    "message delivered successfully",
    "connection established",
    "heartbeat received from payment-service",
  ];
  const lvl = levels[Math.floor(Math.random() * levels.length)];
  const comp = components[Math.floor(Math.random() * components.length)];
  const msg = messages[Math.floor(Math.random() * messages.length)];
  const ts = new Date().toISOString();
  return `${ts} ${lvl.padEnd(5)} [${comp}] ${msg}`;
}

export default function LiveLogs() {
  const [logs, setLogs] = useState<string[]>(() => {
    const initial: string[] = [];
    for (let i = 0; i < 20; i++) initial.push(fakeLogLine());
    return initial;
  });
  const [paused, setPaused] = useState(false);
  const [filter, setFilter] = useState("");
  const containerRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (paused) return;
    const interval = setInterval(() => {
      setLogs((prev) => [...prev.slice(-199), fakeLogLine()]);
    }, 1500);
    return () => clearInterval(interval);
  }, [paused]);

  useEffect(() => {
    if (containerRef.current && !paused) {
      containerRef.current.scrollTop = containerRef.current.scrollHeight;
    }
  }, [logs, paused]);

  const filtered = filter
    ? logs.filter((l) => l.toLowerCase().includes(filter.toLowerCase()))
    : logs;

  return (
    <>
      <h1 className="page-title">Live Logs</h1>

      <div className="flex-between mb-2">
        <input
          placeholder="Filter logs..."
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
          style={{ maxWidth: 300 }}
        />
        <div className="flex gap-1">
          <button className={paused ? "btn-primary" : ""} onClick={() => setPaused(!paused)}>
            {paused ? "Resume" : "Pause"}
          </button>
          <button onClick={() => setLogs([])}>Clear</button>
        </div>
      </div>

      <div className="log-container" ref={containerRef} style={{ maxHeight: "calc(100vh - 200px)" }}>
        {filtered.map((line, i) => (
          <div key={i} style={{
            color: line.includes("ERROR") ? "var(--danger)"
              : line.includes("WARN") ? "var(--warning)"
              : line.includes("DEBUG") ? "var(--text-secondary)"
              : "#22c55e",
          }}>
            {line}
          </div>
        ))}
      </div>
    </>
  );
}
