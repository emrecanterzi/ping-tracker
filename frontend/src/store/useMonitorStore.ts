import { create } from "zustand";
import type { Monitor, CheckResult } from "../types";

interface MonitorState {
  monitors: Monitor[];
  results: Record<string, CheckResult[]>;
  loading: boolean;
  error: string | null;

  fetchMonitors: (token: string | null, logout: () => void) => Promise<void>;
  fetchResults: (monitorId: string, token: string | null) => Promise<void>;
  addResult: (result: CheckResult) => void;
  setMonitors: (monitors: Monitor[]) => void;
}

export const useMonitorStore = create<MonitorState>((set) => ({
  monitors: [],
  results: {},
  loading: false,
  error: null,

  setMonitors: (monitors) => set({ monitors }),

  fetchMonitors: async (token, logout) => {
    if (!token) return;
    set({ loading: true });
    try {
      const res = await fetch("/api/v1/monitor/", {
        headers: { Authorization: `Bearer ${token}` },
      });
      if (res.status === 401) return logout();
      const data = await res.json();

      const monitors = Array.isArray(data) ? data : data.monitors || [];
      set({ monitors, loading: false });
    } catch {
      set({ error: "Failed to fetch monitors", loading: false });
    }
  },

  fetchResults: async (monitorId, token) => {
    if (!token) return;
    try {
      const res = await fetch(`/api/v1/monitor/${monitorId}/results`, {
        headers: { Authorization: `Bearer ${token}` },
      });
      const data = await res.json();

      const resultsList = Array.isArray(data) ? data : data.results || [];
      set((state) => ({
        results: { ...state.results, [monitorId]: resultsList },
      }));
    } catch {
      console.error("Failed to fetch results");
    }
  },

  addResult: (result) => {
    set((state) => {
      const monitorResults = state.results[result.monitor_id] || [];
      if (monitorResults.some((r) => r.id === result.id)) return state;

      const updatedResults = [result, ...monitorResults].slice(0, 50);
      const updatedMonitors = state.monitors.map((m) => {
        const match = m.id === result.monitor_id;
        return match
          ? {
              ...m,
              status: result.is_success ? "up" : "down",
              last_checked_at: result.created_at,
            }
          : m;
      });

      return {
        results: { ...state.results, [result.monitor_id]: updatedResults },
        monitors: updatedMonitors,
      };
    });
  },
}));
