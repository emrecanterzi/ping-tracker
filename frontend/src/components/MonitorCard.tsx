import { Globe, Clock, Activity } from "lucide-react";
import type { Monitor } from "../types.ts";

interface Props {
  monitor: Monitor;
  onClick: (monitor: Monitor) => void;
}

export const MonitorCard = ({ monitor, onClick }: Props) => {
  return (
    <div
      onClick={() => onClick(monitor)}
      className="bg-[#1e293b] p-5 rounded-2xl border border-white/5 hover:border-blue-500/50 transition-all cursor-pointer group active:scale-[0.98]"
    >
      <div className="flex items-start justify-between mb-4">
        <div className="w-10 h-10 bg-[#0f172a] rounded-xl flex items-center justify-center border border-white/5 group-hover:border-blue-500/20 transition-all">
          <Globe size={20} className="text-blue-500" />
        </div>
        <span
          className={`px-2 py-0.5 rounded-full text-[10px] font-bold uppercase tracking-wider ${
            monitor.status === "idle"
              ? "bg-emerald-500/10 text-emerald-500 border border-emerald-500/20"
              : "bg-blue-500/10 text-blue-500 border border-blue-500/20"
          }`}
        >
          {monitor.status}
        </span>
      </div>

      <h3 className="text-base font-bold text-white mb-0.5 truncate">
        {monitor.name}
      </h3>
      <p className="text-slate-500 text-xs font-medium mb-4 truncate">
        {monitor.url}
      </p>

      <div className="flex items-center gap-4 pt-4 border-t border-white/5">
        <div className="flex items-center gap-1.5">
          <Clock size={12} className="text-slate-600" />
          <span className="text-[10px] font-bold text-slate-400">
            {monitor.interval}s
          </span>
        </div>
        <div className="flex items-center gap-1.5">
          <Activity size={12} className="text-slate-600" />
          <span className="text-[10px] font-bold text-slate-400">
            {monitor.timeout}s
          </span>
        </div>
      </div>
    </div>
  );
};
