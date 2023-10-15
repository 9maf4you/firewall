package datasources

type Resolver interface {
	Contained(entity string) ([]string, error)
	Contains(entity string) ([]string, error)
	IsHoster(entity string) (bool, error)
}
