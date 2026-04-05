import { useState } from "react";

interface Service {
  id: string;
  name: string;
  address: string;
  port: number;
  healthy: boolean;
  lastHeartbeat: string;
  metadata: Record<string, string>;
}

const DEMO_SERVICES: Service[] = [
  { id: "svc-1", name: "order-service", address: "10.0.1.10", port: 8080, healthy: true, lastHeartbeat: new Date().toISOString(), metadata: { version: "2.1.0", region: "us-east-1" } },
  { id: "svc-2", name: "payment-service", address: "10.0.1.11", port: 8080, healthy: true, lastHeartbeat: new Date().toISOString(), metadata: { version: "1.5.3", region: "us-east-1" } },
  { id: "svc-3", name: "notification-service", address: "10.0.1.12", port: 8080, healthy: false, lastHeartbeat: new Date(Date.now() - 120000).toISOString(), metadata: { version: "1.0.0", region: "us-west-2" } },
];

export default function ServiceRegistry() {
  const [services] = useState<Service[]>(DEMO_SERVICES);

  const healthyCount = services.filter((s) => s.healthy).length;

  return (
    <>
      <h1 className="page-title">Service Registry</h1>

      <div className="grid grid-3 mb-2">
        <div className="card">
          <h3>Total Services</h3>
          <p className="stat">{services.length}</p>
        </div>
        <div className="card">
          <h3>Healthy</h3>
          <p className="stat" style={{ color: "var(--success)" }}>{healthyCount}</p>
        </div>
        <div className="card">
          <h3>Unhealthy</h3>
          <p className="stat" style={{ color: "var(--danger)" }}>{services.length - healthyCount}</p>
        </div>
      </div>

      <div className="card">
        <table>
          <thead>
            <tr><th>Name</th><th>Address</th><th>Status</th><th>Last Heartbeat</th><th>Metadata</th></tr>
          </thead>
          <tbody>
            {services.map((s) => (
              <tr key={s.id}>
                <td className="mono">{s.name}</td>
                <td className="mono">{s.address}:{s.port}</td>
                <td><span className={`badge ${s.healthy ? "success" : "danger"}`}>{s.healthy ? "Healthy" : "Unhealthy"}</span></td>
                <td className="mono">{new Date(s.lastHeartbeat).toLocaleTimeString()}</td>
                <td className="mono">{Object.entries(s.metadata).map(([k, v]) => `${k}=${v}`).join(", ")}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  );
}
