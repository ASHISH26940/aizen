package scanner

import (
	"os"
	"path/filepath"
)


func Scan(root string)([]string,error){
	var files []string

	err:=filepath.Walk(root,func(path string, info os.FileInfo, err error) error {
		if err!=nil{
			return nil
		}

		if info.IsDir(){
			if info.Name()[0]=='.'{
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) == ".go"{
			files=append(files, path)
		}
		return nil
	})
	return files,err



}