package routes_test

// onlyItemID returns the id field of a list's single item, or "" when it has some other count.
func onlyItemID(res testResponse, field string) string {
	items, _ := res.Body["items"].([]any)
	if len(items) != 1 {
		return ""
	}
	id, _ := items[0].(map[string]any)[field].(string)
	return id
}
