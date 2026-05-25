package cmd

import (
	"aizen/internal/config"
	"aizen/internal/utils"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var journalCmd=&cobra.Command{
	Use: "journal",
	Short: "Write todays journal",
	Run: func(cmd *cobra.Command, args []string) {
		basePath := config.App.VaultPath
		if basePath == "" {
			basePath = "/home/kai/Documents/notes/dystopia"
		}

		if err:=os.MkdirAll(basePath,os.ModePerm);err!=nil{
			fmt.Println("Failed to create directory")
			return
		}	

		filename:=utils.Today()+".md"
		filepath:=filepath.Join(basePath,filename)

		file,err:=os.OpenFile(filepath,os.O_APPEND|os.O_CREATE|os.O_WRONLY,0644)
		if err!=nil{
			fmt.Println("failed to open journal file")
		}
		defer file.Close()

		entry := fmt.Sprintf("\n## %s\n\n", utils.Now())

		if _, err := file.WriteString(entry); err != nil {
			fmt.Println("Failed to write journal")
			return
		}

		fmt.Println("Journal updated:", filepath)

	},
}

func init(){
	rootCmd.AddCommand(journalCmd)
}