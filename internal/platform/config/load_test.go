package config

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestLoadReadsEnvFile(t *testing.T) {
	unsetEnv(t, "MOBTALE_DATABASE_URL", "MOBTALE_HTTP_READ_TIMEOUT", "MOBTALE_ADMIN_TOKEN", "MOBTALE_SDK_SESSION_TTL", "MOBTALE_SDK_SESSION_PER_USER_LIMIT", "MOBTALE_SDK_MIN_VERSION", "MOBTALE_CREDIT_VALUE_PAISE",
		"MOBTALE_CAMPAIGN_DAY_TIMEZONE", "MOBTALE_ADMIN_PAGE_SIZE_DEFAULT", "MOBTALE_ADMIN_PAGE_SIZE_MAX", "MOBTALE_CAMPAIGN_EXPIRY_INTERVAL", "MOBTALE_CAMPAIGN_EXPIRY_BATCH",
		"MOBTALE_DECISION_MAX_GIGS", "MOBTALE_DELIVERY_TTL", "MOBTALE_DECISION_EMPTY_RETRY_AFTER", "MOBTALE_PACING_SLACK_BASIS_POINTS", "MOBTALE_DELIVERY_SIGNING_KEY",
		"MOBTALE_EVENT_BATCH_MAX", "MOBTALE_EVENTS_PER_SESSION_LIMIT",
		"MOBTALE_CREDIT_NAME", "MOBTALE_CREDIT_ICON_URL", "MOBTALE_PUBLISHER_SHARE_BASIS_POINTS", "MOBTALE_CREDIT_HISTORY_PAGE_SIZE_DEFAULT",
		"MOBTALE_CREDIT_HISTORY_PAGE_SIZE_MAX", "MOBTALE_START_TOKEN_TTL", "MOBTALE_MIN_WATCH_BASIS_POINTS",
		"MOBTALE_PARTNER_CONFIG_CACHE_TTL", "MOBTALE_THEME_MODE", "MOBTALE_THEME_PRIMARY_COLOR", "MOBTALE_THEME_BACKGROUND_COLOR",
		"MOBTALE_THEME_TEXT_COLOR", "MOBTALE_THEME_FONT_FAMILY", "MOBTALE_THEME_CORNER_RADIUS_PX",
		"MOBTALE_WEBHOOK_SIGNING_KEY", "MOBTALE_WEBHOOK_TIMEOUT", "MOBTALE_WEBHOOK_MAX_ATTEMPTS", "MOBTALE_WEBHOOK_RETRY_BASE", "MOBTALE_WEBHOOK_RETRY_MAX",
		"MOBTALE_WEBHOOK_LEASE", "MOBTALE_WEBHOOK_ALLOW_INSECURE_URLS", "MOBTALE_WEBHOOK_DELIVERY_INTERVAL", "MOBTALE_WEBHOOK_DELIVERY_BATCH",
		"MOBTALE_WEBHOOK_ALLOW_PRIVATE_ADDRESSES", "MOBTALE_SDK_DEPRECATED_BELOW")
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, "MOBTALE_DATABASE_URL=postgres://from-file\nMOBTALE_HTTP_READ_TIMEOUT=30s\nMOBTALE_ADMIN_TOKEN=file-token\n"))

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database.URL != "postgres://from-file" || cfg.HTTP.ReadTimeout != 30*time.Second || cfg.Admin.Token != "file-token" {
		t.Fatalf("values from the env file were not used: %+v", cfg)
	}
	if cfg.HTTP.WriteTimeout != 15*time.Second || cfg.Session.TTL != 15*time.Minute || cfg.Session.PerUserLimit != 10 {
		t.Fatalf("WriteTimeout = %v, Session = %+v, want the defaults", cfg.HTTP.WriteTimeout, cfg.Session)
	}
	if cfg.SDK.MinVersion.Major != 0 || cfg.SDK.MinVersion.Minor != 1 || cfg.SDK.MinVersion.Patch != 0 {
		t.Fatalf("SDK.MinVersion = %+v, want 0.1.0", cfg.SDK.MinVersion)
	}
	if cfg.SDK.DeprecatedBelow != nil {
		t.Fatalf("SDK.DeprecatedBelow = %+v, want none", cfg.SDK.DeprecatedBelow)
	}
	if c := cfg.Credits; c.ValuePaise != 100 || c.Name != "Credits" || c.IconURL != "" || c.PublisherShareBasisPoints != 5000 || c.HistoryPageSizeDefault != 20 || c.HistoryPageSizeMax != 100 {
		t.Fatalf("Credits = %+v, want 1 credit = Rs 1 named Credits, a 50%% publisher share and pages of 20 up to 100", c)
	}
	if v := cfg.Verification; v.StartTokenTTL != 24*time.Hour || v.MinWatchBasisPoints != 9500 {
		t.Fatalf("Verification = %+v, want 24h start tokens and 95%% of the video watched", v)
	}
	if cfg.Campaigns.DayLocation.String() != "Asia/Kolkata" {
		t.Fatalf("Campaigns.DayLocation = %v, want Asia/Kolkata", cfg.Campaigns.DayLocation)
	}
	if cfg.Admin.PageSizeDefault != 20 || cfg.Admin.PageSizeMax != 100 {
		t.Fatalf("Admin page sizes = %d/%d, want 20/100", cfg.Admin.PageSizeDefault, cfg.Admin.PageSizeMax)
	}
	if cfg.Worker.CampaignExpiryInterval != time.Minute || cfg.Worker.CampaignExpiryBatch != 100 {
		t.Fatalf("Worker = %+v, want campaign expiry every 1m in batches of 100", cfg.Worker)
	}
	d := cfg.Decisioning
	if d.MaxGigs != 3 || d.DeliveryTTL != 30*time.Minute || d.EmptyRetryAfter != 30*time.Minute || d.PacingSlackBasisPoints != 1000 || d.SigningKey != "" {
		t.Fatalf("Decisioning = %+v, want 3 gigs, 30m TTL and retry, 10%% slack and no key", d)
	}
	if d.UserDailyCompletionCap != 10 || d.UserCampaignDailyCompletionCap != 1 || d.RateWindow != time.Minute || d.RequestLimit != 30 {
		t.Fatalf("Decisioning = %+v, want caps 10 and 1, and 30 requests a minute", d)
	}
	w := cfg.Worker
	if w.DecisionCleanupInterval != time.Hour || w.DecisionRetention != 90*24*time.Hour || w.DecisionCleanupBatch != 1000 {
		t.Fatalf("Worker = %+v, want decision log cleanup hourly, 90 days kept, batches of 1000", w)
	}
	if w.EventRollupInterval != 5*time.Minute || w.EventRollupLookback != 24*time.Hour {
		t.Fatalf("event rollup = %v every %v, want 24h every 5m", w.EventRollupLookback, w.EventRollupInterval)
	}
	if cfg.Redemption.TTL != 15*time.Minute || w.RedemptionExpiryInterval != time.Minute || w.RedemptionExpiryBatch != 500 {
		t.Fatalf("redemption = %v, expiry every %v in batches of %d", cfg.Redemption.TTL, w.RedemptionExpiryInterval, w.RedemptionExpiryBatch)
	}
	if cfg.Credits.ExpireAfterDays != nil || w.CreditExpiryInterval != time.Hour || w.CreditExpiryBatch != 500 {
		t.Fatalf("credit expiry after %v days, every %v in batches of %d; want off, hourly, 500", cfg.Credits.ExpireAfterDays, w.CreditExpiryInterval, w.CreditExpiryBatch)
	}
	if w.ReconciliationInterval != time.Hour || w.ReconciliationLookback != 48*time.Hour || w.ReconciliationMaxIssues != 100 {
		t.Fatalf("reconciliation every %v over %v, %d issues a check; want hourly over 48h, 100", w.ReconciliationInterval, w.ReconciliationLookback, w.ReconciliationMaxIssues)
	}
	if p := cfg.PartnerConfig; p.CacheTTL != 5*time.Minute || p.Theme.Mode != "system" || p.Theme.PrimaryColor != "" || p.Theme.FontFamily != "" || p.Theme.CornerRadiusPx != nil {
		t.Fatalf("PartnerConfig = %+v, want a 5m cache and the SDK's own theme in system mode", p)
	}
	if wh := cfg.Webhooks; wh.SigningKey != "" || wh.Timeout != 10*time.Second || wh.MaxAttempts != 12 || wh.RetryBase != 30*time.Second || wh.RetryMax != 6*time.Hour || wh.Lease != time.Minute || wh.AllowInsecureURLs || wh.AllowPrivateAddresses {
		t.Fatalf("Webhooks = %+v, want off, 10s timeout, 12 attempts from 30s up to 6h, 1m lease, https only", wh)
	}
	if w.WebhookDeliveryInterval != 5*time.Second || w.WebhookDeliveryBatch != 50 {
		t.Fatalf("webhook delivery every %v in batches of %d, want 5s and 50", w.WebhookDeliveryInterval, w.WebhookDeliveryBatch)
	}
	if w.EventCleanupInterval != time.Hour || w.EventRetention != 90*24*time.Hour || w.EventCleanupBatch != 5000 {
		t.Fatalf("Worker = %+v, want event cleanup hourly, 90 days kept, batches of 5000", w)
	}
	e := cfg.Events
	if e.MaxBatchEvents != 100 || e.MaxPropertiesBytes != 2048 || e.MaxPropertyKeys != 20 || e.MaxPropertyStringLength != 256 || e.RateWindow != time.Minute || e.SessionLimit != 600 || e.MaxSummaryDays != 92 {
		t.Fatalf("Events = %+v, want 100 a batch, 2048 bytes, 20 keys, 256 characters 600 a minute and 92 summary days", e)
	}
}

func TestLoadRejectsBadEventSettings(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	t.Setenv("MOBTALE_EVENT_BATCH_MAX", "101")
	t.Setenv("MOBTALE_EVENTS_PER_SESSION_LIMIT", "50")
	t.Setenv("MOBTALE_EVENT_ROLLUP_LOOKBACK", "2160h")

	_, err := Load()
	for _, want := range []error{ErrEventBatchMaxRange, ErrEventLimitBelowBatch, ErrEventRollupLookback} {
		if !errors.Is(err, want) {
			t.Errorf("err = %v, want it to include %v", err, want)
		}
	}
}

func TestLoadReadsCreditExpiry(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	t.Setenv("MOBTALE_CREDIT_EXPIRE_AFTER_DAYS", "90")
	cfg, err := Load()
	if err != nil || cfg.Credits.ExpireAfterDays == nil || *cfg.Credits.ExpireAfterDays != 90 {
		t.Fatalf("expire after %v, err %v; want 90 days", cfg.Credits.ExpireAfterDays, err)
	}
}

func TestLoadRejectsBadCreditAndVerificationSettings(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	t.Setenv("MOBTALE_PUBLISHER_SHARE_BASIS_POINTS", "10001")
	t.Setenv("MOBTALE_MIN_WATCH_BASIS_POINTS", "12000")
	t.Setenv("MOBTALE_CREDIT_HISTORY_PAGE_SIZE_MAX", "500")
	t.Setenv("MOBTALE_CREDIT_ICON_URL", "http://example.com/coin.png")
	t.Setenv("MOBTALE_CREDIT_EXPIRE_AFTER_DAYS", "0")

	_, err := Load()
	for _, want := range []error{ErrPublisherShareRange, ErrMinWatchRange, ErrCreditHistoryPageSizes, ErrCreditIconURL, ErrCreditExpiryDays} {
		if !errors.Is(err, want) {
			t.Errorf("err = %v, want it to include %v", err, want)
		}
	}
}

func TestLoadRejectsBadDecisioningSettings(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	t.Setenv("MOBTALE_DECISION_MAX_GIGS", "4")
	t.Setenv("MOBTALE_PACING_SLACK_BASIS_POINTS", "10001")
	t.Setenv("MOBTALE_DELIVERY_SIGNING_KEY", "too-short")

	_, err := Load()
	for _, want := range []error{ErrDecisionMaxGigsRange, ErrPacingSlackRange, ErrSigningKeyTooShort} {
		if !errors.Is(err, want) {
			t.Errorf("err = %v, want it to include %v", err, want)
		}
	}
}

func TestLoadRejectsUnknownTimeZoneAndBadPageSizes(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	t.Setenv("MOBTALE_CAMPAIGN_DAY_TIMEZONE", "Mars/Olympus")
	t.Setenv("MOBTALE_ADMIN_PAGE_SIZE_DEFAULT", "200")
	t.Setenv("MOBTALE_ADMIN_PAGE_SIZE_MAX", "100")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "MOBTALE_CAMPAIGN_DAY_TIMEZONE") || !errors.Is(err, ErrPageSizeDefaultAboveMax) {
		t.Fatalf("err = %v, want it to name the time zone and the page sizes", err)
	}
}

func TestLoadRejectsBadValues(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	t.Setenv("MOBTALE_HTTP_READ_TIMEOUT", "15")
	t.Setenv("MOBTALE_DB_MAX_CONNS", "twenty")
	t.Setenv("MOBTALE_AUTO_MIGRATE", "yes please")
	t.Setenv("MOBTALE_SDK_MIN_VERSION", "latest")

	_, err := Load()
	if err == nil {
		t.Fatal("want an error for bad values")
	}
	for _, key := range []string{"MOBTALE_HTTP_READ_TIMEOUT", "MOBTALE_DB_MAX_CONNS", "MOBTALE_AUTO_MIGRATE", "MOBTALE_SDK_MIN_VERSION"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error %q does not name %s", err, key)
		}
	}
}

func TestLoadNeedsDatabaseURL(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	unsetEnv(t, "MOBTALE_DATABASE_URL")
	if _, err := Load(); !errors.Is(err, ErrMissingDatabaseURL) {
		t.Fatalf("err = %v, want ErrMissingDatabaseURL", err)
	}
}

func TestLoadFailsWhenNamedEnvFileIsMissing(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", t.TempDir()+"/missing.env")
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	if _, err := Load(); err == nil {
		t.Fatal("want an error when MOBTALE_ENV_FILE points at a missing file")
	}
}

func TestLoadReadsTheme(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	t.Setenv("MOBTALE_THEME_MODE", "dark")
	t.Setenv("MOBTALE_THEME_PRIMARY_COLOR", "#1a2B3c")
	t.Setenv("MOBTALE_THEME_CORNER_RADIUS_PX", "0")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	theme := cfg.PartnerConfig.Theme
	if theme.Mode != "dark" || theme.PrimaryColor != "#1a2B3c" || theme.CornerRadiusPx == nil || *theme.CornerRadiusPx != 0 {
		t.Fatalf("Theme = %+v, want dark, #1a2B3c and square corners", theme)
	}
}

func TestLoadRejectsBadTheme(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	t.Setenv("MOBTALE_THEME_MODE", "sepia")
	t.Setenv("MOBTALE_THEME_TEXT_COLOR", "red")
	t.Setenv("MOBTALE_THEME_CORNER_RADIUS_PX", "-4")

	_, err := Load()
	if !errors.Is(err, ErrThemeMode) || !errors.Is(err, ErrThemeColor) || err == nil || !strings.Contains(err.Error(), "MOBTALE_THEME_CORNER_RADIUS_PX") {
		t.Fatalf("got %v, want the mode, color and corner radius rejected", err)
	}
}

func TestLoadRejectsBadWebhookSettings(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	t.Setenv("MOBTALE_WEBHOOK_SIGNING_KEY", "short")
	t.Setenv("MOBTALE_WEBHOOK_TIMEOUT", "2m")
	t.Setenv("MOBTALE_WEBHOOK_LEASE", "1m")
	t.Setenv("MOBTALE_WEBHOOK_RETRY_BASE", "2h")
	t.Setenv("MOBTALE_WEBHOOK_RETRY_MAX", "1h")

	_, err := Load()
	if !errors.Is(err, ErrWebhookKeyTooShort) || !errors.Is(err, ErrWebhookLease) || !errors.Is(err, ErrWebhookRetryWaits) {
		t.Fatalf("got %v, want the key, lease and retry waits rejected", err)
	}
}

func TestLoadReadsTheDeprecatedSDKVersion(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
	t.Setenv("MOBTALE_SDK_MIN_VERSION", "1.0.0")
	t.Setenv("MOBTALE_SDK_DEPRECATED_BELOW", "1.2.0")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if b := cfg.SDK.DeprecatedBelow; b == nil || b.Major != 1 || b.Minor != 2 || b.Patch != 0 {
		t.Fatalf("DeprecatedBelow = %+v, want 1.2.0", b)
	}

	t.Setenv("MOBTALE_SDK_DEPRECATED_BELOW", "1.0.0")
	if _, err := Load(); !errors.Is(err, ErrSDKDeprecatedBelowMin) {
		t.Fatalf("not newer than the minimum: %v", err)
	}
	t.Setenv("MOBTALE_SDK_DEPRECATED_BELOW", "soon")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "MOBTALE_SDK_DEPRECATED_BELOW") {
		t.Fatalf("not a version: %v", err)
	}
}

func TestLoadReadsPilotDefaults(t *testing.T) {
	unsetEnv(t, "MOBTALE_PILOT_BASE_URL", "MOBTALE_PILOT_WEBHOOK_LISTEN_ADDR", "MOBTALE_PILOT_WEBHOOK_URL", "MOBTALE_PILOT_REQUEST_TIMEOUT",
		"MOBTALE_PILOT_WAIT_TIMEOUT", "MOBTALE_PILOT_POLL_INTERVAL", "MOBTALE_PILOT_VIDEO_DURATION", "MOBTALE_PILOT_CREATIVE_BASE_URL", "MOBTALE_PILOT_PRICE_PAISE",
		"MOBTALE_PILOT_REWARD_CREDITS", "MOBTALE_PILOT_FUND_PAISE", "MOBTALE_PILOT_REDEEM_CREDITS")
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	p := cfg.Pilot
	if p.BaseURL != "http://localhost:8080" || p.WebhookListenAddr != "127.0.0.1:8099" || p.WebhookURL != "http://127.0.0.1:8099/webhooks" {
		t.Fatalf("Pilot addresses = %+v, want the local API and a receiver on 127.0.0.1:8099", p)
	}
	if p.RequestTimeout != 10*time.Second || p.WaitTimeout != 6*time.Minute || p.PollInterval != time.Second || p.VideoDuration != 2*time.Second || p.CreativeBaseURL != "https://cdn.example.com/pilot" {
		t.Fatalf("Pilot timings = %+v", p)
	}
	if p.PricePaise != 1000 || p.RewardCredits != 5 || p.FundPaise != 50000 || p.RedeemCredits != 3 {
		t.Fatalf("Pilot amounts = %+v, want Rs 10 a gig, 5 credits, Rs 500 funded, 3 redeemed", p)
	}
}

func TestLoadRejectsBadPilotAmounts(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"redeem above reward": {"MOBTALE_PILOT_REWARD_CREDITS": "2", "MOBTALE_PILOT_REDEEM_CREDITS": "3"},
		"fund below price":    {"MOBTALE_PILOT_PRICE_PAISE": "1000", "MOBTALE_PILOT_FUND_PAISE": "999"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
			t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")
			for k, v := range env {
				t.Setenv(k, v)
			}
			if _, err := Load(); !errors.Is(err, ErrPilotAmounts) {
				t.Fatalf("err = %v, want ErrPilotAmounts", err)
			}
		})
	}
}

func TestLoadReadsBrowserOrigins(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, "MOBTALE_BROWSER_ALLOWED_ORIGINS=https://gigs.mobtale.com,https://gigs.dev.mobtale.com\nMOBTALE_BROWSER_PREFLIGHT_MAX_AGE=5m\n"))
	unsetEnv(t, "MOBTALE_BROWSER_ALLOWED_ORIGINS", "MOBTALE_BROWSER_PREFLIGHT_MAX_AGE")
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Browser.AllowedOrigins) != 2 || cfg.Browser.PreflightMaxAge != 5*time.Minute {
		t.Fatalf("browser = %+v", cfg.Browser)
	}
}

func TestLoadKeepsBrowserAccessOffByDefault(t *testing.T) {
	t.Setenv("MOBTALE_ENV_FILE", writeEnvFile(t, ""))
	unsetEnv(t, "MOBTALE_BROWSER_ALLOWED_ORIGINS", "MOBTALE_BROWSER_PREFLIGHT_MAX_AGE")
	t.Setenv("MOBTALE_DATABASE_URL", "postgres://x")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Browser.AllowedOrigins != nil || cfg.Browser.PreflightMaxAge != 10*time.Minute {
		t.Fatalf("browser = %+v, want off with a 10m preflight", cfg.Browser)
	}
}
