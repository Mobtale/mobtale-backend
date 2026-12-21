package models

const (
	CategoryFashionBeauty    = "fashion_beauty"
	CategoryFoodBeverages    = "food_beverages"
	CategoryFinance          = "finance"
	CategoryEducationCareers = "education_careers"
	CategoryGaming           = "gaming"
	CategoryEntertainment    = "entertainment"
	CategoryElectronics      = "electronics"
	CategoryEcommerce        = "ecommerce"
	CategoryHealthWellness   = "health_wellness"
	CategoryTravelMobility   = "travel_mobility"
	CategoryOther            = "other"
)

// BrandCategories lists every advertising category in the order they are
// shown. The database checks brands against the same list.
var BrandCategories = []string{
	CategoryFashionBeauty, CategoryFoodBeverages, CategoryFinance, CategoryEducationCareers, CategoryGaming,
	CategoryEntertainment, CategoryElectronics, CategoryEcommerce, CategoryHealthWellness, CategoryTravelMobility, CategoryOther,
}
