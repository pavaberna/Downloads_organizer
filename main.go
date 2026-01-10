package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// .jpg Pictures
// .png Pictures
// .jpeg Pictures
// .txt Documents
// .pfd Documents
// .docx Documents

var (
	homeDir    string
	sourceDir  string
	targetRoot string
)

func main() {

	var err error

	homeDir, err = os.UserHomeDir()
	if err != nil {
		fmt.Printf("Error retrieving main directory: %v\n", err)
		os.Exit(1)
	}

	sourceDir = filepath.Join(homeDir, "Downloads")
	
	targetRoot = homeDir

	fmt.Printf("Source Directory (Downloads): %s\n", sourceDir)
	
	mappings :=map[string]string {
		".jpg" : "Pictures",
		".png" : "Pictures",
		".jpeg": "Pictures",
		".txt" : "Documents",
		".pdf" : "Documents",
		".docx" :"Documents",
	}
	
	info, err := os.Stat(sourceDir)
	if err!=nil{
		fmt.Println(sourceDir, "does not exist.", err)
		os.Exit(1)
	}

	if !info.IsDir(){
		fmt.Println(sourceDir, "is not a directory,")
		os.Exit(1)
	}

	files, err := os.ReadDir(sourceDir)
	if err != nil{
		fmt.Println(sourceDir, "is not readable.", err)
		os.Exit(1)
	}

	for _, file := range files{
		if file.IsDir() {
			continue 
		}

		name := file.Name()
		extension := strings.ToLower(filepath.Ext(name))

		targetFolderName, ok := mappings[extension]

		if ok {
			targetPath := filepath.Join(targetRoot, targetFolderName)

			err := Move(filepath.Join(sourceDir, name), targetPath)
			if err != nil {
				fmt.Println("Moving not success.", err)
			}
		} else {
			fmt.Println("Ignoring", name)
		}
	}
}

func Move (sourcePath string, targetDirectory string) error {
	filename := filepath.Base(sourcePath)

	if _, err := os.Stat(targetDirectory); os.IsNotExist(err){
		fmt.Println("Creating directory:", targetDirectory)
		if err :=  os.Mkdir(targetDirectory, 0755); err != nil {
			return fmt.Errorf("Error creating directory: %s", err)
		}
	}
	
	targetPath := filepath.Join(targetDirectory, filename)

	fmt.Printf("Moving: %s -> %s\n", filename, targetDirectory)

	if err := os.Rename(sourcePath, targetPath); err != nil {
		if strings.Contains(err.Error(), "invalid cross-device link") {
			return fmt.Errorf("Moving was unsuccessful: %w", err)
		}
		return fmt.Errorf("Failure during move(%s): %w", filename, err)
	}

	fmt.Println("Move successfull.")
	return nil
}