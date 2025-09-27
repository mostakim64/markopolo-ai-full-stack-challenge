package models

type DataSource struct {
	Name   string `json:"name"`
	Status string `json:"status"` // connected/disconnected
}
