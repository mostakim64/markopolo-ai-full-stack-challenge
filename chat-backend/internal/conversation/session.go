package conversation

import "chat-backend-llm/pkg/models"

type Session struct {
	ID          string
	DataSources []models.DataSource
	Channels    []string
	Intent      string
}

func NewSession(id string) *Session {
	return &Session{ID: id}
}

func (s *Session) AddDataSource(ds models.DataSource) {
	for _, d := range s.DataSources {
		if d.Name == ds.Name {
			return
		}
	}
	s.DataSources = append(s.DataSources, ds)
}

func (s *Session) AddChannel(ch string) {
	for _, c := range s.Channels {
		if c == ch {
			return
		}
	}
	s.Channels = append(s.Channels, ch)
}
