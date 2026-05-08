package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func getConfigFilePath() (string, error) {
	home_dir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("Error getting file path: %v\n", err)
	}
	config_path := filepath.Join(home_dir, configFileName)

	return config_path, nil
}

func write(c Config) error {
	config_file_path, err := getConfigFilePath()
	if err != nil {
		return err
	}
	file, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("Error marshaling data: %v\n", err)
	}
	err = os.WriteFile(config_file_path, file, 0644)
	if err != nil {
		return fmt.Errorf("Error writing file: %v\n", err)
	}
	return nil
}

func Read() (Config, error) {
	config_path, err := getConfigFilePath()
	if err != nil {
		return Config{}, fmt.Errorf("Error getting config file path: %v\n", err)
	}

	file, err := os.Open(config_path)
	if err != nil {
		return Config{}, fmt.Errorf("Error opening gatorconfig file: %v\n", err)
	}
	defer file.Close()

	var c Config
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&c); err != nil {
		return Config{}, fmt.Errorf("Error decoding json: %v", err)
	}

	return c, nil
}

func (c *Config) SetUser(user string) error {
	c.CurrentUserName = user

	return write(*c)
}
