package models

type Campaign struct {
	CampaignID  string            `json:"campaign_id"`
	DataSources []string          `json:"data_sources"`
	Channels    []string          `json:"channels"`
	Audience    Audience          `json:"audience"`
	Message     map[string]string `json:"message"`
	Timing      string            `json:"timing"`
	Priority    string            `json:"priority"`
}

type Audience struct {
	Segment string `json:"segment"`
	Size    int    `json:"size"`
}
