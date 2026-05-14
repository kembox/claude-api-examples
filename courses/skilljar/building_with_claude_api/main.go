package main

import (
	"context"
	"fmt"
	"os"
	"log"
	anthropic 	"github.com/anthropics/anthropic-sdk-go"
	option "github.com/anthropics/anthropic-sdk-go/option"
)

func main() {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		log.Fatal("ANTHROPIC_API_KEY is not set")
	}
	client := anthropic.NewClient(
		option.WithAPIKey(apiKey),
	)

	message, err := client.Messages.New(context.TODO(),anthropic.MessageNewParams{
		MaxTokens: 1024,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock("one plus one?")),
		},
		Model: anthropic.ModelClaudeOpus4_7,
	})

	if err != nil {
		panic(err.Error())
	}
	fmt.Printf("%+v\n",message.Content[0].Text)
}