package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() (Config, error) {
	config := Config{}
	filePath, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}
	jsonBytes, err := os.ReadFile(filePath)
	if err != nil {
		return Config{}, err
	}

	err = json.Unmarshal(jsonBytes, &config)
	if err != nil {
		return Config{}, err
	}
	return config, nil
}

func (c *Config) SetUser(username string) error {
	c.CurrentUserName = username
	return write(*c)
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	fileDir := filepath.Join(homeDir, configFileName)
	return fileDir, nil
}

func write(cfg Config) error {
	marshalledStruct, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	filePath, err := getConfigFilePath()
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, marshalledStruct, 0600)
}
