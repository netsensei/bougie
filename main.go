package main

import (
	"flag"
	"fmt"
	"net/url"
	"os"

	"github.com/netsensei/bougie/config"
	"github.com/netsensei/bougie/tui"
)

func main() {
	filePath := flag.String("file", "", "path to a file to be opened in bougie")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [URI | --file path]\n", os.Args[0])
		flag.PrintDefaults()
	}

	flag.Parse()

	target, err := startupTarget(*filePath, flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		flag.Usage()
		os.Exit(2)
	}

	if err := config.Init(); err != nil {
		fmt.Println("Error: error during startup:", err)
		os.Exit(1)
	}

	if err := tui.Start(target); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}

func startupTarget(filePath string, args []string) (string, error) {
	if len(args) == 0 {
		return filePath, nil
	}
	if len(args) > 1 {
		return "", fmt.Errorf("expected at most one URI")
	}
	if filePath != "" {
		return "", fmt.Errorf("cannot combine a URI with --file")
	}
	u, err := url.Parse(args[0])
	if err != nil || u.Hostname() == "" || (u.Scheme != "gemini" && u.Scheme != "gopher") {
		return "", fmt.Errorf("expected a gemini:// or gopher:// URI with a host")
	}
	return args[0], nil
}
