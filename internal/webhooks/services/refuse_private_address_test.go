package services

import (
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

func TestRefusePrivateAddress(t *testing.T) {
	for _, address := range []string{"127.0.0.1:443", "10.1.2.3:443", "169.254.169.254:80", "[::1]:443", "[::ffff:192.168.1.1]:443", "[fe80::1]:443"} {
		if err := refusePrivateAddress("tcp", address, nil); !errors.Is(err, models.ErrPrivateURL) {
			t.Errorf("%s: %v, want ErrPrivateURL", address, err)
		}
	}
	for _, address := range []string{"93.184.216.34:443", "[2606:4700::1111]:443"} {
		if err := refusePrivateAddress("tcp", address, nil); err != nil {
			t.Errorf("%s: %v, want it allowed", address, err)
		}
	}
	if err := refusePrivateAddress("tcp", "no-port", nil); err == nil {
		t.Error("an address with no port was allowed")
	}
}
