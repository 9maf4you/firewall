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
	var dbconfig settings.DbConfig
	dbconfig.New()
	Dsn := fmt.Sprintf("host=%s user=%s password=%s port=%s sslmode=disable",
		dbconfig.YafDbHost,
		dbconfig.User,
		dbconfig.Password,
		dbconfig.Port)
	logrus.Warn("DNS IS ", Dsn)
	db, err := gorm.Open(postgres.Open(Dsn), &gorm.Config{})
	if err != nil {
		logrus.Fatal("Connection to database failed")
	} else {
		PGDB = db
	}

}
