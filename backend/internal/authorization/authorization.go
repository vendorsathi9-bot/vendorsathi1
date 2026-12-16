package authorization

import "slices"

func HasRole(roles []string, required string) bool {
	return slices.Contains(roles, required)
}
