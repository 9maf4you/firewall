package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"gorm.io/gorm"
)

type Netresources struct {
	gorm.Model `json:"-"`
	Name       string    `gorm:"unique;type:inet;not null" json:"name"`
	Netgroup   Netgroups `gorm:"foreignkey:NetgroupID" json:"-"`
	NetgroupID int       `gorm:"index;default:NULL" json:"-"`
	RulesSrc   []Rules   `gorm:"many2many:netres2src;" json:"-"`
	RulesDst   []Rules   `gorm:"many2many:netres2dst;" json:"-"`
}

func (n *Netresources) Create() (uint, error) {
	result := databases.PGDB.Create(&n)
	return n.ID, result.Error
}

func (n *Netresources) Delete() error {
	result := databases.PGDB.Delete(&n)
	return result.Error
}

// Read searches for a record by ID
func (n *Netresources) Read() (*Netresources, error) {
	result := databases.PGDB.Find(&n)
	if result.RowsAffected == 0 {
		return &Netresources{}, gorm.ErrRecordNotFound
	}
	return n, result.Error
}

func (n *Netresources) GetByName() (*Netresources, error) {
	result := databases.PGDB.Debug().Find(&n, "name = ?", n.Name)
	if result.RowsAffected == 0 {
		return &Netresources{}, gorm.ErrRecordNotFound
	}
	return n, result.Error
}

func NetresourcesList() ([]Netresources, error) {
	var netresources []Netresources
	result := databases.PGDB.Find(&netresources)
	return netresources, result.Error
}
func init() {
	databases.PGDB.AutoMigrate(&Netresources{})
}
