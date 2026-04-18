package main

import (
	"aizen/cmd"
	"aizen/internal/db"
)


func main(){
	database:=db.InitDB()
	cmd.SetDB(database)
	cmd.Execute()
}