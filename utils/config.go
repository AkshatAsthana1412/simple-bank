package utils

import (
	"errors"

	"github.com/spf13/viper"
)

type Config struct {
	DB_URL         string `mapstructure:"DB_URL"`
	DRIVER         string `mapstructure:"DRIVER"`
	SERVER_ADDRESS string `mapstructure:"SERVER_ADDRESS"`
}

func LoadConfig(path string) (config Config, err error) {
	// add config path, name and type
	viper.AddConfigPath(path)
	viper.SetConfigName("app")
	viper.SetConfigType("env")

	// override config file variables with those provided on terminal
	viper.AutomaticEnv()

	// load config
	if err = viper.ReadInConfig(); err != nil {
		return
	}

	if err = viper.Unmarshal(&config); err != nil {
		return
	}
	return
}

func (c *Config) Validate() error {
	if c.DB_URL == "" || c.DRIVER == "" || c.SERVER_ADDRESS == "" {
		return errors.New("invalid config, cannot accept null values for required configs")
	}
	return nil
}
