package pilot

import "github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"

// pilotPlatform is the platform the pilot's pretend device reports.
const pilotPlatform = "android"

func (r *Run) sdkHeaders() map[string]string {
	return map[string]string{
		sdkclient.HeaderVersion:  r.sdkVersion,
		sdkclient.HeaderPlatform: pilotPlatform,
		sdkclient.HeaderDeviceID: "pilot-device-" + r.runID,
	}
}
