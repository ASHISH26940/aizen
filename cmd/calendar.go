package cmd

import (
	"aizen/internal/config"
	"aizen/internal/gmail"
	"aizen/internal/utils"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var calendarAccountsFlag []string

var calendarCmd = &cobra.Command{
	Use:   "calendar",
	Short: "Show today's Google Calendar events across accounts",
	Long:  "Fetch today's Google Calendar events from one or more configured Google accounts.",
	Run: func(cmd *cobra.Command, args []string) {
		config.Load()

		accounts, err := gmail.LoadAccounts(config.App.GmailAccountsPath)
		if err != nil {
			utils.Error(fmt.Sprintf("Could not load Google accounts from %s: %v", config.App.GmailAccountsPath, err))
			return
		}

		if err := gmail.ValidateAccounts(accounts, true); err != nil {
			utils.Error(err.Error())
			return
		}

		accounts, err = gmail.FilterAccounts(accounts, calendarAccountsFlag)
		if err != nil {
			utils.Error(err.Error())
			return
		}

		service := gmail.NewService(nil)
		service.SetProgressReporter(func(message string) {
			fmt.Printf("  ... %s\n", message)
		})

		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()

		location := time.Now().Location()
		today := time.Now().In(location)
		totalEvents := 0

		fmt.Printf("%s%s%s\n", utils.ColorBold, today.Format("Monday, 02 January 2006"), utils.ColorReset)
		fmt.Printf("%s%s%s\n\n", utils.ColorDim, calendarQuoteForDay(today), utils.ColorReset)

		for _, account := range accounts {
			utils.Info(fmt.Sprintf("Checking calendar for %s (%s)", account.Name, account.Email))

			result, err := service.AnalyzeCalendarToday(ctx, account, location)
			if err != nil {
				utils.Error(fmt.Sprintf("%s: %v", account.Name, err))
				continue
			}

			totalEvents += result.TodayCount
			fmt.Printf("  Today: %d event(s)\n", result.TodayCount)

			if len(result.Events) == 0 {
				fmt.Println("  No events scheduled for today. Day is open.")
				fmt.Println()
				continue
			}

			for _, event := range result.Events {
				fmt.Printf("  - %s | %s", formatCalendarTime(event, location), safeValue(event.Summary, "(no title)"))
				if strings.TrimSpace(event.Location) != "" {
					fmt.Printf(" | %s", event.Location)
				}
				fmt.Println()
			}

			fmt.Println()
		}

		utils.Success(fmt.Sprintf("Total calendar events today across %d account(s): %d", len(accounts), totalEvents))
	},
}

func formatCalendarTime(event gmail.Event, tz *time.Location) string {
	if event.AllDay {
		return "All day"
	}

	start := event.Start.In(tz).Format("3:04 PM")
	end := event.End.In(tz).Format("3:04 PM")
	return start + " - " + end
}

func calendarQuoteForDay(now time.Time) string {
	quotes := []string{
		"Small steps still count as forward motion.",
		"Protect your time before the day spends it for you.",
		"Clarity first, speed second.",
		"An open day is a chance to choose what matters.",
		"Finish one meaningful thing before chasing ten new ones.",
		"Quiet calendars can be powerful when used with intention.",
		"What gets scheduled gets a better chance to happen.",
	}

	return quotes[now.YearDay()%len(quotes)]
}

func init() {
	calendarCmd.Flags().StringSliceVarP(&calendarAccountsFlag, "accounts", "a", nil, "Only analyze these account names or emails")
	rootCmd.AddCommand(calendarCmd)
}
