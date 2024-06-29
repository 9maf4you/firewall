package datasources

import (
	"github.com/9maf4you/firewall/databases"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Resources struct {
	gorm.Model `json:"-"`
	Name     string  `gorm:"unique"`
	Group    Groups  `gorm:"foreignkey:GroupID" json:"-"`
	GroupID  int     `gorm:"index; default:NULL" json:"-"`
	Tags     []Tags  `gorm:"many2many:res2tags;" json:"-"`
	NamespaceID  int `gorm:"unique;default:1"`
	Namespace Namespace
}

func (r Resources) Create() (uint, error) {
	result := databases.PGDB.Create(&r)
	return r.ID, result.Error
}

// Delete deletes resource from database by name
func (r Resources) Delete() error {
	result := databases.PGDB.Delete(&r)
	return result.Error
}

// Read returns resource by name
func (r *Resources) Read() (*Resources, error) {
	result := databases.PGDB.Debug().Find(&r, "name = ?", r.Name)
	if result.RowsAffected == 0 {
		logrus.Warn("Resources not found")
		return &Resources{}, gorm.ErrRecordNotFound
	}
	return r, result.Error
}

// ResourcesList returns all resources that exists in database
func ResourcesList() ([]Resources, error) {
	var resources []Resources
	result := databases.PGDB.Find(&resources)
	return resources, result.Error
}

// Add adds resource to group
func (r *Resources) Add(name string) error {
	g := Groups{Name: name}
	grperr := databases.PGDB.First(&g, "name = ?", g.Name)
	if grperr.Error != nil {
		logrus.Error("Method Add for Resources error: ", grperr.Error)
		return grperr.Error
	}

	err := databases.PGDB.Debug().Model(&r).Where("name = ?", r.Name).Association("Group").Append(&g)
	if err != nil {
		logrus.Error("Method Add for Resources error: ", err.Error)
		return err
	}
	return nil
}

// AddResources2Group adds batch of resources to group
func AddResources2Group(group string, resources []string) error {
	var g Groups
	var r Resources
	grpErr := databases.PGDB.Find(&g, "name = ?", group)
	if grpErr.Error != nil {
		logrus.Error("Method AddResources2Group for Resources error: ", grpErr.Error)
		return grpErr.Error
	}

	err := databases.PGDB.Model(&r).Where("name IN ?", resources).Association("Group").Append(&g)
	if err != nil {
		logrus.Error("Method AddResources2Group for Resources error: ", err.Error)
		return err
	}
	logrus.Infof("Resources %s added to group %s", resources, group)
	return nil
}


func FindResourcesByNames(resources []Resources) ([]Resources, error) {
	var r []Resources
	err := databases.PGDB.Find(&r, "name IN ?", getNamesFromResources(resources))
	if err.Error != nil {
		logrus.Error("Method FindResourcesByNames for Resources error: ", err.Error)
		return r, err.Error
	}
	return r, nil
}
func init() {
	err := databases.PGDB.AutoMigrate(&Resources{})
		if err != nil {
		logrus.Fatal("Resources AutoMigrate error")
		panic(err)
	}
}
