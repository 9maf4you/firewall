package examples

type Resolver interface {
	Contains() ([]string, error)
	//Contained() ([]string, error)
}

type Group struct {
	Name     string
	Entities []string
}

func (g Group) Contains() ([]string, error) {
	return []string{"this is groups"}, nil
}

type NetGroup struct {
	Name     string
	Entities []string
}

func (ng NetGroup) Contains() ([]string, error) {
	return []string{"this is netgroups"}, nil
}

type Tag struct {
	Name     string
	Entities []string
}

func (t Tag) Contains() ([]string, error) {
	return []string{"this is tags"}, nil
}

type Resource struct {
	Name     string
	Entities []string
}

func (r Resource) Contains() ([]string, error) {
	return []string{"this is resources"}, nil
}
