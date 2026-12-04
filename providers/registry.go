package providers

import (
	"maps"
	"slices"
)

var nameProvider = map[string]SearchProvider{}

func register(provider SearchProvider) {
	nameProvider[provider.Name()] = provider
}

func All() []string {
	return slices.Collect(maps.Keys(nameProvider))
}

func GetProviderFromString(name string) (provider SearchProvider, valid bool) {
	provider, exists := nameProvider[name]
	return provider, exists
}

// Supporting returns names of registered providers that support the category.
func Supporting(c Category) []string {
	names := []string{}
	for name, p := range nameProvider {
		if _, ok := SearchFuncFor(p, c); ok {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}
