package config

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"strings"
)

const (
	BotAPIKey = iota
	KafkaBrokers
)

var conf *Config

type Config struct {
	BotAPIKey    string `yaml:"bot-api-key"`
	KafkaBrokers string `yaml:"kafka-brokers"`
}

func Init() error {
	ENV := os.Getenv("ENV")

	body, err := os.ReadFile(fmt.Sprintf("./configs/values_%s.yaml", strings.ToLower(ENV)))
	if err != nil {
		return err
	}

	err = yaml.Unmarshal(body, &conf)
	return err
}

func Get(key int) interface{} {
	switch key {
	case BotAPIKey:
		return conf.BotAPIKey
	case KafkaBrokers:
		return strings.Split(conf.KafkaBrokers, ",")
	default:
		panic(ErrConfigNotFoundByKey(key))
	}
}
