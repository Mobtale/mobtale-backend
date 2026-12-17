package handlers

type blockedBrandsResponse struct {
	PublisherID string   `json:"publisherId"`
	BrandIDs    []string `json:"brandIds"`
}
