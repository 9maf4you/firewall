package datasources

import "gorm.io/gorm"

type NetBoxGroup struct {
	gorm.Model
	Name     string
	Entities []NetBoxResource
}

func (g NetBoxGroup) Contains(entity string) ([]string, error) {
	return nil, nil
}

type NetBoxResource struct {
	gorm.Model
	Type  uint //ip network vlan fqdn
	Value string
}

func (r NetBoxResource) Contained(entity string) ([]string, error) {
	return nil, nil
}

func (r NetBoxResource) Contains(entity string) ([]string, error) {
	return nil, nil
}

func (r NetBoxResource) IsHoster(entity string) (bool, error) {
	return true, nil
}
