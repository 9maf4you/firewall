package settings

import (
	"os"

	"github.com/sirupsen/logrus"
)

type YafConfig struct {
	YafJwtSecret string
	YafBindPort  string
}

func (c *YafConfig) GetJWTSecret() {
	c.YafJwtSecret = os.Getenv("YafJwtSecret")
	if c.YafJwtSecret == "" {
		logrus.Error("Secret for jwt is not found. Set up YafJwtSecret")
	}
}

func (c *YafConfig) GetBindPort() {
	port := os.Getenv("YAF_APP_BIND_PORT")
	if c.YafBindPort == "" {
		logrus.Warn("YAF_APP_BIND_PORT is not set")
		c.YafBindPort = ":8080"
	} else {
		c.YafBindPort = ":" + port
	}
	logrus.Info("Bind port is ", c.YafBindPort)
}

// Database config
type DbConfig struct {
	Password  string
	User      string
	Port      string
	YafDbHost string
}

func (c *DbConfig) getDbPassword() {
	c.Password = os.Getenv("YAF_DB_PASSWORD")
	if c.Password == "" {
		logrus.Warn("YAF_DB_PASSWORD is not set")
		logrus.Warn("Going to default")
		c.Password = "postgres"
	}
}

func (c *DbConfig) getDbUser() {
	defaultUser := "postgres"
	c.User = os.Getenv("YAF_DB_USER")
	if c.User == "" {
		logrus.Warn("YAF_DB_USER is not set")
		logrus.Warn("Going to default: %s", defaultUser)
		c.User = defaultUser
	}
}

func (c *DbConfig) getDbPort() {
	defaultPort := "7654"
	c.Port = os.Getenv("YAF_DB_PORT")
	if c.Port == "" {
		logrus.Warn("YAF_DB_PORT is not set")
		logrus.Warn("Going to default: %s", defaultPort)
		c.Port = defaultPort
	}
}

func (c *DbConfig) getDbHost() {
	defaultHost := "localhost"
	c.YafDbHost = os.Getenv("YAF_DB_HOST")
	if c.YafDbHost == "" {
		logrus.Warn("YAF_DB_HOST is not set")
		logrus.Warn("Going to default: %s", defaultHost)
		c.YafDbHost = defaultHost
	}
}

func (c *DbConfig) New() {
	c.getDbHost()
	c.getDbPassword()
	c.getDbUser()
	c.getDbPort()
}
