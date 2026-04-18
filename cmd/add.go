package cmd

import (
	"aizen/internal/tasks"
	"aizen/internal/utils"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var (
	addPriority    int
	addImportance  int
	addEstimate    int
	addCategory    string
	addDueDate     string
	addInteractive bool
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new task",
	Run: func(cmd *cobra.Command, args []string) {
		if shouldUseInteractiveAdd(args) {
			input, err := runAddWizard(args)
			if err != nil {
				utils.Error(err.Error())
				return
			}

			if _, err := taskService.CreateTask(input); err != nil {
				utils.Error(err.Error())
				return
			}

			utils.Success("Task added")
			return
		}

		input, err := buildCreateTaskInput(args)
		if err != nil {
			utils.Error(err.Error())
			return
		}

		if _, err := taskService.CreateTask(input); err != nil {
			utils.Error(err.Error())
			return
		}

		utils.Success("Task added")
	},
}

func shouldUseInteractiveAdd(args []string) bool {
	if !addInteractive || !utils.IsInteractiveTerminal() {
		return false
	}

	return len(args) == 0 || !cmdFlagsProvided()
}

func cmdFlagsProvided() bool {
	return addPriority != 0 ||
		addImportance != 0 ||
		addEstimate != 0 ||
		addCategory != "" ||
		addDueDate != ""
}

func buildCreateTaskInput(args []string) (tasks.CreateTaskInput, error) {
	if len(args) == 0 {
		return tasks.CreateTaskInput{}, fmt.Errorf("provide task title")
	}

	title := normalizeTitle(strings.Join(args, " "))
	if title == "" {
		return tasks.CreateTaskInput{}, fmt.Errorf("task title cannot be empty")
	}

	dueDate, err := parseDueDate(addDueDate)
	if err != nil {
		return tasks.CreateTaskInput{}, err
	}

	return tasks.CreateTaskInput{
		Title:           title,
		Priority:        addPriority,
		Importance:      addImportance,
		EstimateMinutes: addEstimate,
		Category:        strings.TrimSpace(addCategory),
		DueDate:         dueDate,
	}, nil
}

func runAddWizard(args []string) (tasks.CreateTaskInput, error) {
	fmt.Printf("%s%sAizen Task Wizard%s\n", utils.ColorCyan, utils.ColorBold, utils.ColorReset)
	fmt.Printf("%sUse arrows to move and Enter or Space to choose.%s\n\n", utils.ColorDim, utils.ColorReset)

	title := ""
	if len(args) > 0 {
		title = normalizeTitle(strings.Join(args, " "))
		fmt.Printf("%sTitle:%s %s\n\n", utils.ColorYellow, utils.ColorReset, title)
	} else {
		value, err := utils.PromptLine("Task title")
		if err != nil {
			return tasks.CreateTaskInput{}, err
		}
		title = normalizeTitle(value)
	}

	if title == "" {
		return tasks.CreateTaskInput{}, fmt.Errorf("task title cannot be empty")
	}

	category, err := chooseCategory()
	if err != nil {
		return tasks.CreateTaskInput{}, err
	}

	priority, err := chooseNumeric("Priority", 0, 5, "0 = none, 5 = highest")
	if err != nil {
		return tasks.CreateTaskInput{}, err
	}

	importance, err := chooseNumeric("Importance", 0, 5, "0 = none, 5 = highest")
	if err != nil {
		return tasks.CreateTaskInput{}, err
	}

	estimate, err := chooseEstimate()
	if err != nil {
		return tasks.CreateTaskInput{}, err
	}

	dueDate, err := chooseDueDate()
	if err != nil {
		return tasks.CreateTaskInput{}, err
	}

	return tasks.CreateTaskInput{
		Title:           title,
		Priority:        priority,
		Importance:      importance,
		EstimateMinutes: estimate,
		Category:        category,
		DueDate:         dueDate,
	}, nil
}

func normalizeTitle(title string) string {
	title = strings.TrimSpace(title)
	return strings.Join(strings.Fields(title), " ")
}

func parseDueDate(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, fmt.Errorf("due date must be in YYYY-MM-DD format")
	}

	return &parsed, nil
}

func chooseCategory() (string, error) {
	options := []utils.SelectOption{
		{Label: "none", Value: "", Hint: "leave category empty"},
		{Label: "os", Value: "os", Hint: "operating systems"},
		{Label: "study", Value: "study", Hint: "general learning"},
		{Label: "work", Value: "work", Hint: "job or freelance"},
		{Label: "content", Value: "content", Hint: "writing or video"},
		{Label: "personal", Value: "personal", Hint: "life admin"},
		{Label: "custom", Value: "__custom__", Hint: "type your own"},
	}

	choice, err := utils.Select("Category", options)
	if err != nil {
		return "", err
	}

	if choice.Value != "__custom__" {
		return choice.Value, nil
	}

	value, err := utils.PromptLine("Custom category")
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(value), nil
}

func chooseNumeric(label string, min int, max int, hint string) (int, error) {
	var options []utils.SelectOption
	for i := min; i <= max; i++ {
		options = append(options, utils.SelectOption{
			Label: strconv.Itoa(i),
			Value: strconv.Itoa(i),
			Hint:  hint,
		})
	}

	choice, err := utils.Select(label, options)
	if err != nil {
		return 0, err
	}

	value, err := strconv.Atoi(choice.Value)
	if err != nil {
		return 0, err
	}

	return value, nil
}

func chooseEstimate() (int, error) {
	options := []utils.SelectOption{
		{Label: "0 min", Value: "0", Hint: "not estimated"},
		{Label: "15 min", Value: "15", Hint: "tiny task"},
		{Label: "30 min", Value: "30", Hint: "short focus block"},
		{Label: "45 min", Value: "45", Hint: "default study block"},
		{Label: "60 min", Value: "60", Hint: "deep work"},
		{Label: "90 min", Value: "90", Hint: "big session"},
		{Label: "120 min", Value: "120", Hint: "long task"},
	}

	choice, err := utils.Select("Estimate", options)
	if err != nil {
		return 0, err
	}

	value, err := strconv.Atoi(choice.Value)
	if err != nil {
		return 0, err
	}

	return value, nil
}

func chooseDueDate() (*time.Time, error) {
	options := []utils.SelectOption{
		{Label: "No due date", Value: "", Hint: "leave it open-ended"},
		{Label: "Today", Value: "today", Hint: time.Now().Format("2006-01-02")},
		{Label: "Tomorrow", Value: "tomorrow", Hint: time.Now().Add(24 * time.Hour).Format("2006-01-02")},
		{Label: "Custom date", Value: "custom", Hint: "type YYYY-MM-DD"},
	}

	choice, err := utils.Select("Due date", options)
	if err != nil {
		return nil, err
	}

	switch choice.Value {
	case "":
		return nil, nil
	case "today":
		t := time.Now()
		return dateOnlyPointer(t), nil
	case "tomorrow":
		t := time.Now().Add(24 * time.Hour)
		return dateOnlyPointer(t), nil
	default:
		value, err := utils.PromptLine("Due date (YYYY-MM-DD)")
		if err != nil {
			return nil, err
		}
		return parseDueDate(value)
	}
}

func dateOnlyPointer(t time.Time) *time.Time {
	parsed, _ := time.Parse("2006-01-02", t.Format("2006-01-02"))
	return &parsed
}

func init() {
	addCmd.Flags().IntVar(&addPriority, "priority", 0, "Task priority score")
	addCmd.Flags().IntVar(&addImportance, "importance", 0, "Task importance score")
	addCmd.Flags().IntVar(&addEstimate, "estimate", 0, "Estimated effort in minutes")
	addCmd.Flags().StringVar(&addCategory, "category", "", "Task category")
	addCmd.Flags().StringVar(&addDueDate, "due", "", "Due date in YYYY-MM-DD format")
	addCmd.Flags().BoolVar(&addInteractive, "interactive", true, "Use interactive terminal prompts")

	rootCmd.AddCommand(addCmd)
}
