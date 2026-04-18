package cmd

import (
	"aizen/internal/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var todayCmd = &cobra.Command{
	Use:   "today",
	Short: "Show todays fouces tasks",
	Run: func(cmd *cobra.Command, args []string) {
		tasks, err := taskService.GetTodayTasks(3)
		if err != nil {
			utils.Error("Failed to load tasks")
			return
		}

		if len(tasks) == 0 {
			utils.Error("No tasks for today")
			return
		}

		fmt.Println("Today's Focus:")
		for _, t := range tasks {
			fmt.Printf("[%d]  %s\n", t.ID, t.Title)
		}
	},
}

func init() {
	rootCmd.AddCommand(todayCmd)
}
