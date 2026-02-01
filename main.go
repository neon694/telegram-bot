package main

import (
 "log"
 "github.com/go-telegram-bot-api/telegram-bot-api/v5"
 "os"
 "github.com/joho/godotenv"
 "slices"
 "fmt"
)

func main() {
var ChatIDs []int64

err := godotenv.Load()
  if err != nil {
    log.Fatal("Error loading .env file")
  }

 token := os.Getenv("TELEGRAM_TOKEN")
  if token == "" {
    log.Fatal("Token is empty")
  }

  bot, err := tgbotapi.NewBotAPI(token)
  if err != nil {
      log.Fatal(err)
   }
  bot.Debug = true

  u := tgbotapi.NewUpdate(0)
  u.Timeout = 60
  updates := bot.GetUpdatesChan(u)

  for update := range updates {
      if update.Message == nil {
         continue
      }

    ChatID := update.Message.Chat.ID 

    if !slices.Contains(ChatIDs, ChatID) {
        fmt.Printf("Add to slices: %d\n", ChatID)
        ChatIDs = append(ChatIDs, ChatID)
        fmt.Printf("Count: %d\n", len(ChatIDs)) 
        }
        reply := tgbotapi.NewMessage(ChatID, "Hello")
  bot.Send(reply)
  if update.Message.Text == "/start" {
   for _, id := range ChatIDs {
    fmt.Printf("Send to Chat: %d\n", id)
    msg := tgbotapi.NewMessage(id, "Hello, Lol")
    bot.Send(msg)
   }
  }
 }
}