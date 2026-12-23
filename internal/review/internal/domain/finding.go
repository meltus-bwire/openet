package domain

type Finding struct {
	ID       int64  `json:"id,omitempty"`
	Author   string `json:"author"`
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Side     string `json:"side,omitempty"`
	Severity string `json:"severity,omitempty"`
	Body     string `json:"body"`
}

type Report struct {
	Status  string    `json:"status"`
	Message string    `json:"message"`
	Items   []Finding `json:"items,omitempty"`
}
