package main

import (
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/goccy/go-yaml"
)

func loadEnvStr(key string, result *string) {
	s, ok := os.LookupEnv(key)
	if !ok {
		return
	}

	*result = s
}

func loadEnvInt(key string, result *int) {
	s, ok := os.LookupEnv(key)
	if !ok {
		return
	}

	n, err := strconv.Atoi(s)
	if err != nil {
		return
	}

	*result = n
}

type appConfig struct {
	Name         string `yaml:"name" json:"name"`
	Mode         string `yaml:"mode" json:"mode"`
	Port         int    `yaml:"port" json:"port"`
	LogDir       string `yaml:"log_dir" json:"log_dir"`
	LogLevel     string `yaml:"log_level" json:"log_level"`
	DocsUser     string `yaml:"docs_user" json:"docs_user"`
	DocsPassword string `yaml:"docs_password" json:"docs_password"`
}

func (a appConfig) Addr() string {
	return fmt.Sprintf(":%d", a.Port)
}

func defaultAppConfig() appConfig {
	return appConfig{
		Name:         "promo-engine",
		Mode:         "production",
		Port:         8080,
		LogDir:       "data/logs/",
		LogLevel:     "info",
		DocsUser:     "admin",
		DocsPassword: "admin",
	}
}

func (a *appConfig) loadFromEnv() {
	loadEnvStr("APP_NAME", &a.Name)
	loadEnvStr("APP_MODE", &a.Mode)
	loadEnvInt("APP_PORT", &a.Port)
	loadEnvStr("LOG_DIR", &a.LogDir)
	loadEnvStr("LOG_LEVEL", &a.LogLevel)
	loadEnvStr("DOCS_USER", &a.DocsUser)
	loadEnvStr("DOCS_PASSWORD", &a.DocsPassword)
}

type pgConfig struct {
	Host           string `yaml:"host" json:"host"`
	Port           int    `yaml:"port" json:"port"`
	Username       string `yaml:"username" json:"username"`
	Password       string `yaml:"password" json:"password"`
	DBName         string `yaml:"db_name" json:"db_name"`
	SSLMode        string `yaml:"ssl_mode" json:"ssl_mode"`
	ConnMin        int    `yaml:"conn_min" json:"conn_min"`
	ConnMax        int    `yaml:"conn_max" json:"conn_max"`
	ConnLifetime   int    `yaml:"conn_lifetime" json:"conn_lifetime"`
	MigratePath    string `yaml:"migrate_path" json:"migrate_path"`
	MigrateVersion int    `yaml:"migrate_version" json:"migrate_version"`
	MigrateMode    string `yaml:"migrate_mode" json:"migrate_mode"`
}

func (p pgConfig) ConnStr() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		p.Host, p.Port, p.Username, p.Password, p.DBName, p.SSLMode)
}

func defaultPgConfig() pgConfig {
	return pgConfig{
		Host:         "localhost",
		Port:         5432,
		Username:     "",
		Password:     "",
		DBName:       "",
		SSLMode:      "disable",
		ConnMin:      0,
		ConnMax:      0,
		ConnLifetime: 0,
		MigrateMode:  "up",
	}
}

func (p *pgConfig) loadFromEnv() {
	loadEnvStr("POSTGRES_HOST", &p.Host)
	loadEnvInt("POSTGRES_PORT", &p.Port)
	loadEnvStr("POSTGRES_USER", &p.Username)
	loadEnvStr("POSTGRES_PASSWORD", &p.Password)
	loadEnvStr("POSTGRES_DBNAME", &p.DBName)
	loadEnvStr("POSTGRES_SSL_MODE", &p.SSLMode)
	loadEnvInt("POSTGRES_CONN_MIN", &p.ConnMin)
	loadEnvInt("POSTGRES_CONN_MAX", &p.ConnMax)
	loadEnvInt("POSTGRES_CONN_LIFETIME", &p.ConnLifetime)
	loadEnvStr("POSTGRES_MIGRATE_PATH", &p.MigratePath)
	loadEnvInt("POSTGRES_MIGRATE_VERSION", &p.MigrateVersion)
	loadEnvStr("POSTGRES_MIGRATE_MODE", &p.MigrateMode)
}

type config struct {
	App appConfig `yaml:"app" json:"app"`
	DB  pgConfig  `yaml:"db" json:"db"`
}

func (c *config) loadFromEnv() {
	c.App.loadFromEnv()
	c.DB.loadFromEnv()
}

func defaultConfig() config {
	return config{
		App: defaultAppConfig(),
		DB:  defaultPgConfig(),
	}
}

func loadConfigFromReader(r io.Reader, c *config) error {
	return yaml.NewDecoder(r).Decode(c)
}

func loadConfigFromFile(fn string, c *config) error {
	_, err := os.Stat(fn)
	if err != nil {
		return err
	}

	f, err := os.Open(fn)
	if err != nil {
		return err
	}
	defer f.Close()

	return loadConfigFromReader(f, c)
}

func loadConfig(fn string) config {
	cfg := defaultConfig()
	cfg.loadFromEnv()
	loadConfigFromFile(fn, &cfg)

	return cfg
}
