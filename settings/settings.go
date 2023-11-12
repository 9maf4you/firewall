package settings

import (
	"os"

	"github.com/sirupsen/logrus"
)

var (
	DBConf Db
)

type Config struct {
	YafJwtSecret string
}

type Db struct {
	YafDbPassword string
	YafDbUser     string
	YafDbPort     string
	YafDbHost     string
}

func (c *Config) GetJWTSecret() {
	c.YafJwtSecret = os.Getenv("YafJwtSecret")
	if c.YafJwtSecret == "" {
		logrus.Error("Secret for jwt is not found. Set up YafJwtSecret")
	}
}

func (c *Db) getDbPassword() {
	c.YafDbPassword = os.Getenv("YAF_DB_PASSWORD")
	if c.YafDbPassword == "" {
		logrus.Warn("YAF_DB_PASSWORD is not set")
		logrus.Warn("Going to default")
		c.YafDbPassword = "12345"
	}
}

func (c *Db) getDbUser() {
	c.YafDbUser = os.Getenv("YAF_DB_USER")
	if c.YafDbUser == "" {
		logrus.Warn("YAF_DB_USER is not set")
		logrus.Warn("Going to default")
		c.YafDbUser = "postgres"
	}
}

func init() {
	c := Config{}
	c.GetJWTSecret()
	db := Db{}
	db.getDbPassword()
	db.getDbUser()
	DBConf = db
}
