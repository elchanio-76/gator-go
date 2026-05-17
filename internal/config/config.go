package config

import (
	"log"
	"os"
	"encoding/json"
)

type Config struct {
	DBURL string			`json:"db_url"`
	CurrentUserName string	`json:"current_user_name"`
}
const configFileName = ".gatorconfig.json"

func Read() Config {
	userHome, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	filepath := userHome + "/" + configFileName
	cfgFile, err := os.Open(filepath)
	if err != nil {
		log.Fatal(err)
	}
	defer cfgFile.Close()

	var cfg Config
	decoder := json.NewDecoder(cfgFile)
	err = decoder.Decode(&cfg)
	if err != nil {
		log.Fatal(err)
	}
	return cfg
}

func (c *Config) SetUser(currentUserName string) {
	c.CurrentUserName = currentUserName
	// Write to JSON file
	userHome, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	filepath := userHome + "/" + configFileName
	cfgFile, err := os.Create(filepath)
	if err != nil {
		log.Fatal(err)
	}
	defer cfgFile.Close()
	
	encoder := json.NewEncoder(cfgFile)
	err = encoder.Encode(c)
	if err != nil {
		log.Fatal(err)
	}

}