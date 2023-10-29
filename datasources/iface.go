package datasources

type YafManager interface {
	//Contained() ([]string, error)
	//NetContained() ([]string, error)
	Contains() ([]string, error)
	//NetContains() ([]NetResource, error)
	Create() error
}
