package services

import (
	"net"
	"net/netip"
	"syscall"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/rules"
)

// refusePrivateAddress runs after the endpoint's name is resolved and
// before each connection is made, so a name that resolves, or later
// re-resolves, to a private address is refused too.
func refusePrivateAddress(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !rules.IsPublicAddress(ip) {
		return models.ErrPrivateURL
	}
	return nil
}
