package cmd

import (
	"aizen/internal/ai"
	"aizen/internal/planner"
	"aizen/internal/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var planCmd = &cobra.Command{
	Use:   "plan",
	Args:  cobra.NoArgs,
	Short: "Generate today's execution plan",
	Run: func(cmd *cobra.Command, args []string) {
		tasks, err := taskService.GetPendingTasks()
		if err != nil {
			utils.Error("Failed to load tasks")
			return
		}

		if len(tasks) == 0 {
			utils.Error("No tasks available for planning")
			return
		}

		aiClient := ai.NewClient()
		plannerService := planner.NewPlanner(aiClient)

		planned, err := plannerService.GeneratePlan(tasks)
		if err != nil {
			utils.Info(err.Error())
		}

		fmt.Println("> Today's Plan\n")

		for i, t := range planned {
			fmt.Printf("%d. %s\n", i+1, t.Title)
			fmt.Printf("   Reason: %s\n\n", t.Reason)
		}
	},
}

func init() {
	rootCmd.AddCommand(planCmd)
}
