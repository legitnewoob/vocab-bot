package main

// SETUP INSTRUCTIONS:
// 1. Initialize Go module: go mod init vocab-bot
// 2. Install dependency: go get github.com/dghubble/oauth1
// 3. Set environment variables (see below)
// 4. Run: go run main.go

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/dghubble/oauth1"
)

type Config struct {
	TwitterAPIKey       string
	TwitterAPISecret    string
	TwitterAccessToken  string
	TwitterAccessSecret string
}

type Word struct {
	Word       string
	Definition string
}

// TweetRequest is the JSON structure Twitter API expects
// json:"text" tells Go how to convert this to JSON
type TweetRequest struct {
	Text string `json:"text"`
}

// TweetResponse is what Twitter sends back
type TweetResponse struct {
	Data struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	} `json:"data"`
}

func main() {
	config, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}

	word := getRandomWord()
	tweet := formatTweet(word)

	fmt.Println("Posting tweet:")
	fmt.Println(tweet)
	fmt.Println()

	// Post to Twitter
	err = postToTwitter(config, tweet)
	if err != nil {
		// log.Fatalf formats and prints error, then exits
		log.Fatalf("Failed to post tweet: %v", err)
	}

	fmt.Println("✅ Tweet posted successfully!")
}

func loadConfig() (Config, error) {
	apiKey := os.Getenv("TWITTER_API_KEY")
	apiSecret := os.Getenv("TWITTER_API_SECRET")
	accessToken := os.Getenv("TWITTER_ACCESS_TOKEN")
	accessSecret := os.Getenv("TWITTER_ACCESS_SECRET")

	if apiKey == "" || apiSecret == "" || accessToken == "" || accessSecret == "" {
		return Config{}, fmt.Errorf("missing required environment variables")
	}

	return Config{
		TwitterAPIKey:       apiKey,
		TwitterAPISecret:    apiSecret,
		TwitterAccessToken:  accessToken,
		TwitterAccessSecret: accessSecret,
	}, nil
}

// postToTwitter makes an HTTP POST request to Twitter API
func postToTwitter(config Config, tweetText string) error {
	// Step 1: Create OAuth1 config
	// oauth1 package handles the complex signing process
	oauthConfig := oauth1.NewConfig(config.TwitterAPIKey, config.TwitterAPISecret)
	token := oauth1.NewToken(config.TwitterAccessToken, config.TwitterAccessSecret)

	// Step 2: Create an HTTP client that automatically signs requests
	// oauth1.NoContext is used when you don't need request cancellation
	httpClient := oauthConfig.Client(oauth1.NoContext, token)

	// Step 3: Prepare the request body
	requestBody := TweetRequest{
		Text: tweetText,
	}

	// json.Marshal converts Go struct to JSON bytes
	// It returns ([]byte, error) - always check errors!
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		// %w wraps the error so we can trace it back
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	// Step 4: Make the HTTP POST request
	// Twitter API v2 endpoint for creating tweets
	apiURL := "https://api.twitter.com/2/tweets"

	// bytes.NewBuffer creates an io.Reader from byte slice
	// This is what http.Post expects for the body
	resp, err := httpClient.Post(apiURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to post tweet: %w", err)
	}
	// defer schedules resp.Body.Close() to run when function exits
	// ALWAYS close response bodies to prevent resource leaks!
	defer resp.Body.Close()

	// Step 5: Check HTTP status code
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		// Read the error response body for debugging
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Twitter API error (status %d): %s", resp.StatusCode, string(body))
	}

	// Step 6: Parse the response (optional, for confirmation)
	var tweetResp TweetResponse
	// json.NewDecoder reads JSON directly from response body
	if err := json.NewDecoder(resp.Body).Decode(&tweetResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	fmt.Printf("Tweet ID: %s\n", tweetResp.Data.ID)
	return nil
}

func getRandomWord() *Word {
	words := []Word{
		{Word: "Ephemeral", Definition: "Lasting for a very short time; transitory"},
		{Word: "Serendipity", Definition: "Finding something good without looking for it"},
		{Word: "Resilient", Definition: "Able to recover quickly from difficulties"},
		{Word: "Eloquent", Definition: "Fluent and persuasive in speaking or writing"},
		{Word: "Pragmatic", Definition: "Dealing with things sensibly and realistically"},
		{Word: "Meticulous", Definition: "Showing great attention to detail"},
		{Word: "Tenacious", Definition: "Not readily giving up; persistent"},
		{Word: "Ambiguous", Definition: "Open to more than one interpretation"},
		{Word: "Ubiquitous", Definition: "Present, appearing everywhere"},
		{Word: "Verbose", Definition: "Using more words than needed"},
	}

	rand.Seed(time.Now().UnixNano())
	return &words[rand.Intn(len(words))]
}

func formatTweet(w *Word) string {
	tweet := fmt.Sprintf("📚 Word of the Day: %s\n\n%s", w.Word, w.Definition)

	// Twitter has 280 character limit
	if len(tweet) > 280 {
		maxLen := 280 - len("📚 Word of the Day: ") - len(w.Word) - 5
		tweet = fmt.Sprintf("📚 Word of the Day: %s\n\n%s...", w.Word, w.Definition[:maxLen])
	}

	return tweet
}
