package httpx

func (p CORSPolicy) Allows(origin string) bool {
	return origin != "" && p.origins[origin]
}
