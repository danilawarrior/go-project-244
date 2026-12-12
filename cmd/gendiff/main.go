package main

import (
	"context"
	"log"
	"os"

	"github.com/urfave/cli/v3"
)

func main() {
	cmd := cli.Command{Name: "gendiff",
		Usage: "Compares two configuration files and shows a difference."}

	err := cmd.Run(context.Background(), os.Args)

	if err != nil {
		log.Fatal(err)
	}
}
