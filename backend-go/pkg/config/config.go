package config

import (
	"fmt"
	"strings"

	"incident-commander/pkg/constants"

	"github.com/spf13/viper"
)

type Config struct {
	ServerPort  string
	ServerHost  string
	Environment string

	DatabaseHost     string
	DatabasePort     string
	DatabaseUser     string
	DatabasePassword string
	DatabaseName     string
	DatabaseSSLMode  string

	JWTSecret string
	AESKey    string

	BasicAuthUser string
	BasicAuthPass string
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("../config")

	viper.ReadInConfig()

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	viper.BindEnv("database.host", "DB_HOST")
	viper.BindEnv("database.port", "DB_PORT")
	viper.BindEnv("database.user", "DB_USER")
	viper.BindEnv("database.password", "DB_PASSWORD")
	viper.BindEnv("database.name", "DB_NAME")
	viper.BindEnv("jwt.secret", "JWT_SECRET")
	viper.BindEnv("jwt.aes_key", "AES_KEY")
	viper.BindEnv("basic_auth.user", "BASIC_AUTH_USER")
	viper.BindEnv("basic_auth.password", "BASIC_AUTH_PASSWORD")

	config := &Config{
		ServerPort:  getString("server.port", constants.DefaultPort),
		ServerHost:  getString("server.host", constants.DefaultHost),
		Environment: getString("server.environment", constants.DefaultEnvironment),

		DatabaseHost:     getString("database.host", constants.DefaultDBHost),
		DatabasePort:     getString("database.port", constants.DefaultDBPort),
		DatabaseUser:     getString("database.user", constants.DefaultDBUser),
		DatabasePassword: getString("database.password", constants.DefaultDBPassword),
		DatabaseName:     getString("database.name", constants.DefaultDBName),
		DatabaseSSLMode:  getString("database.sslmode", constants.DefaultSSLMode),

		JWTSecret: getString("jwt.secret", ""),
		AESKey:    getString("jwt.aes_key", ""),

		BasicAuthUser: getString("basic_auth.user", ""),
		BasicAuthPass: getString("basic_auth.password", ""),
	}

	if err := config.validate(); err != nil {
		return nil, err
	}

	return config, nil
}

func (c *Config) validate() error {
	if c.Environment == "" {
		return fmt.Errorf("environment não pode estar vazio")
	}

	if c.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET é obrigatório")
	}

	if len(c.JWTSecret) < constants.MinJWTSecretLength {
		return fmt.Errorf("JWT_SECRET deve ter pelo menos %d caracteres", constants.MinJWTSecretLength)
	}

	if c.AESKey == "" {
		return fmt.Errorf("AES_KEY é obrigatório")
	}

	if len(c.AESKey) < constants.MinAESKeyLength {
		return fmt.Errorf("AES_KEY deve ter pelo menos %d caracteres", constants.MinAESKeyLength)
	}

	return nil
}

func getString(key, defaultValue string) string {
	if viper.IsSet(key) {
		return viper.GetString(key)
	}
	return defaultValue
}

func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}

func GetConfigFile() string {
	return viper.ConfigFileUsed()
}
