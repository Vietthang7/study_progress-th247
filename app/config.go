package app

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

const (
	envFile = ".env"
)

type (
	AppConfig struct {
		Logging LoggingConfig `yaml:"logging"`
	}
)

var (
	Logging *LoggingConfig
)

func Setup() {
	err := godotenv.Load(envFile)
	if err != nil {
		logrus.Debug(err)
	}
	var Http = &AppConfig{}
	Http.Logging.Setup()
	Logging = &Http.Logging
}

func Config(key string) string {
	value := os.Getenv(key)
	return value
}
