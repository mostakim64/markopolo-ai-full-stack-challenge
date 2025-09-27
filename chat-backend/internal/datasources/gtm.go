package datasources

import "chat-backend-llm/pkg/models"

func ConnectGTM() models.DataSource {
	return models.DataSource{Name: "GTM", Status: "connected"}
}
