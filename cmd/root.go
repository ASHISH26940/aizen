package cmd

import (
	"aizen/internal/ai"
	"aizen/internal/config"
	"aizen/internal/tasks"
	"aizen/internal/utils"
	"fmt"
	"os"
	"path/filepath"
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

		choice, err := utils.Select("What will you execute?", []utils.SelectOption{
			{Label: "Add task        ", Value: "add", Hint: "Capture something new"},
			{Label: "View today's focus ", Value: "today", Hint: "See top tasks"},
			{Label: "View pending tasks", Value: "pending", Hint: "Browse the queue"},
			{Label: "Generate plan    ", Value: "plan", Hint: "AI-ranked execution plan"},
			{Label: "Check Gmail      ", Value: "gmail", Hint: "Count and summarize today's emails"},
			{Label: "Check calendar   ", Value: "calendar", Hint: "See today's events"},
			{Label: "Mark task as done", Value: "done", Hint: "Finish a task by ID"},
			{Label: "Ask Aizen        ", Value: "ask", Hint: "Chat with the model"},
			{Label: "Open journal     ", Value: "journal", Hint: "Write today's entry"},
			{Label: "Exit             ", Value: "exit", Hint: "Close Aizen"},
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
			runInteractiveAskSession()
		case "journal":
			journalCmd.Run(journalCmd, nil)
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
	value, err := utils.PromptLine("Ask Aizen: ")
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

func runInteractiveAskSession() {
	config.Load()
	client := ai.NewClient()

	basePath := "/home/kai/Documents/notes/dystopia"
	sessionPath := filepath.Join(basePath, "sessions")
	os.MkdirAll(sessionPath, os.ModePerm)

	sessionFile := filepath.Join(sessionPath, utils.Today()+"-chat.md")

	fmt.Println("\nEnter conversation mode (extt or :q)\n")

	for {
		// --- INPUT ---
		input, err := utils.PromptLine("Master: ")
		if err != nil {
			return
		}

		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		// --- EXIT CONDITION ---
		if input == "exit" || input==":q" {
			break
		}

		// --- LOAD CONTEXT ---
		context := loadRecentContext(sessionFile, 20)
		fullPrompt := context + "\n\nUser: " + input

		// --- AI RESPONSE ---
		res, err := client.AskLocal(fullPrompt)
		if err != nil {
			fmt.Println("Local model failed:", err)
			continue
		}

		// --- OUTPUT ---
		fmt.Println("\n> Aizen:")
		fmt.Println(res)
		fmt.Println()

		// --- SAVE ---
		f, err := os.OpenFile(sessionFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err == nil {
			defer f.Close()

			entry := fmt.Sprintf(
				"\n### %s\n\n**Master:** %s\n\n**Aizen:** %s\n",
				utils.Now(),
				input,
				res,
			)

			f.WriteString(entry)
		}
	}

	fmt.Println("\nExiting conversation...\n")
}

func Execute() {
	config.Load()
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
