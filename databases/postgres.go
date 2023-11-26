package databases

import (
	"fmt"
	"github.com/9maf4you/firewall/settings"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	PGDB *gorm.DB
)

// https://github.com/jackc/pgx
func init() {
	Dsn := fmt.Sprintf("host=localhost user=%s password=%s port=5432 sslmode=disable",
		settings.DBConf.YafDbUser,
		settings.DBConf.YafDbPassword)
	logrus.Warn("DNS IS ", Dsn)
	db, err := gorm.Open(postgres.Open(Dsn), &gorm.Config{})
	if err != nil {
		logrus.Fatal("Connection to database failed")
	} else {
		PGDB = db
	}

}
