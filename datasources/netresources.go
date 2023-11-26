package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/9maf4you/firewall/firewall"
	"gorm.io/gorm"
)

type Netresources struct {
	gorm.Model
	Name       string           `gorm:"unique;type:inet;not null" json:"name"`
	Netgroup   Netgroups        `gorm:"foreignkey:NetgroupID"`
	NetgroupID int              `gorm:"index;default:NULL"`
	RulesSrc   []firewall.Rules `gorm:"many2many:netres2src;"`
	RulesDst   []firewall.Rules `gorm:"many2many:netres2dst;"`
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
