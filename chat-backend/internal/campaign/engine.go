package campaign

import (
	"time"

	"github.com/google/uuid"

	"chat-backend-llm/pkg/models"
)

func BuildCampaign(dataSources []models.DataSource, channels []string, intent string) models.Campaign {
	dsNames := []string{}
	for _, ds := range dataSources {
		dsNames = append(dsNames, ds.Name)
	}

	return models.Campaign{
		CampaignID:  uuid.New().String(),
		DataSources: dsNames,
		Channels:    channels,
		Audience:    models.Audience{Segment: "recent_buyers", Size: 1200},
		Message:     GenerateMessages(intent, channels),
		Timing:      time.Now().Add(2 * time.Hour).Format(time.RFC3339),
		Priority:    "high",
	}
}
