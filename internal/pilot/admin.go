package pilot

import "context"

// admin sends an admin call that must answer wantStatus.
func (r *Run) admin(ctx context.Context, method, path string, body any, wantStatus int, out any) error {
	return r.client.Call(ctx, Request{Method: method, Path: path, Bearer: r.adminToken, Body: body, WantStatus: wantStatus}, out)
}
