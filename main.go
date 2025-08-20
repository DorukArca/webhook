package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/go-resty/resty/v2"
)

const apiKEY = ""
const apiWSEP = "https://api.openai.com/v1/responses"
const webHook = "http://localhost:8080/webhook"

func main() {

	go func() {
		http.HandleFunc("/webhook", webhookHandler)
		log.Println("Webhook server running on :8080")
		log.Fatal(http.ListenAndServe(":8080", nil))
	}()

	fmt.Print("Enter a prompt: ")
	reader := bufio.NewReader(os.Stdin)
	prompt, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}

	triggerReq(prompt)

	select {}
}

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	log.Println("Webhook payload recieved:")
	log.Println(string(body))

	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		log.Println("Failed to parse JSON:", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if output, ok := data["output"].([]interface{}); ok {
		for _, item := range output {
			msg, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if contentArr, ok := msg["content"].([]interface{}); ok {
				for _, c := range contentArr {
					if contentItem, ok := c.(map[string]interface{}); ok {
						if t, ok := contentItem["text"].(string); ok {
							fmt.Println(t)
						}
					}
				}
			}
		}
	}

}

func triggerReq(prompt string) {
	client := resty.New()

	body := map[string]interface{}{
		"model": "o3-deep-research",
		"input": prompt,
		"webhook": map[string]string{
			"url": webHook,
		},
	}

	resp, err := client.R().SetAuthToken(apiKEY).SetHeader("Content-Type", "application/json").SetBody(body).Post(apiWSEP)
	if err != nil {
		log.Fatalf("Error sending request: %v", err)
	}

	log.Println("Requested, waiting for webhook.")
	log.Println(string(resp.Body()))
}
