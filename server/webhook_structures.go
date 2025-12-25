package server

type WebhookUserData struct {
	UserId string `json:"user_id"`
}

type WebhookEvent struct {
	Event string          `json:"event"`
	Data  WebhookUserData `json:"data"`
}
