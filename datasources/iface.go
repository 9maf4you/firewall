package datasources

type YafManager interface {
	//Contained() ([]string, error)
	Contains() ([]string, error)
	Create() error
}
