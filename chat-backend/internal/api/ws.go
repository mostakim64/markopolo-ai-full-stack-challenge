package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"

	"chat-backend/internal/campaign"
	"chat-backend/internal/conversation"
	"chat-backend/internal/datasources"
	"chat-backend/internal/llm"
	"chat-backend/pkg/models"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}
var sessions = make(map[string]*conversation.Session)

// HealthHandler simple health check
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
func ChatWSHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}
	defer conn.Close()

	// create a session per connection
	session := conversation.NewSession("session_" + time.Now().Format("150405"))
	sessions[session.ID] = session
	openaiKey := r.Header.Get("OPENAI-KEY")
	var llmClient *llm.Client
	if openaiKey != "" {
		llmClient = llm.NewOpenAIClient(openaiKey)
	}

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("Read error:", err)
			break
		}

		var payload map[string]interface{}
		if err := json.Unmarshal(msg, &payload); err != nil {
			log.Println("Invalid JSON:", err)
			conn.WriteJSON(map[string]string{"error": "invalid_json"})
			continue
		}
		actionRaw, ok := payload["action"]
		if !ok {
			conn.WriteJSON(map[string]string{"error": "missing_action"})
			continue
		}
		action := strings.ToLower(actionRaw.(string))

		switch action {
		case "hi":
			msg := map[string]interface{}{
				"msg": "hi, please type help to get available command",
			}
			conn.WriteJSON(msg)

		case "connect":
			source := payload["source"].(string)
			var ds models.DataSource
			switch source {
			case "Shopify":
				ds = datasources.ConnectShopify()
			case "GTM":
				ds = datasources.ConnectGTM()
			case "Facebook Page":
				ds = datasources.ConnectFacebookPage()
			default:
				conn.WriteJSON(map[string]string{"error": "unknown data source"})
				continue
			}
			session.AddDataSource(ds)
			conn.WriteJSON(map[string]string{"status": "connected", "source": ds.Name})
		case "set_channels":
			chs := payload["channels"].([]interface{})
			for _, c := range chs {
				session.AddChannel(c.(string))
			}
			conn.WriteJSON(map[string]string{"status": "channels_set"})

		case "create_campaign":
			intent := payload["intent"].(string)
			session.Intent = intent
			if len(session.DataSources) == 0 {
				conn.WriteJSON(map[string]string{
					"msg": "you need to connect at least one data source",
				})
			} else if len(session.Channels) == 0 {
				conn.WriteJSON(map[string]string{
					"msg": "you need to set the channels",
				})
			} else {
				camp := campaign.BuildCampaign(session.DataSources, session.Channels, intent)
				conn.WriteJSON(camp)
			}

		case "help":
			helpTxt := getHelpText()
			conn.WriteJSON(helpTxt)
		case "ask":
			// 'ask' sends user query to LLM; supports streaming if llmClient available
			query := payload["query"].(string)
			if llmClient == nil {
				// if no API key, respond with a helpful message
				conn.WriteJSON(map[string]string{"error": "no_llm_key_provided", "hint": "Set OPENAI-KEY header when connecting"})
				continue
			}
			// Start streaming tokens to client as they arrive
			ctx := context.Background()
			// send an initial message to indicate stream start
			conn.WriteJSON(map[string]string{"stream": "start"})

			err := llmClient.GenerateChatCompletion(ctx, query, func(token string) error {
				// each token -> send as small message
				return conn.WriteJSON(map[string]string{"stream_token": token})
			})

			if err != nil {
				log.Println("LLM stream error:", err)
				conn.WriteJSON(map[string]string{"error": "llm_stream_error", "detail": err.Error()})
				continue
			}

			// indicate stream complete
			conn.WriteJSON(map[string]string{"stream": "end"})

		default:
			conn.WriteJSON(map[string]string{"error": "unknown_action"})
		}
	}
}
func getHelpText() map[string]interface{} {
	return map[string]interface{}{
		"To Connect Shopify":  "connect shopify",
		"To Connect GTM":      "connect gtm",
		"To Connect Facebook": "connect facebook",
		"To set channel":      "set channel",
		"To create campaign":  "create campaign",
		"msg":                 "Here is the available command",
	}
}
