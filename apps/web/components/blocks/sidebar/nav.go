package sidebar

// NavForRole returns the items visible to role. An item with no Roles is
// visible to everyone. The returned slice is a copy; callers cannot mutate the
// shared navigation data.
func NavForRole(items []NavMainItem, role string) []NavMainItem {
	out := make([]NavMainItem, 0, len(items))
	for _, item := range items {
		if len(item.Roles) == 0 || contains(item.Roles, role) {
			item.Roles = nil
			out = append(out, item)
		}
	}
	return out
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
