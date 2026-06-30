package dto

type SendNotificationRequest struct {
	UserID     string                 `json:"user_id" binding:"required"`
	Channel    string                 `json:"channel" binding:"required"`
	Title      string                 `json:"title" binding:"required"`
	Body       string                 `json:"body"`
	TemplateID string                 `json:"template_id"`
	Metadata   map[string]interface{} `json:"metadata"`
}

type CreateTemplateRequest struct {
	Name    string `json:"name" binding:"required"`
	Channel string `json:"channel" binding:"required"`
	Subject string `json:"subject" binding:"required"`
	Body    string `json:"body" binding:"required"`
}
