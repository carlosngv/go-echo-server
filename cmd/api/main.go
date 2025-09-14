package main

import (
	"fmt"
	"os"
	"github.com/carlosngv/go-echo-server/cmd/api/cli"
)

func main() {
   if err := cli.Execute(); err != nil {
      _, _ = fmt.Fprintf(os.Stderr, "Some error occurred during execute app. Error: %v\n", err)

      os.Exit(2)
   }
}