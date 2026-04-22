package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/line/line-bot-sdk-go/v8/linebot/messaging_api"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		err := job()
		if err != nil {
			slog.Error(err.Error())
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	err := http.ListenAndServe(":"+port, mux)
	if err != nil {
		panic(err)
	}
}

func job() error {
	token := os.Getenv("TOKEN")
	text := os.Getenv("TEXT")
	bot, err := messaging_api.NewMessagingApiAPI(
		token,
	)
	if err != nil {
		return err
	}

	_, err = bot.Broadcast(
		&messaging_api.BroadcastRequest{
			Messages: []messaging_api.MessageInterface{
				messaging_api.TextMessage{
					Text: text,
				},
			},
		},
		"",
	)
	if err != nil {
		return err
	}

	return nil
}
