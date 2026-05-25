package cmd

import (
	tasksvc "aizen/internal/tasks"
	"aizen/internal/utils"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var pendingCmd = &cobra.Command{
	Use:   "pending",
	Short: "Show pending tasks",
	Run: func(cmd *cobra.Command, args []string) {
		tasks, err := taskService.GetPendingTasks()
		if err != nil {
			utils.Error("Failed to load pending tasks")
			return
		}

		if len(tasks) == 0 {
			utils.Error("No pending tasks")
			return
		}

		grouped := make(map[string][]string)
		order := []string{}
		seen := make(map[string]bool)

		for _, t := range tasks {

			root := tasksvc.ExtractRoot(t.Title)

			var child string
			if strings.Contains(t.Title, "/") {
				parts := strings.SplitN(t.Title, "/", 2)
				child = strings.TrimSpace(parts[1])
			}

			// Track order of roots
			if !seen[root] {
				order = append(order, root)
				seen[root] = true
			}

			if child != "" {
				grouped[root] = append(grouped[root], child)
			} else {
				// ensure root exists even without children
				if _, ok := grouped[root]; !ok {
					grouped[root] = []string{}
				}
			}
		}

		// Print in stable order
		for _, root := range order {
			fmt.Println(root)

			for _, child := range grouped[root] {
				fmt.Printf("  ├─ %s\n", child)
			}
		}
	},
}

func init() {
	rootCmd.AddCommand(pendingCmd)
}
