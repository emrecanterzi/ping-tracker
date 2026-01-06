package monitor

type CreateMonitorRequest struct {
	Name     string `json:"name" binding:"required"`
	URL      string `json:"url" binding:"required"`
	Interval int    `json:"interval" binding:"required"`
	Timeout  int    `json:"timeout" binding:"required"`
}

type UpdateMonitorRequest struct {
	Name     string `json:"name" binding:"required"`
	URL      string `json:"url" binding:"required"`
	Interval int    `json:"interval" binding:"required"`
	Timeout  int    `json:"timeout" binding:"required"`
}
