package cmd

import (
	"aizen/internal/utils"
	"strconv"

	"github.com/spf13/cobra"
)

var doneCmd = &cobra.Command{
	Use:   "done [id]",
	Short: "Mark as done",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			utils.Error("Provide Task ID")
			return
		}

		id, err := strconv.Atoi(args[0])
		if err != nil {
			utils.Error("Invalid id")
			return
		}

		if err := taskService.CompleteTask(id); err != nil {
			utils.Error("Task not found")
			return
		}

		utils.Success("Task marked as done")
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
}
