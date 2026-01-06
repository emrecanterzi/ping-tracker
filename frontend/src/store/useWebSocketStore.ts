import { create } from "zustand";
import { useMonitorStore } from "./useMonitorStore";
import type { WebSocketMessage, CheckResult } from "../types";

interface WebSocketState {
  ws: WebSocket | null;
  connect: (token: string | null) => void;
  disconnect: () => void;
}

export const useWebSocketStore = create<WebSocketState>((set, get) => ({
  ws: null,

  connect: (token) => {
    if (!token || get().ws) return;

    const protocol = location.protocol === "https:" ? "wss:" : "ws:";
    const host =
      location.hostname === "localhost" ? "localhost:8080" : location.host;
    const url = import.meta.env.VITE_WS_URL || `${protocol}//${host}/api/v1/ws`;

    const socket = new WebSocket(`${url}?token=${token}`);

    socket.onopen = () => set({ ws: socket });
    socket.onmessage = (e) => {
      try {
        const msg = JSON.parse(e.data) as WebSocketMessage;
        if (msg.type === "update_monitor_status") {
          useMonitorStore
            .getState()
            .addResult(msg.data as unknown as CheckResult);
        }
      } catch (err) {
        console.error("message error", err);
      }
    };

    socket.onclose = () => set({ ws: null });
    socket.onerror = (err) => console.error("error", err);
  },

  disconnect: () => {
    const { ws } = get();
    if (ws) {
      ws.close();
      set({ ws: null });
    }
  },
}));
