package main

import (
	"fmt"
	"os"

	"github.com/mclow75/go-getsize-cli/cmd"
	"github.com/mclow75/go-getsize-cli/internal/i18n"
)

func main() {
	fmt.Fprintln(os.Stdout, "Get Files and folder size from CLI")
	i18n.Init("")
	cmd.Execute()
}
