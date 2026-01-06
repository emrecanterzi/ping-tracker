import { useState, useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { Plus, Activity, LogOut } from "lucide-react";
import { useAuthStore } from "../store/useAuthStore";
import { useMonitorStore } from "../store/useMonitorStore";
import { useWebSocketStore } from "../store/useWebSocketStore";
import { MonitorCard } from "../components/MonitorCard";
import { Modal } from "../components/Modal";

export const DashboardPage = () => {
  const navigate = useNavigate();
  const { token, logout } = useAuthStore();
  const { monitors, fetchMonitors, error } = useMonitorStore();
  const { connect, disconnect } = useWebSocketStore();

  const [showCreateModal, setShowCreateModal] = useState(false);
  const [newMonitor, setNewMonitor] = useState({
    name: "",
    url: "",
    interval: 30,
    timeout: 10,
  });

  useEffect(() => {
    fetchMonitors(token, logout);
    connect(token);
    return () => disconnect();
  }, [token, logout, fetchMonitors, connect, disconnect]);

  const handleCreateMonitor = async (e: React.FormEvent) => {
    e.preventDefault();
    const res = await fetch("/api/v1/monitor/", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify(newMonitor),
    });
    if (res.ok) {
      setShowCreateModal(false);
      setNewMonitor({ name: "", url: "", interval: 30, timeout: 10 });
      fetchMonitors(token, logout);
    }
  };

  return (
    <div className="min-h-screen bg-[#0f172a] text-slate-200 selection:bg-blue-500/20">
      <nav className="border-b border-white/5 bg-[#1e293b]/50 backdrop-blur-md sticky top-0 z-40">
        <div className="max-w-6xl mx-auto px-6 h-16 flex items-center justify-between">
          <div className="flex items-center gap-2.5">
            <div className="w-8 h-8 bg-blue-600 rounded-lg flex items-center justify-center">
              <Activity size={18} className="text-white" />
            </div>
            <h1 className="text-lg font-bold text-white">Ping Tracker</h1>
          </div>
          <button
            onClick={logout}
            className="flex items-center gap-2 px-3 py-1.5 bg-white/5 hover:bg-white/10 text-slate-400 hover:text-white rounded-lg transition-all text-xs font-bold border border-white/5"
          >
            <LogOut size={14} />
            Sign Out
          </button>
        </div>
      </nav>

      <main className="max-w-6xl mx-auto px-6 py-10">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-6 mb-10">
          <div>
            <h2 className="text-3xl font-bold text-white">Dashboard</h2>
            <p className="text-slate-500 text-sm mt-0.5">
              You have {monitors.length} active monitors
            </p>
          </div>
          <button
            onClick={() => setShowCreateModal(true)}
            className="flex items-center justify-center gap-2 bg-blue-600 hover:bg-blue-500 text-white font-bold px-5 py-3 rounded-xl transition-all shadow-md text-sm"
          >
            <Plus size={18} />
            New Monitor
          </button>
        </div>

        {error && (
          <div className="bg-red-500/10 border border-red-500/20 text-red-500 p-4 rounded-xl mb-8 font-medium text-sm">
            {error}
          </div>
        )}

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
          {monitors.map((m) => (
            <MonitorCard
              key={m.id}
              monitor={m}
              onClick={(m) => navigate(`/monitor/${m.id}`)}
            />
          ))}
        </div>
      </main>

      <Modal
        isOpen={showCreateModal}
        onClose={() => setShowCreateModal(false)}
        title="New Monitor"
      >
        <form onSubmit={handleCreateMonitor} className="space-y-4">
          <div>
            <label className="block text-slate-400 text-[10px] font-bold uppercase tracking-wider mb-2">
              Name
            </label>
            <input
              type="text"
              className="w-full bg-[#0f172a] border border-white/5 rounded-xl px-4 py-3 text-white focus:outline-none focus:ring-1 focus:ring-blue-500 text-sm"
              value={newMonitor.name}
              onChange={(e) =>
                setNewMonitor({ ...newMonitor, name: e.target.value })
              }
              required
            />
          </div>
          <div>
            <label className="block text-slate-400 text-[10px] font-bold uppercase tracking-wider mb-2">
              URL
            </label>
            <input
              type="url"
              className="w-full bg-[#0f172a] border border-white/5 rounded-xl px-4 py-3 text-white focus:outline-none focus:ring-1 focus:ring-blue-500 text-sm"
              value={newMonitor.url}
              onChange={(e) =>
                setNewMonitor({ ...newMonitor, url: e.target.value })
              }
              required
            />
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-slate-400 text-[10px] font-bold uppercase tracking-wider mb-2">
                Interval
              </label>
              <input
                type="number"
                className="w-full bg-[#0f172a] border border-white/5 rounded-xl px-4 py-3 text-white focus:outline-none focus:ring-1 focus:ring-blue-500 text-sm"
                value={newMonitor.interval}
                onChange={(e) =>
                  setNewMonitor({
                    ...newMonitor,
                    interval: parseInt(e.target.value),
                  })
                }
                required
              />
            </div>
            <div>
              <label className="block text-slate-400 text-[10px] font-bold uppercase tracking-wider mb-2">
                Timeout
              </label>
              <input
                type="number"
                className="w-full bg-[#0f172a] border border-white/5 rounded-xl px-4 py-3 text-white focus:outline-none focus:ring-1 focus:ring-blue-500 text-sm"
                value={newMonitor.timeout}
                onChange={(e) =>
                  setNewMonitor({
                    ...newMonitor,
                    timeout: parseInt(e.target.value),
                  })
                }
                required
              />
            </div>
          </div>
          <button
            type="submit"
            className="w-full bg-blue-600 hover:bg-blue-500 text-white font-bold py-3 rounded-xl shadow-md mt-2 text-sm"
          >
            Save
          </button>
        </form>
      </Modal>
    </div>
  );
};
