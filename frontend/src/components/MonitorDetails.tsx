import { ArrowLeft, Trash2, Edit, Globe } from "lucide-react";
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from "recharts";
import type { Monitor, CheckResult } from "../types.ts";

interface Props {
  monitor: Monitor;
  results: CheckResult[];
  onBack: () => void;
  onEdit: () => void;
  onDelete: (id: string) => void;
}

export const MonitorDetails = ({
  monitor,
  results,
  onBack,
  onEdit,
  onDelete,
}: Props) => {
  return (
    <div className="animate-in fade-in duration-500">
      <div className="flex flex-col md:flex-row md:items-center justify-between gap-6 mb-8">
        <div className="flex items-center gap-4">
          <button
            onClick={onBack}
            className="w-10 h-10 bg-slate-800 rounded-xl flex items-center justify-center border border-white/5 hover:bg-slate-700 transition-all"
          >
            <ArrowLeft size={18} className="text-slate-400" />
          </button>
          <div>
            <div className="flex items-center gap-2 mb-0.5">
              <h2 className="text-2xl font-bold text-white">{monitor.name}</h2>
              <span className="px-2 py-0.5 bg-blue-500/10 text-blue-500 border border-blue-500/20 rounded-full text-[10px] font-bold uppercase tracking-wider">
                {monitor.status}
              </span>
            </div>
            <p className="text-slate-500 text-xs font-medium flex items-center gap-1.5">
              <Globe size={12} />
              {monitor.url}
            </p>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <button
            onClick={onEdit}
            className="flex items-center gap-1.5 bg-slate-800 hover:bg-slate-700 text-white text-sm font-bold px-4 py-2.5 rounded-xl transition-all border border-white/5"
          >
            <Edit size={16} />
            Edit
          </button>
          <button
            onClick={() => onDelete(monitor.id)}
            className="flex items-center gap-1.5 bg-red-500/10 hover:bg-red-500/20 text-red-500 text-sm font-bold px-4 py-2.5 rounded-xl transition-all border border-red-500/20"
          >
            <Trash2 size={16} />
            Delete
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-8">
        <div className="lg:col-span-2 bg-[#1e293b] p-6 rounded-3xl border border-white/5 shadow-sm">
          <h3 className="font-bold text-slate-500 uppercase tracking-wider text-[10px] mb-6">
            Latency History (ms)
          </h3>
          <div className="h-[250px] min-h-[250px] w-full">
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={[...results].reverse()}>
                <CartesianGrid
                  strokeDasharray="3 3"
                  stroke="#2d3a4f"
                  vertical={false}
                />
                <XAxis dataKey="created_at" hide />
                <YAxis
                  stroke="#64748b"
                  fontSize={11}
                  axisLine={false}
                  tickLine={false}
                />
                <Tooltip
                  contentStyle={{
                    backgroundColor: "#0f172a",
                    border: "1px solid rgba(255,255,255,0.1)",
                    borderRadius: "12px",
                  }}
                />
                <Line
                  type="monotone"
                  dataKey="latency"
                  stroke="#3b82f6"
                  strokeWidth={3}
                  dot={false}
                />
              </LineChart>
            </ResponsiveContainer>
          </div>
        </div>

        <div className="space-y-4">
          <div className="bg-[#1e293b] p-6 rounded-3xl border border-white/5 shadow-sm">
            <p className="text-slate-500 text-[10px] font-bold uppercase tracking-wider mb-1">
              Avg Latency
            </p>
            <h4 className="text-3xl font-bold text-white">
              {results.length > 0
                ? Math.round(
                    results.reduce((acc, r) => acc + r.latency, 0) /
                      results.length
                  )
                : 0}
              <span className="text-sm text-slate-500 ml-1.5 font-medium">
                ms
              </span>
            </h4>
          </div>
          <div className="bg-[#1e293b] p-6 rounded-3xl border border-white/5 shadow-sm">
            <p className="text-slate-500 text-[10px] font-bold uppercase tracking-wider mb-1">
              Success Rate
            </p>
            <h4 className="text-3xl font-bold text-emerald-500">
              {results.length > 0
                ? Math.round(
                    (results.filter((r) => r.is_success).length /
                      results.length) *
                      100
                  )
                : 0}
              <span className="text-sm ml-1.5 font-medium">%</span>
            </h4>
          </div>
        </div>
      </div>

      <div className="bg-[#1e293b] rounded-3xl border border-white/5 overflow-hidden shadow-sm">
        <div className="px-6 py-4 border-b border-white/5">
          <h3 className="font-bold text-white text-sm">Recent Checks</h3>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full text-left">
            <thead>
              <tr className="text-slate-500 text-[10px] font-bold uppercase tracking-wider bg-white/2">
                <th className="px-6 py-3">Status</th>
                <th className="px-6 py-3">Latency</th>
                <th className="px-6 py-3">Time</th>
                <th className="px-6 py-3">Error</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-white/5">
              {results.map((r) => (
                <tr key={r.id} className="hover:bg-white/2 transition-colors">
                  <td className="px-6 py-3">
                    <span
                      className={`px-2 py-0.5 rounded-full text-[10px] font-bold uppercase ${
                        r.is_success
                          ? "bg-emerald-500/10 text-emerald-400 border border-emerald-500/20"
                          : "bg-red-500/10 text-red-500 border border-red-500/20"
                      }`}
                    >
                      {r.status_code}
                    </span>
                  </td>
                  <td className="px-6 py-3 text-slate-300 font-bold text-xs">
                    {r.latency}ms
                  </td>
                  <td className="px-6 py-3 text-slate-500 text-xs">
                    {new Date(r.created_at).toLocaleString()}
                  </td>
                  <td className="px-6 py-3 text-red-500 text-[10px] font-medium leading-tight max-w-[200px] truncate">
                    {r.error_message || "-"}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};
