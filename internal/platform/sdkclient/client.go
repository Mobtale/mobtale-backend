package sdkclient

// Client is what an SDK request says about itself in its required headers.
type Client struct {
	Version  Version
	Platform string
	DeviceID string
}
