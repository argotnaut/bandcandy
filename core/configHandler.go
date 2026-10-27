package core

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"

	"bandcandy/bandcandy/core/types"
)

const (
	AUTH_PATH = "auth.json"
)

// Manages the settings and config files
type ConfigHandler struct {
	AuthInfo      types.AuthInfo
	authInfoViper *viper.Viper
}

func GetRootPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("error getting home directory: %v", err)
	}
	return filepath.Join(homeDir, fmt.Sprintf(".%s", APP)), nil
}

/*### Initialize the viper managers ###*/

func authInfoViper() *viper.Viper {
	authInfo := viper.New()
	rootPath, _ := GetRootPath()
	authInfoPath := filepath.Join(rootPath, AUTH_PATH)

	authInfo.SetConfigFile(authInfoPath)
	authInfo.SetDefault("authInfo", types.InitialAuthInfo())

	return authInfo
}

/*### Read config files into corresponding data structures ###*/

func (h *ConfigHandler) readAuthInfo() error {
	config := authInfoViper()
	h.authInfoViper = config
	rootPath, _ := GetRootPath()
	authInfoPath := filepath.Join(rootPath, AUTH_PATH)

	if err := config.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			viper.WriteConfigAs(authInfoPath)
			return fmt.Errorf("error reading config file: %v", err)
		} else {
			config.WriteConfigAs(authInfoPath)
		}
	}

	if err := config.UnmarshalKey("authInfo", &h.AuthInfo); err != nil {
		return fmt.Errorf("error reading config: %v", err)
	}

	return nil
}

func (h *ConfigHandler) ReadConfigFiles() error {
	err := h.readAuthInfo()
	if err != nil {
		return err
	}

	return nil
}

/*### Write data structures to their corresponding files ###*/

func (h *ConfigHandler) WriteAuthInfo() error {
	h.authInfoViper.Set("authInfo", h.AuthInfo)

	return h.authInfoViper.WriteConfig()
}
