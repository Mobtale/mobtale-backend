package httpx

func (p CORSPolicy) IsOn() bool {
	return len(p.origins) > 0
}
