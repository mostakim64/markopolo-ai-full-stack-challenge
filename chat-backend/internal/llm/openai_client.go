package llm

import (
	"context"
	"io"
	"log"

	openai "github.com/sashabaranov/go-openai"
)

type Client struct {
	cli *openai.Client
}

func NewOpenAIClient(apiKey string) *Client {
	return &Client{cli: openai.NewClient(apiKey)}
}

// GenerateChatCompletion streams tokens back via a callback
func (c *Client) GenerateChatCompletion(ctx context.Context, prompt string, onToken func(string) error) error {
	stream, err := c.cli.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
		Model: openai.GPT3Dot5Turbo, // use a stable model; change as needed
		Messages: []openai.ChatCompletionMessage{
			{Role: "system", Content: "You are a helpful assistant that helps build marketing campaigns. Be concise."},
			{Role: "user", Content: prompt},
		},
		Temperature: 0.7,
	})
	if err != nil {
		return err
	}
	defer stream.Close()

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("stream recv error: %v", err)
			return err
		}

		// Each resp.Choices[0].Delta.Content may contain tokens
		if len(resp.Choices) > 0 {
			token := resp.Choices[0].Delta.Content
			if token != "" {
				if err := onToken(token); err != nil {
					return err
				}
			}
		}
	}

	return nil
}
