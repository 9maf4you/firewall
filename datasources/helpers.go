package datasources

// THESE FUINCTION MUST NOT BE EXIST
// IT MUST BE CHANGED BY ONE GENERIC FUNCTION

func getNamesFromResources(resources []Resources) []string {
	var names []string
	for _, res := range resources {
		names = append(names, res.Name)
	}
	return names
}

func getNamesFromNetResources(resources []Netresources) []string {
	var names []string
	for _, res := range resources {
		names = append(names, res.Name)
	}
	return names
}

func getNamesFromNetgroups(resources []Netgroups) []string {
	var names []string
	for _, res := range resources {
		names = append(names, res.Name)
	}
	return names
}

func getNamesFromTags(resources []Tags) []string {
	var names []string
	for _, res := range resources {
		names = append(names, res.Name)
	}
	return names
}

func getNamesFromGroups(resources []Groups) []string {
	var names []string
	for _, res := range resources {
		names = append(names, res.Name)
	}
	return names
}