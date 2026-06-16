package incidents

type CreateIncidentRequest struct {
	Title       string `json:"title" binding:"required"`
	Severity    string `json:"severity" binding:"required"`
	ServiceName string `json:"service_name" binding:"required"`
	Description string `json:"description"`
}