package models

type BrandPage struct {
	Brands []Brand
	// NextAfter is the id to list after for the next page; empty on the last.
	NextAfter string
}
