package pilot

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
)

func TestSDKHeadersNameTheRunsDevice(t *testing.T) {
	run, _ := newTestRun(t)
	h := run.sdkHeaders()
	if h[sdkclient.HeaderVersion] != "1.0.0" || h[sdkclient.HeaderPlatform] != "android" || h[sdkclient.HeaderDeviceID] != "pilot-device-"+testRunID {
		t.Fatalf("headers %v", h)
	}
}
