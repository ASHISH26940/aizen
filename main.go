package main

import (
	"aizen/cmd"
	"aizen/internal/config"
	"aizen/internal/db"
)


func main(){
	config.Load()
	database:=db.InitDB(config.App.DBPath)
	cmd.SetDB(database)
	cmd.Execute()
}