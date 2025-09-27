package datasources

import "chat-backend-llm/pkg/models"

func ConnectShopify() models.DataSource {
	// In a real system you'd do OAuth / API check here.
	return models.DataSource{Name: "Shopify", Status: "connected"}
}
