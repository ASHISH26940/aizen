package cmd

import (
	"aizen/internal/ai"
	"aizen/internal/config"
	"aizen/internal/gmail"
	"aizen/internal/utils"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var (
	gmailAccountsFlag  []string
	gmailSummaryLimit  int
	gmailNoSummaryFlag bool
	gmailAuthAccount   string
)

var gmailCmd = &cobra.Command{
	Use:   "gmail",
	Short: "Analyze today's Gmail messages across accounts",
	Long:  "Fetch today's Gmail messages from one or more configured accounts and optionally summarize the latest emails.",
	Run: func(cmd *cobra.Command, args []string) {
		config.Load()

		accounts, err := gmail.LoadAccounts(config.App.GmailAccountsPath)
		if err != nil {
			utils.Error(fmt.Sprintf("Could not load Gmail accounts from %s: %v", config.App.GmailAccountsPath, err))
			return
		}

		if err := gmail.ValidateAccounts(accounts, true); err != nil {
			utils.Error(err.Error())
			return
		}

		accounts, err = gmail.FilterAccounts(accounts, gmailAccountsFlag)
		if err != nil {
			utils.Error(err.Error())
			return
		}

		var aiClient *ai.Client
		if !gmailNoSummaryFlag && gmailSummaryLimit > 0 {
			aiClient = ai.NewClient()
		}

		service := gmail.NewService(aiClient)
		service.SetProgressReporter(func(message string) {
			fmt.Printf("  ... %s\n", message)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()

		location := time.Now().Location()
		totalCount := 0

		for _, account := range accounts {
			utils.Info(fmt.Sprintf("Checking %s (%s)", account.Name, account.Email))

			result, err := service.AnalyzeToday(ctx, account, effectiveSummaryLimit(), location)
			if err != nil {
				utils.Error(fmt.Sprintf("%s: %v", account.Name, err))
				continue
			}

			totalCount += result.TodayCount
			fmt.Printf("  Today: %d emails\n", result.TodayCount)

			if result.Analysis != "" {
				fmt.Println()
				fmt.Println(indentBlock(result.Analysis, "  "))
			}

			if result.Analysis == "" && len(result.SampledMails) > 0 {
				for _, message := range result.SampledMails {
					fmt.Printf("  - %s | %s\n", safeValue(message.From, "Unknown sender"), safeValue(message.Subject, "(no subject)"))
				}
			}

			fmt.Println()
		}

		utils.Success(fmt.Sprintf("Total emails received today across %d account(s): %d", len(accounts), totalCount))
	},
}

var gmailAuthCmd = &cobra.Command{
	Use:   "auth",
	Short: "Authorize Gmail and Calendar access and save the refresh token",
	Run: func(cmd *cobra.Command, args []string) {
		config.Load()

		accounts, err := gmail.LoadAccounts(config.App.GmailAccountsPath)
		if err != nil {
			utils.Error(fmt.Sprintf("Could not load Gmail accounts from %s: %v", config.App.GmailAccountsPath, err))
			return
		}

		if err := gmail.ValidateAccounts(accounts, false); err != nil {
			utils.Error(err.Error())
			return
		}

		index, account, err := gmail.FindAccount(accounts, gmailAuthAccount)
		if err != nil {
			utils.Error(err.Error())
			return
		}

		service := gmail.NewService(nil)
		session, err := service.StartAuthSession(account)
		if err != nil {
			utils.Error(err.Error())
			return
		}

		fmt.Println("Open this URL in your browser and complete the Google consent flow for Gmail and Calendar:")
		fmt.Println()
		fmt.Println(session.AuthURL)
		fmt.Println()
		fmt.Printf("Waiting for Google to redirect back to %s ...\n", session.RedirectURL)

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()

		refreshToken, err := session.Complete(ctx)
		if err != nil {
			utils.Error(err.Error())
			return
		}

		accounts[index].RefreshToken = refreshToken
		if err := gmail.SaveAccounts(config.App.GmailAccountsPath, accounts); err != nil {
			utils.Error(fmt.Sprintf("Could not save refresh token: %v", err))
			return
		}

		utils.Success(fmt.Sprintf("Stored refresh token for %s in %s", account.Name, config.App.GmailAccountsPath))
	},
}

func effectiveSummaryLimit() int {
	if gmailNoSummaryFlag {
		return 0
	}
	if gmailSummaryLimit < 0 {
		return 0
	}
	return gmailSummaryLimit
}

func safeValue(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func indentBlock(value, prefix string) string {
	lines := strings.Split(strings.TrimSpace(value), "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}

func init() {
	gmailCmd.Flags().StringSliceVarP(&gmailAccountsFlag, "accounts", "a", nil, "Only analyze these account names or emails")
	gmailCmd.Flags().IntVarP(&gmailSummaryLimit, "n", "n", 5, "Number of recent emails to summarize per account")
	gmailCmd.Flags().BoolVar(&gmailNoSummaryFlag, "no-summary", false, "Only show counts, skip AI summarization")
	gmailAuthCmd.Flags().StringVar(&gmailAuthAccount, "account", "", "Account name or email to authorize")
	gmailCmd.AddCommand(gmailAuthCmd)
	rootCmd.AddCommand(gmailCmd)
}
