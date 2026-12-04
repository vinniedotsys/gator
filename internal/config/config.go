package config

import (
	"encoding/json"
	"os"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func getConfigFilePath() (string, error) {
	file_path, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	file_path += "/" + configFileName

	return file_path, err
}

func write(cfg Config) error {
	data, err := json.Marshal(cfg)	
	if err != nil {
		return err
	}

	file, err := getConfigFilePath()
	if err != nil {
		return err
	}

	if err := os.WriteFile(file, data, 0644); err != nil {
		return err
	} 

	return nil
}


func Read() (Config, error) {
	var result Config
	file, err := getConfigFilePath()
	if err != nil {
		return result, err
	}

	data, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(data, &result)
	}

	return result, err
}

func (cfg *Config) SetUser(name string) error{
	cfg.CurrentUserName = name
	err := write(*cfg)
	return err

}
