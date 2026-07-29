package resolver

import (
	"fmt"
	"strings"
)

func Resolve[T any](value string, items []T, id func(T) string, name func(T) string) (T, error) {
	var zero T
	ids, names := []T{}, []T{}
	for _, x := range items {
		if id(x) == value {
			ids = append(ids, x)
		}
		if name(x) == value {
			names = append(names, x)
		}
	}
	if len(ids) == 1 {
		return ids[0], nil
	}
	if len(ids) > 1 {
		return zero, fmt.Errorf("resource ID %q is ambiguous", value)
	}
	if len(names) == 0 {
		return zero, fmt.Errorf("resource %q not found", value)
	}
	if len(names) > 1 {
		candidateIDs := make([]string, 0, len(names))
		for _, x := range names {
			candidateIDs = append(candidateIDs, id(x))
		}
		return zero, fmt.Errorf("resource %q is ambiguous (candidate IDs: %s); use --node or specify the resource ID", value, strings.Join(candidateIDs, ", "))
	}
	return names[0], nil
}
