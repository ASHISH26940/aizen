package cmd

import (
	"aizen/internal/utils"
	"aizen/internal/webpreview"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

var previewCmd = &cobra.Command{
	Use:   "preview",
	Short: "Share your work online",
	Long:  "Deploy your current directory as a web preview.",
	Run: func(cmd *cobra.Command, args []string) {
		runPreviewLink(cmd, args)
	},
}

var previewLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Login to webpreview via GitHub",
	Run: func(cmd *cobra.Command, args []string) {
		existing := webpreview.GetAuth()
		if existing != nil {
			fmt.Printf("\n  Already logged in as %s%s%s. Run %s`aizen preview logout`%s first.\n\n",
				utils.ColorBold, existing.Username, utils.ColorReset,
				utils.ColorDim, utils.ColorReset)
			return
		}

		fmt.Printf("\n  %swebpreview%s %s— login with GitHub%s\n\n",
			utils.ColorBold, utils.ColorReset, utils.ColorDim, utils.ColorReset)

		username, err := webpreview.PerformLogin()
		if err != nil {
			fmt.Printf("\n  %sLogin failed: %s%s\n\n", utils.ColorRed, err.Error(), utils.ColorReset)
			return
		}

		fmt.Printf("  %sLogged in%s as %s%s%s\n\n",
			utils.ColorGreen, utils.ColorReset, utils.ColorBold, username, utils.ColorReset)
	},
}

var previewLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Logout of webpreview",
	Run: func(cmd *cobra.Command, args []string) {
		auth := webpreview.GetAuth()
		if auth == nil {
			fmt.Printf("\n  Not logged in.\n\n")
			return
		}
		webpreview.RemoveAuth()
		fmt.Printf("\n  %sLogged out.%s Was logged in as %s%s%s.\n\n",
			utils.ColorDim, utils.ColorReset, utils.ColorBold, auth.Username, utils.ColorReset)
	},
}

var previewListCmd = &cobra.Command{
	Use:   "list",
	Short: "List your deployments",
	Run: func(cmd *cobra.Command, args []string) {
		auth := webpreview.GetAuth()
		if auth == nil {
			fmt.Printf("\n  %sLogin required.%s Run %s`aizen preview login`%s first.\n\n",
				utils.ColorRed, utils.ColorReset, utils.ColorDim, utils.ColorReset)
			return
		}

		fmt.Printf("\n  %swebpreview%s %s— your deployments%s\n\n",
			utils.ColorBold, utils.ColorReset, utils.ColorDim, utils.ColorReset)

		deploys, err := webpreview.ListDeploys()
		if err != nil {
			fmt.Printf("  %sFailed to list deployments:%s %s\n\n", utils.ColorRed, utils.ColorReset, err.Error())
			return
		}

		if len(deploys) == 0 {
			fmt.Printf("  %sNo active deployments.%s\n\n", utils.ColorDim, utils.ColorReset)
			return
		}

		for _, d := range deploys {
			expires, _ := time.Parse(time.RFC3339, d.ExpiresAt)
			remaining := time.Until(expires)
			hours := int(remaining.Hours())
			mins := int(remaining.Minutes()) % 60
			if hours < 0 {
				hours = 0
			}
			if mins < 0 {
				mins = 0
			}

			timeLeft := fmt.Sprintf("%dm left", mins)
			if hours > 0 {
				timeLeft = fmt.Sprintf("%dh %dm left", hours, mins)
			}

			lock := ""
			if d.HasPassword {
				lock = fmt.Sprintf("  %s🔒%s", utils.ColorDim, utils.ColorReset)
			}

			fmt.Printf("  %s%s%s  %s%s%s%s\n",
				utils.ColorGreen, utils.ColorBold, d.Url,
				utils.ColorDim, timeLeft, utils.ColorReset, lock)
		}
		fmt.Println()
	},
}

var previewDeleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a deployment",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		auth := webpreview.GetAuth()
		if auth == nil {
			fmt.Printf("\n  %sLogin required.%s Run %s`aizen preview login`%s first.\n\n",
				utils.ColorRed, utils.ColorReset, utils.ColorDim, utils.ColorReset)
			return
		}

		id := args[0]
		err := webpreview.DeleteDeploy(id)
		if err != nil {
			fmt.Printf("\n  %sFailed to delete deployment:%s %s\n\n", utils.ColorRed, utils.ColorReset, err.Error())
			return
		}
		fmt.Printf("\n  %sDeleted%s %s%s%s\n\n",
			utils.ColorDim, utils.ColorReset, utils.ColorBold, id, utils.ColorReset)
	},
}

var previewUpgradeCmd = &cobra.Command{
	Use:   "upgrade",
	Short: "Upgrade to Pro",
	Run: func(cmd *cobra.Command, args []string) {
		auth := webpreview.GetAuth()
		if auth == nil {
			fmt.Printf("\n  %sLogin required.%s Run %s`aizen preview login`%s first.\n\n",
				utils.ColorRed, utils.ColorReset, utils.ColorDim, utils.ColorReset)
			return
		}

		fmt.Printf("\n  %swebpreview%s %s— upgrade to Pro%s\n\n",
			utils.ColorBold, utils.ColorReset, utils.ColorDim, utils.ColorReset)
		fmt.Printf("  %sCreating checkout session...%s\n\n", utils.ColorDim, utils.ColorReset)

		res, err := webpreview.CreateCheckout()
		if err != nil {
			fmt.Printf("  %sFailed to create checkout session:%s %s\n\n", utils.ColorRed, utils.ColorReset, err.Error())
			return
		}

		fmt.Printf("  %sOpening checkout in your browser...%s\n", utils.ColorDim, utils.ColorReset)
		webpreview.OpenBrowser(res.Url)
		fmt.Printf("  %sIf it didn't open automatically, visit:%s\n\n", utils.ColorDim, utils.ColorReset)
		fmt.Printf("  %s%s%s\n\n", utils.ColorBold, res.Url, utils.ColorReset)
	},
}

func init() {
	previewCmd.Flags().String("dir", "", "Target output directory (skips build if provided)")
	previewCmd.Flags().Bool("no-build", false, "Skip building, upload output dir directly")
	previewCmd.Flags().String("pass", "", "Set a password, or omit value for a random one")
	previewCmd.Flags().String("ttl", "", "Time to live in hours (default 24)")

	previewCmd.AddCommand(previewLoginCmd)
	previewCmd.AddCommand(previewLogoutCmd)
	previewCmd.AddCommand(previewListCmd)
	previewCmd.AddCommand(previewDeleteCmd)
	previewCmd.AddCommand(previewUpgradeCmd)
	rootCmd.AddCommand(previewCmd)
}

func formatSize(bytes int) string {
	if bytes < 1024 {
		return fmt.Sprintf("%dB", bytes)
	}
	if bytes < 1024*1024 {
		return fmt.Sprintf("%.0fKB", float64(bytes)/1024)
	}
	return fmt.Sprintf("%.1fMB", float64(bytes)/1024/1024)
}

func runPreviewLink(cmd *cobra.Command, args []string) {
	cwd, _ := os.Getwd()
	auth := webpreview.GetAuth()

	fmt.Printf("\n  %swebpreview%s %s— share your work%s\n\n", utils.ColorBold, utils.ColorReset, utils.ColorDim, utils.ColorReset)

	if auth == nil {
		fmt.Printf("  %stip       run `aizen preview login` for longer links & higher limits%s\n\n", utils.ColorDim, utils.ColorReset)
	}

	preflight, err := webpreview.CheckPreflight()
	if err == nil && !preflight.Allowed {
		upgradeHint := ""
		if preflight.Tier == "anon" {
			upgradeHint = fmt.Sprintf("Run %s`aizen preview login`%s for up to 25/day.", utils.ColorDim, utils.ColorReset)
		} else if preflight.Tier == "auth" {
			upgradeHint = fmt.Sprintf("Run %s`aizen preview upgrade`%s for up to 200/day.", utils.ColorDim, utils.ColorReset)
		}
		fmt.Printf("\n  %sRate limit reached (%d/day).%s %s\n\n", utils.ColorRed, preflight.Limit, utils.ColorReset, upgradeHint)
		os.Exit(1)
	}

	dirFlag, _ := cmd.Flags().GetString("dir")
	noBuildFlag, _ := cmd.Flags().GetBool("no-build")

	var outputDir string

	if dirFlag != "" {
		outputDir = cwd + "/" + dirFlag
	} else {
		framework, err := webpreview.DetectFramework(cwd)
		if err != nil {
			fmt.Printf("  %sError:%s %s\n", utils.ColorRed, utils.ColorReset, err.Error())
			os.Exit(1)
		}
		fmt.Printf("  %sframework%s  %s\n", utils.ColorDim, utils.ColorReset, framework.Name)

		pm := webpreview.DetectPackageManager(cwd)

		if !noBuildFlag && framework.Name != "static" {
			var prepResult *webpreview.PrepareResult
			if framework.Name == "Next.js" {
				prepResult, _ = webpreview.PrepareNextStaticExport(cwd)
				if prepResult != nil {
					if prepResult.ConfigInjected {
						fmt.Printf("  %sconfig%s     injected output: \"export\"\n", utils.ColorDim, utils.ColorReset)
					}
					if len(prepResult.MetadataPatched) > 0 {
						fmt.Printf("  %sconfig%s     patched %s with force-static\n", utils.ColorDim, utils.ColorReset, strings.Join(prepResult.MetadataPatched, ", "))
					}
				}
			}

			fmt.Printf("  %sbuilding%s   %s run build\n\n", utils.ColorDim, utils.ColorReset, pm)

			buildErr := webpreview.RunBuild(pm, cwd)
			if prepResult != nil {
				webpreview.RestoreAll(prepResult.Backups)
			}
			if buildErr != nil {
				os.Exit(1)
			}
			fmt.Println()
		}
		outputDir = cwd + "/" + framework.OutputDir
	}

	fmt.Printf("  %soutput%s     Targeting %s\n", utils.ColorDim, utils.ColorReset, outputDir)

	collectResult, err := webpreview.CollectFiles(outputDir)
	if err != nil {
		fmt.Printf("  %sError:%s %s\n", utils.ColorRed, utils.ColorReset, err.Error())
		os.Exit(1)
	}

	fileCount := len(collectResult.Files)
	fmt.Printf("  %sfiles%s      %d files %s(%s)%s\n", utils.ColorDim, utils.ColorReset, fileCount, utils.ColorDim, formatSize(collectResult.TotalSize), utils.ColorReset)

	passFlag, _ := cmd.Flags().GetString("pass")
	var password string
	if cmd.Flags().Changed("pass") {
		if passFlag != "" {
			password = passFlag
		} else {
			password = uuid.New().String()[:8]
		}
	}

	ttlVal := webpreview.DEFAULT_TTL
	ttlFlag, _ := cmd.Flags().GetString("ttl")
	if ttlFlag != "" {
		if val, err := strconv.Atoi(ttlFlag); err == nil {
			ttlVal = val
		}
	}
	if ttlVal < 1 {
		ttlVal = 1
	}
	if ttlVal > 168 {
		ttlVal = 168
	}

	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	frameIdx := 0

	doneCh := make(chan bool)
	go func() {
		for {
			select {
			case <-doneCh:
				return
			default:
				fmt.Printf("\r  %suploading%s  %s %s%s%s", utils.ColorDim, utils.ColorReset, frames[frameIdx%len(frames)], utils.ColorDim, formatSize(collectResult.TotalSize), utils.ColorReset)
				frameIdx++
				time.Sleep(80 * time.Millisecond)
			}
		}
	}()

	payload := webpreview.UploadPayload{
		Files:    collectResult.Files,
		Ttl:      ttlVal,
		Password: password,
	}

	result, err := webpreview.UploadPayloadData(payload)
	
	doneCh <- true
	fmt.Print("\r" + strings.Repeat(" ", 60) + "\r")

	if err != nil {
		fmt.Printf("\n  %sUpload failed:%s %s\n\n", utils.ColorRed, utils.ColorReset, err.Error())
		os.Exit(1)
	}

	// Wait, is copyToClipboard available? It's not in utils right now. 
	// I'll skip clipboard or mock it.
	fmt.Printf("\n  %s%s%s%s\n", utils.ColorGreen, utils.ColorBold, result.Url, utils.ColorReset)
	
	if password != "" {
		fmt.Printf("  %spassword%s   %s%s%s\n", utils.ColorDim, utils.ColorReset, utils.ColorBold, password, utils.ColorReset)
	}

	parsedExpires, _ := time.Parse(time.RFC3339, result.Expires)
	fmt.Printf("  %sexpires %s%s\n\n", utils.ColorDim, parsedExpires.Local().Format("1/2/2006, 3:04:05 PM"), utils.ColorReset)
}
