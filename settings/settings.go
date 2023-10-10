package settings

import (
	"os"

	"github.com/sirupsen/logrus"
)

var (
	YAF_JWT_SECRET string
)

func GetJWTSecret() {
	YAF_JWT_SECRET = os.Getenv("YAF_JWT_SECRET")
	if YAF_JWT_SECRET == "" {
		logrus.Fatal("Secret for jwt is not found. Set up YAF_JWT_SECRET")
	}
}

func GetDbPassword() {
	YAF_JWT_SECRET = os.Getenv("YAF_DB_PASSWORD")
	if YAF_JWT_SECRET == "" {
		logrus.Fatal("YAF_DB_PASSWORD is not set")
	}
}

func GetDbUser() {
	YAF_JWT_SECRET = os.Getenv("YAF_DB_USER")
	if YAF_JWT_SECRET == "" {
		logrus.Fatal("YAF_DB_USER is not set")
	}
}
