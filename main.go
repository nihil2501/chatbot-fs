package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/responses"
)

const model = openai.ChatModelGPT4_1
const maxOutputTokens = 1000
const chatDir = ".chatbot-fs"
const configFilePath = ".config/chatbot-fs/config.json"

type Config struct {
	OpenAIApiKey string `json:"openaiApiKey"`
}

func main() {
	now := time.Now().UnixMilli()

	client := createClient()
	output := createResponse(client, "so what's the deal w/ the context object that gets used in go's net http std lib??")

	dir := fmt.Sprintf("%s/%d", chatDir, now)
	if err := os.MkdirAll(dir, 0755); err != nil {
		panic(err)
	}

	filePath := filepath.Join(dir, "chat.md")
	if err := os.WriteFile(filePath, []byte(output), 0644); err != nil {
		panic(err)
	}
}

func createClient() openai.Client {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	configFile, err := os.Open(filepath.Join(homeDir, configFilePath))
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := configFile.Close(); err != nil {
			panic(err)
		}
	}()

	var cfg Config
	if err := json.NewDecoder(configFile).Decode(&cfg); err != nil {
		panic(err)
	}

	client := openai.NewClient(option.WithAPIKey(cfg.OpenAIApiKey))
	return client
}

func createResponse(client openai.Client, input string) string {
	ctx := context.Background()
	defaultParams := responses.ResponseNewParams{
		Model:           model,
		MaxOutputTokens: openai.Int(maxOutputTokens),
	}

	params := defaultParams
	params.Input = responses.ResponseNewParamsInputUnion{
		OfString: openai.String(input),
	}

	res, err := client.Responses.New(ctx, params)
	if err != nil {
		panic(err)
	}

	output := res.OutputText()
	return output
}
