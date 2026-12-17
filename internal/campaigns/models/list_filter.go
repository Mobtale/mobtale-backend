package models

type ListFilter struct {
	BrandID string
	Status  string
	Limit   int
	Cursor  string
}
