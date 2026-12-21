package handlers

type pageBody[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"nextCursor,omitempty"`
}

func newPageBody[From, To any](items []From, nextCursor string, convert func(From) To) pageBody[To] {
	out := make([]To, 0, len(items))
	for _, item := range items {
		out = append(out, convert(item))
	}
	return pageBody[To]{Items: out, NextCursor: nextCursor}
}
