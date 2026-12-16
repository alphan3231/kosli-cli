package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

func readPrivateConfig(path string) error {
	home := filepath.Dir(path)
	configFileName := filepath.Base(path)
	permissions := os.FileMode(0600)

	if _, err := os.Stat(path); os.IsNotExist(err) {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, permissions)
		if err != nil {
			return fmt.Errorf("setting default config failed. Error creating file: %s", err)
		}
		if err := file.Close(); err != nil {
			logger.Warn("failed to close config file %s: %v", path, err)
		}
		logger.Debug("default config file created successfully with permissions: %s", permissions)
	} else if err != nil {
		return fmt.Errorf("setting default config failed. Error checking file status: %s", err)
	}

	// A file made by hand or by another tool keeps the mode it was made with,
	// and viper writes into it without changing that mode.
	if err := os.Chmod(path, permissions); err != nil {
		return fmt.Errorf("setting default config failed. Error setting file permissions: %s", err)
	}

	viper.SetConfigName(configFileName)
	viper.AddConfigPath(home)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("setting default config failed. Error reading config file: %s", err)
	}

	return nil
}
