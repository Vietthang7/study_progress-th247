package app

import "os"

func Config(key string) string {
	value := os.Getenv(key)
	return value
}
