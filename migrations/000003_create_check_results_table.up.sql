CREATE TABLE IF NOT EXISTS check_results (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    monitor_id UUID NOT NULL,
    status_code INTEGER,        
    latency_ms INTEGER,         
    is_success BOOLEAN NOT NULL, 
    error_message TEXT,         
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (monitor_id) REFERENCES monitors(id) ON DELETE CASCADE
);

CREATE INDEX idx_check_results_monitor_id ON check_results(monitor_id);