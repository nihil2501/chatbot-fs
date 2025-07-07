package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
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
const chatFileName = "chat.md"
const configFilePath = ".config/chatbot-fs/config.json"

const humanPreamble = "# HUMAN"
const machinePreamble = "# MACHINE"

type Config struct {
	OpenAIApiKey string `json:"openaiApiKey"`
}

func main() {
	client := createClient()
	haveConversation(client)
}

func haveConversation(client openai.Client) {
	dir := fmt.Sprintf("%s/%d", chatDir, time.Now().UnixNano())
	if err := os.MkdirAll(dir, 0755); err != nil {
		panic(err)
	}

	file, err := os.Create(filepath.Join(dir, chatFileName))
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			panic(err)
		}
	}()

	inputPart := "What was the \"Message #\" of my previous message, if there was any?"
	var previousResponseID string
	var output string

	for _, i := range randomSlice(100, 4) {
		input := fmt.Sprintf("Message #%d: %s", i, inputPart)
		appendMessage(file, humanPreamble, input)

		output, previousResponseID = createResponse(client, input, previousResponseID)
		appendMessage(file, machinePreamble, output)
	}
}

func randomSlice(populationSize, sliceSize int) []int {
	if sliceSize > populationSize {
		panic("cannot sample more elements than available")
	}

	population := make([]int, populationSize)
	for i := range populationSize {
		population[i] = i
	}

	rand.Shuffle(populationSize, func(i, j int) {
		population[i], population[j] =
			population[j], population[i]
	})

	return population[:sliceSize]
}

func appendMessage(file *os.File, messages ...string) {
	messages = append(messages, "")
	for _, message := range messages {
		if _, err := fmt.Fprintln(file, message); err != nil {
			panic(err)
		}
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

func createResponse(client openai.Client, input string, previousResponseID string) (output string, currentResponseID string) {
	ctx := context.Background()

	// This could be extracted to some default params singleton expression at
	// some point.
	params := responses.ResponseNewParams{
		Model:           model,
		MaxOutputTokens: openai.Int(maxOutputTokens),
	}

	if previousResponseID != "" {
		params.PreviousResponseID = openai.String(previousResponseID)
	}

	params.Input = responses.ResponseNewParamsInputUnion{
		OfString: openai.String(input),
	}

	res, err := client.Responses.New(ctx, params)
	if err != nil {
		panic(err)
	}

	return res.OutputText(), res.ID
}
