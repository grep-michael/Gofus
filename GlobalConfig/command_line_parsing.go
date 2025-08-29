package globalconfig

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func InitGobalConfig() {
	config := GetGlobalState()
	// Bind flags to struct fields
	config.BindFlags()

	// Handle action
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: No action specified\n")
		flag.Usage()
		os.Exit(1)
	}

	config.Action = os.Args[1]
	flag.CommandLine.Parse(os.Args[2:])

	// Validate configuration
	if err := config.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		os.Exit(1)
	}

	// Use the config
	if config.Verbose {
		log.Printf("Configuration: %+v\n", config)
		fmt.Println("Running in verbose mode")

	}

}
