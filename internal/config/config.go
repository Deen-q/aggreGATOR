package config

import (
	"encoding/json"
	"fmt"
	"os"
)

/* Objective: in main.go ->
- read file
- set user AND save
- read file again, and print
*/

type Config struct {
	// dbURL           string
	// currentUserName string
	DB_URL          string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"` // starts off as empty
}

var configLocation string

// var config Config

// prev only returned Config, making life much harder
func Read() (Config, error) {
	// reads JSON at ~/.gatorconfig.json, then decode into Config struct

	var config Config // so Read starts with fresh struct
	homeLocation, err := os.UserHomeDir()
	if err != nil {
		return Config{}, err
	}
	configLocation = fmt.Sprintf("%s/.gatorconfig.json", homeLocation)

	configContents, err := os.ReadFile(configLocation)
	if err != nil {
		return Config{}, err
	}

	// errr := json.Unmarshal(configContents, &config)
	err = json.Unmarshal(configContents, &config)
	if err != nil {
		return Config{}, err
	}
	return config, nil
}

func (cfg *Config) SetUser(nameToSet string) error {
	cfg.CurrentUserName = nameToSet
	configBytes, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	homeLocation, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	configLocation = fmt.Sprintf("%s/.gatorconfig.json", homeLocation)
	return os.WriteFile(configLocation, configBytes, 0600)
}

// could make a getConfigFilePath() and configFileName
