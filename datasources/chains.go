package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/sirupsen/logrus"
)

type TrafikKind struct {
	ID uint8 `gorm:"primaryKey"`
	Name string `gorm:"index:idx_name,unique"`
}

func setDefaults() {
	inp := TrafikKind{ID: 1, Name: "INPUT"}
	fwd := TrafikKind{ID: 2, Name: "FORWARD"}
	out := TrafikKind{ID: 3, Name: "OUTPUT"}
	chains := []TrafikKind{inp, fwd, out}
	databases.PGDB.Debug().Create(&chains)
}

func init() {

	err := databases.PGDB.AutoMigrate(&TrafikKind{})
	if err != nil {
		logrus.Fatal("Could not migrate Chain model")
		panic(err)
	}
	setDefaults()
}
