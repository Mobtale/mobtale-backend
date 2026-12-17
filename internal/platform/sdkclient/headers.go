package sdkclient

const (
	HeaderVersion  = "X-SDK-Version"
	HeaderPlatform = "X-Platform"
	HeaderDeviceID = "X-Device-Id"

	maxDeviceIDLength = 128
)

var platforms = map[string]bool{"android": true, "ios": true, "web": true}
