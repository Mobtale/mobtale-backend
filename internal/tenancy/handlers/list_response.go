package handlers

type listResponse[T any] struct {
	Items []T `json:"items"`
}
