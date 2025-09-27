package datasources

import "chat-backend/pkg/models"

func ConnectFacebookPage() models.DataSource {
	return models.DataSource{Name: "Facebook Page", Status: "connected"}
}
