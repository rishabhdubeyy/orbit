package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

type ApiResponse struct {
	Type string `json:"type"`
}

func getData(username string) {
	URL := fmt.Sprintf("https://api.github.com/users/%s/events", username)

	resp, err := http.Get(URL)
	if err != nil {
		log.Fatal(err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	var data []ApiResponse

	err = json.Unmarshal(body, &data)

	if err != nil {
		log.Fatal(err)
	}

	pushEvent := 0
	prEvent := 0

	for _, event := range data {
		if event.Type == "PushEvent" {
			pushEvent++
		}

		if event.Type == "PullRequestEvent" {
			prEvent++
		}
	}
	fmt.Printf("==========%s==========\n", username)
	fmt.Printf("- Pushed total %d commits\n", pushEvent)
	fmt.Printf("- Total %d PR by %s\n", prEvent, username)
}

func main() {
	var username string
	if len(os.Args) < 2 {
		fmt.Println("Usage: orbit <github username>")
		return
	} else {
		username = os.Args[1]
	}
	getData(username)
}
