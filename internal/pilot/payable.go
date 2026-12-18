package pilot

import (
	"context"
	"net/http"
)

func (r *Run) payable(ctx context.Context) (publisherPayable, error) {
	var p publisherPayable
	err := r.admin(ctx, http.MethodGet, "/v1/admin/publishers/"+r.publisherID+"/payable", nil, http.StatusOK, &p)
	return p, err
}
