package datasources

import "chat-backend/pkg/models"

func ConnectGTM() models.DataSource {
	return models.DataSource{Name: "GTM", Status: "connected"}
}
