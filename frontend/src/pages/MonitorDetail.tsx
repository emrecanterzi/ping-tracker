import { useState, useEffect } from "react";
import { useParams, useNavigate } from "react-router-dom";
import { Activity, LogOut } from "lucide-react";
import { useAuthStore } from "../store/useAuthStore";
import { useMonitorStore } from "../store/useMonitorStore";
import { useWebSocketStore } from "../store/useWebSocketStore";
import { MonitorDetails } from "../components/MonitorDetails";
import { Modal } from "../components/Modal";

export const MonitorDetailPage = () => {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { token, logout } = useAuthStore();
  const { monitors, results, fetchMonitors, fetchResults } = useMonitorStore();
  const { connect, disconnect } = useWebSocketStore();

  const [showEditModal, setShowEditModal] = useState(false);
  const [editMonitor, setEditMonitor] = useState({
    name: "",
    url: "",
    interval: 30,
    timeout: 10,
  });

  const selectedMonitor = monitors.find((m) => m.id === id);

  useEffect(() => {
    fetchMonitors(token, logout);
    connect(token);
    return () => disconnect();
  }, [token, logout, fetchMonitors, connect, disconnect]);

  useEffect(() => {
    if (id && token) {
      fetchResults(id, token);
    }
  }, [id, token, fetchResults]);

  const handleUpdateMonitor = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedMonitor) return;
    const res = await fetch(`/api/v1/monitor/${selectedMonitor.id}`, {
      method: "PATCH",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify(editMonitor),
    });
    if (res.ok) {
      setShowEditModal(false);
      fetchMonitors(token, logout);
    }
  };

  const handleDeleteMonitor = async (monitorId: string) => {
    if (!confirm("Are you sure?")) return;
    const res = await fetch(`/api/v1/monitor/${monitorId}`, {
      method: "DELETE",
      headers: { Authorization: `Bearer ${token}` },
    });
    if (res.ok) {
      navigate("/");
    }
  };

  const openEditModal = () => {
    if (!selectedMonitor) return;
    setEditMonitor({
      name: selectedMonitor.name,
      url: selectedMonitor.url,
      interval: selectedMonitor.interval,
      timeout: selectedMonitor.timeout,
    });
    setShowEditModal(true);
  };

  if (!selectedMonitor) return null;

  return (
    <div className="min-h-screen bg-[#0f172a] text-slate-200">
      <nav className="border-b border-white/5 bg-[#1e293b]/50 backdrop-blur-md sticky top-0 z-40">
        <div className="max-w-6xl mx-auto px-6 h-16 flex items-center justify-between">
          <div
            className="flex items-center gap-2.5 cursor-pointer"
            onClick={() => navigate("/")}
          >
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
        <MonitorDetails
          monitor={selectedMonitor}
          results={id ? results[id] || [] : []}
          onBack={() => navigate("/")}
          onEdit={openEditModal}
          onDelete={handleDeleteMonitor}
        />
      </main>

      <Modal
        isOpen={showEditModal}
        onClose={() => setShowEditModal(false)}
        title="Edit Monitor"
      >
        <form onSubmit={handleUpdateMonitor} className="space-y-4">
          <div>
            <label className="block text-slate-400 text-[10px] font-bold uppercase tracking-wider mb-2">
              Name
            </label>
            <input
              type="text"
              className="w-full bg-[#0f172a] border border-white/5 rounded-xl px-4 py-3 text-white focus:outline-none focus:ring-1 focus:ring-blue-500 text-sm"
              value={editMonitor.name}
              onChange={(e) =>
                setEditMonitor({ ...editMonitor, name: e.target.value })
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
              value={editMonitor.url}
              onChange={(e) =>
                setEditMonitor({ ...editMonitor, url: e.target.value })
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
                value={editMonitor.interval}
                onChange={(e) =>
                  setEditMonitor({
                    ...editMonitor,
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
                value={editMonitor.timeout}
                onChange={(e) =>
                  setEditMonitor({
                    ...editMonitor,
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
