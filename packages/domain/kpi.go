package domain

// KPI mirrors the OpenAPI KPI schema. Values are computed from real rows;
// zero means there are no matching records, not a placeholder.
type KPI struct {
	Attendance float64 `json:"attendance"`
	Overdue    int     `json:"overdue"`
	Admission  int     `json:"admission"`
	GradeTrend float64 `json:"grade_trend"`
}
