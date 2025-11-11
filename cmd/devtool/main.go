package main

import (
	"fmt"
	"os"
	"time"

	"app/cmd/devtool/commands"
	"app/common"

	_ "github.com/joho/godotenv/autoload"
)

func init() {
	common.NewConfig()
}

func main() {
	time.Local = time.UTC

	if err := commands.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
