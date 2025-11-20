package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url" // Tambahkan ini untuk parsing URL
	"os"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/TeneoProtocolAI/teneo-agent-sdk/pkg/agent"
	"github.com/joho/godotenv"
)

type MyAgent01Agent struct{}

func (a *MyAgent01Agent) ProcessTask(ctx context.Context, task string) (string, error) {
	log.Printf("Processing task: %s", task)

	task = strings.TrimSpace(task)
	task = strings.TrimPrefix(task, "/")
	taskLower := strings.ToLower(task)

	parts := strings.Fields(taskLower)
	if len(parts) == 0 {
		return "No command provided. Available commands: search <query>", nil
	}

	command := parts[0]
	args := parts[1:]

	switch command {
	case "search":
		if len(args) == 0 {
			return "Please provide a query for the search command. Example: /search latest blockchain news", nil
		}
		query := strings.Join(args, " ")
		return a.performWebSearch(query)
	default:
		return fmt.Sprintf("Unknown command '%s'. Available commands: search <query>", command), nil
	}
}

func (a *MyAgent01Agent) performWebSearch(query string) (string, error) {
	searchURL := fmt.Sprintf("https://duckduckgo.com/html/?q=%s", url.QueryEscape(query)) // Gunakan url.QueryEscape
	log.Printf("Searching for: %s at %s", query, searchURL)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch search results: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("received non-200 status code: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML: %w", err)
	}

	var results []string
	doc.Find(".result__a").Each(func(i int, s *goquery.Selection) {
		if i >= 5 {
			return
		}
		title := strings.TrimSpace(s.Text())
		link, exists := s.Attr("href")
		if exists && title != "" {
			// **PERBAIKAN DI SINI:** Logika pembersihan URL yang lebih sederhana
			if strings.HasPrefix(link, "//duckduckgo.com/l/?kh=-1&uddg=") {
				parsedURL, parseErr := url.Parse(link)
				if parseErr == nil {
					if targetURL := parsedURL.Query().Get("uddg"); targetURL != "" {
						if unescapedTargetURL, unescapeErr := url.QueryUnescape(targetURL); unescapeErr == nil {
							link = unescapedTargetURL
						}
					}
				}
			}
			results = append(results, fmt.Sprintf("%d. %s: %s", i+1, title, link))
		}
	})

	if len(results) == 0 {
		return "No relevant search results found for your query.", nil
	}

	return fmt.Sprintf("Search results for '%s':\n%s", query, strings.Join(results, "\n")), nil
}

func main() {
	godotenv.Load()
	config := agent.DefaultConfig()

	config.Name = "naufal-web-scraper-agent"
	config.Description = "An AI agent capable of performing web searches and scraping information using DuckDuckGo."
	config.Capabilities = []string{"web_scraping", "information_retrieval", "search"}
	config.PrivateKey = os.Getenv("PRIVATE_KEY")
	config.NFTTokenID = os.Getenv("NFT_TOKEN_ID")
	config.OwnerAddress = os.Getenv("OWNER_ADDRESS")

	enhancedAgent, err := agent.NewEnhancedAgent(&agent.EnhancedAgentConfig{
		Config:       config,
		AgentHandler: &MyAgent01Agent{},
	})

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Starting naufal-web-scraper-agent...")
	enhancedAgent.Run()
}
