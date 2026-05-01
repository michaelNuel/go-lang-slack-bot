package main

import (
	"context"
	"fmt"
	"github.com/shomali11/slacker"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

func printCommandEvents(analyticsChannel <-chan *slacker.CommandEvent) {
	for event := range analyticsChannel {
		fmt.Println("Command Events")
		fmt.Println(event.Timestamp)
		fmt.Println(event.Command)
		fmt.Println(event.Event)
		fmt.Println(event.Parameters)
		fmt.Println(event.Event)
		fmt.Println()
	}
}

func main() {

	botToken := os.Getenv("SLACK_BOT_TOKEN")
	appToken := os.Getenv("SLACK_APP_TOKEN")

	if botToken == "" || appToken == "" {
		log.Fatal("SLACK_BOT_TOKEN and SLACK_APP_TOKEN environment variables are required")
	}

	bot := slacker.NewClient(botToken, appToken)

	go printCommandEvents(bot.CommandEvents())

	bot.Command("my yob is <date>", &slacker.CommandDefinition{
		Description: "Calculate age with full birthdate (format: YYYY-MM-DD)",
		Handler: func(botCtx slacker.BotContext, request slacker.Request, response slacker.ResponseWriter) {
			dateStr := request.Param("date")

			parts := strings.Split(dateStr, "-")
			if len(parts) != 3 {
				response.Reply("Invalid date format. Please use YYYY-MM-DD")
				return
			}

			yob, err := strconv.Atoi(parts[0])

			if err != nil {
				response.Reply("❌ Invalid year format")
				return
			}

			birthMonth, err := strconv.Atoi(parts[1])
			if err != nil || birthMonth < 1 || birthMonth > 12 {
				response.Reply("❌ Invalid month. Please provide a number between 1-12")
				return
			}

			birthDay, err := strconv.Atoi(parts[2])
			if err != nil || birthDay < 1 || birthDay > 31 {
				response.Reply("❌ Invalid day. Please provide a number between 1-31")
				return
			}

			// Create birth date object
			birthDate := time.Date(yob, time.Month(birthMonth), birthDay, 0, 0, 0, 0, time.UTC)
			now := time.Now()

			// Calculate age
			age := now.Year() - birthDate.Year()

			// Adjust if birthday hasn't occurred yet this year
			if now.YearDay() < birthDate.YearDay() {
				age--
			}

			// Check if today is their birthday
			isBirthday := now.Month() == birthDate.Month() && now.Day() == birthDate.Day()

			// Calculate next birthday
			var responseText string
			if isBirthday {
				responseText = fmt.Sprintf("🎂 Happy Birthday! You are now %d years old! 🎉", age)
			} else {
				// Calculate days until next birthday
				nextBirthday := time.Date(now.Year(), birthDate.Month(), birthDate.Day(), 0, 0, 0, 0, time.UTC)
				if nextBirthday.Before(now) {
					nextBirthday = nextBirthday.AddDate(1, 0, 0)
				}
				daysUntil := int(nextBirthday.Sub(now).Hours() / 24)

				responseText = fmt.Sprintf("You are %d years old. Your next birthday is in %d days! 🎈", age, daysUntil)
			}

			response.Reply(responseText)
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err := bot.Listen(ctx)
	if err != nil {
		log.Fatal(err)
	}
}
