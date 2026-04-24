package cmd

import (
	"aizen/internal/config"
	"aizen/internal/tasks"
	"aizen/internal/utils"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"gorm.io/gorm"
)

var DB *gorm.DB
var taskService *tasks.Service

func SetDB(database *gorm.DB) {
	DB = database
	taskService = tasks.NewService(database)
}

var rootCmd = &cobra.Command{
	Use:   "aizen",
	Short: "Strategic CLI system",
	Long:  "Aizen - discipline through terminal command.",
	Run: func(cmd *cobra.Command, args []string) {
		if utils.IsInteractiveTerminal() {
			runInteractiveHome()
			return
		}

		cmd.Help()
	},
}

func runInteractiveHome() {
	for {
		fmt.Printf("%s%sAizen%s\n", utils.ColorCyan, utils.ColorBold, utils.ColorReset)
		fmt.Printf("%sChoose a command with arrows, then press Enter.%s\n\n", utils.ColorDim, utils.ColorReset)

		choice, err := utils.Select("What do you want to do?", []utils.SelectOption{
			{Label: "Add task", Value: "add", Hint: "capture something new"},
			{Label: "Today's focus", Value: "today", Hint: "see top tasks"},
			{Label: "Pending tasks", Value: "pending", Hint: "browse the queue"},
			{Label: "Plan today", Value: "plan", Hint: "AI-ranked execution plan"},
			{Label: "Gmail analysis", Value: "gmail", Hint: "count and summarize today's emails"},
			{Label: "Calendar today", Value: "calendar", Hint: "see today's events"},
			{Label: "Mark task done", Value: "done", Hint: "finish by task id"},
			{Label: "Ask Aizen", Value: "ask", Hint: "chat with the model"},
			{Label: "Journal", Value: "journal", Hint: "open today's entry"},
			{Label: "Deploy app", Value: "deploy", Hint: "Preview or production deployment"},
			{Label: "Exit", Value: "exit", Hint: "close Aizen"},
		})
		if err != nil {
			utils.Error(err.Error())
			return
		}

		fmt.Println()

		switch choice.Value {
		case "add":
			addCmd.Run(addCmd, nil)
		case "today":
			todayCmd.Run(todayCmd, nil)
		case "pending":
			pendingCmd.Run(pendingCmd, nil)
		case "plan":
			planCmd.Run(planCmd, nil)
		case "gmail":
			gmailCmd.Run(gmailCmd, nil)
		case "calendar":
			calendarCmd.Run(calendarCmd, nil)
		case "done":
			runInteractiveDone()
		case "ask":
			runInteractiveAsk()
		case "journal":
			journalCmd.Run(journalCmd, nil)
		case "deploy":
			deployCmd.Run(deployCmd, nil)
			continue
		case "exit":
			fmt.Printf("%sSee you soon.%s\n", utils.ColorDim, utils.ColorReset)
			return
		}

		fmt.Printf("\n%sPress Enter to return to the menu...%s", utils.ColorDim, utils.ColorReset)
		_, _ = utils.PromptLine("")
		fmt.Println()
	}
}

func runInteractiveDone() {
	value, err := utils.PromptLine("Task ID")
	if err != nil {
		utils.Error(err.Error())
		return
	}

	value = strings.TrimSpace(value)
	if value == "" {
		utils.Error("Task ID cannot be empty")
		return
	}

	doneCmd.Run(doneCmd, []string{value})
}

func runInteractiveAsk() {
	value, err := utils.PromptLine("Ask Aizen")
	if err != nil {
		utils.Error(err.Error())
		return
	}

	value = strings.TrimSpace(value)
	if value == "" {
		utils.Error("Prompt cannot be empty")
		return
	}

	askCmd.Run(askCmd, []string{value})
}

func Execute() {
	config.Load()
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
