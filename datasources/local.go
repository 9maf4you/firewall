package datasources

import "gorm.io/gorm"

type YafGroup struct {
	gorm.Model
	Name     string
	Entities []YafResource
}

func (g YafGroup) Contains(entity string) ([]string, error) {
	return nil, nil
}

type YafResource struct {
	gorm.Model
	Type  uint //ip network vlan fqdn
	Value string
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
