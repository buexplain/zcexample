package main

import (
	"context"
	"log"
	"os"

	"github.com/buexplain/zcexample/app/commands"
)

func main() {
	if err := commands.Cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
