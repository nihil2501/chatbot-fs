package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/responses"
)

const openaiApiUrl = "https://api.openai.com/v1/chat/completions"

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}

	// body1 := createChatCompletion("{}")
	// fmt.Println(body1)

	body2 := createResponse("this was my first input")
	fmt.Println(body2)
}

func createResponse(input string) string {
	client := openai.NewClient()
	ctx := context.TODO()
	defaultParams := responses.ResponseNewParams{
		Model:           openai.ChatModelGPT4_1,
		MaxOutputTokens: openai.Int(100),
	}

	paramsFirst := defaultParams
	paramsFirst.Input = responses.ResponseNewParamsInputUnion{
		OfString: openai.String(input),
	}

	res, err := client.Responses.New(ctx, paramsFirst)
	if err != nil {
		log.Fatal(err)
	}

	paramsSecond := defaultParams
	paramsSecond.PreviousResponseID = openai.String(res.ID)
	paramsSecond.Input = responses.ResponseNewParamsInputUnion{
		OfString: openai.String("repeat back my first input but in reverse"),
	}

	res, err = client.Responses.New(ctx, paramsSecond)
	if err != nil {
		log.Fatal(err)
	}

	return res.OutputText()
}

func createChatCompletion(reqBodyString string) string {
	reqBody := strings.NewReader(reqBodyString)
	req, err := http.NewRequest("POST", openaiApiUrl, reqBody)
	if err != nil {
		log.Fatal(err)
	}

	openaiApiKey := os.Getenv("OPENAI_API_KEY")
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %v", openaiApiKey))
	req.Header.Add("Content-Type", "application/json; charset=utf-8")

	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		err = resp.Body.Close()
		if err != nil {
			log.Fatal(err)
		}
	}()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	body := string(bodyBytes)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		log.Fatal(resp.Status, body)
	}

	return body
}
