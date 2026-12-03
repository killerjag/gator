package config

import (
	"encoding/json"
	"os"
)

const configFileName = "/.gatorconfig.json"

type Config struct {
	Db_url           string `json:"db_url"`
	Current_username string `json:"current_username"`
}

func Read() Config {
	data, err := os.ReadFile(getFilePath())
	if err != nil {
		return Config{}
	}
	var result Config
	if err := json.Unmarshal(data, &result); err != nil {
		return Config{}
	}

	return result
}

func (c *Config) SetUser(username string) {
	c.Current_username = username
	data, err := json.Marshal(c)
	if err != nil {
		return
	}
	os.WriteFile(getFilePath(), data, 0666)
}

func getFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home + configFileName
}
