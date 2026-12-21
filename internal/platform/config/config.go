package config

type Config struct {
	Env            string
	LogLevel       string
	AutoMigrate    bool
	RedisURL       string
	HTTP           HTTP
	Browser        Browser
	Database       Database
	Worker         Worker
	Admin          Admin
	Session        Session
	SDK            SDK
	Credits        Credits
	Verification   Verification
	Redemption     Redemption
	PartnerConfig  PartnerConfig
	Webhooks       Webhooks
	PayoutProfiles PayoutProfiles
	Campaigns      Campaigns
	Decisioning    Decisioning
	Events         Events
	Pilot          Pilot
}
