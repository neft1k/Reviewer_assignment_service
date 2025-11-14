package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/pflag"
)

func GetPort() (string, error) {
	_ = godotenv.Load()

	defaultPort := os.Getenv("PORT")
	port := pflag.StringP("port", "p", defaultPort, "server port")
	pflag.Parse()

	if *port == "" {
		return "", fmt.Errorf("PORT is not defined")
	}

	return *port, nil
}
