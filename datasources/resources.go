package datasources

import (
	"gorm.io/gorm"
)

type YafResource struct {
	gorm.Model
	Type       uint   //ip network vlan fqdn
	Name       string `gorm:"index:idx_name,unique"`
	YafGroupID uint
}

func (r YafResource) Contained(entity string) ([]string, error) {
	return nil, nil
}

func (r YafResource) Contains(entity string) ([]string, error) {
	return nil, nil
}

func (r YafResource) IsHoster(entity string) (bool, error) {
	return true, nil
}
