import { Routes, Route, NavLink } from "react-router-dom";
import Dashboard from "./pages/Dashboard";
import RoutesPage from "./pages/Routes";
import Topics from "./pages/Topics";
import MessageTrace from "./pages/MessageTrace";
import DLQViewer from "./pages/DLQViewer";
import ServiceRegistry from "./pages/ServiceRegistry";
import ConfigEditor from "./pages/ConfigEditor";
import LiveLogs from "./pages/LiveLogs";

function App() {
  return (
    <div className="layout">
      <nav className="sidebar">
        <h2>SSB Admin</h2>
        <NavLink to="/" end>Dashboard</NavLink>
        <NavLink to="/routes">Routes</NavLink>
        <NavLink to="/topics">Topics</NavLink>
        <NavLink to="/messages">Message Trace</NavLink>
        <NavLink to="/dlq">Dead Letters</NavLink>
        <NavLink to="/services">Services</NavLink>
        <NavLink to="/config">Config</NavLink>
        <NavLink to="/logs">Live Logs</NavLink>
      </nav>
      <main className="main-content">
        <Routes>
          <Route path="/" element={<Dashboard />} />
          <Route path="/routes" element={<RoutesPage />} />
          <Route path="/topics" element={<Topics />} />
          <Route path="/messages" element={<MessageTrace />} />
          <Route path="/dlq" element={<DLQViewer />} />
          <Route path="/services" element={<ServiceRegistry />} />
          <Route path="/config" element={<ConfigEditor />} />
          <Route path="/logs" element={<LiveLogs />} />
        </Routes>
      </main>
    </div>
  );
}

export default App;
