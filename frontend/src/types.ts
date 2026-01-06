export interface Monitor {
  id: string;
  name: string;
  url: string;
  interval: number;
  timeout: number;
  status: string;
  last_checked_at: string;
}

export interface CheckResult {
  id: string;
  monitor_id: string;
  status_code: number;
  latency: number;
  is_success: boolean;
  error_message: string;
  created_at: string;
}

export interface WebSocketMessage {
  type: string;
  data: Record<string, unknown>;
}
