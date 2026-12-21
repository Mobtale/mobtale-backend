package config

import (
	"errors"
	"math"
	"os"
	"strings"
	"time"
)

const (
	defaultEnvFile = ".env"
	// maxGigsInContract is the most gigs api/openapi.yaml lets one ad request return.
	maxGigsInContract = 3
	fullBasisPoints   = 10_000
	// minSigningKeyLength keeps an HMAC-SHA256 key at 256 bits or more.
	minSigningKeyLength = 32
	// maxHistoryPageInContract is the largest credit history page api/openapi.yaml allows.
	maxHistoryPageInContract = 100
	// maxEventsInContract is the most events api/openapi.yaml lets one batch carry.
	maxEventsInContract = 100
)

var (
	ErrMissingDatabaseURL      = errors.New("config: MOBTALE_DATABASE_URL is required")
	ErrPageSizeDefaultAboveMax = errors.New("config: MOBTALE_ADMIN_PAGE_SIZE_DEFAULT must not be above MOBTALE_ADMIN_PAGE_SIZE_MAX")
	ErrDashboardSignIn         = errors.New("config: MOBTALE_DASHBOARD_SESSION_TTL, MOBTALE_DASHBOARD_INVITE_TTL, MOBTALE_DASHBOARD_SIGN_IN_MAX_FAILURES and MOBTALE_DASHBOARD_SIGN_IN_LOCKOUT must all be above zero")
	ErrDecisionMaxGigsRange    = errors.New("config: MOBTALE_DECISION_MAX_GIGS must be 1 to 3")
	ErrPacingSlackRange        = errors.New("config: MOBTALE_PACING_SLACK_BASIS_POINTS must be 0 to 10000")
	ErrSigningKeyTooShort      = errors.New("config: MOBTALE_DELIVERY_SIGNING_KEY must be at least 32 characters when set")
	ErrEventBatchMaxRange      = errors.New("config: MOBTALE_EVENT_BATCH_MAX must be 1 to 100")
	ErrEventLimitBelowBatch    = errors.New("config: MOBTALE_EVENTS_PER_SESSION_LIMIT must not be below MOBTALE_EVENT_BATCH_MAX")
	ErrPublisherShareRange     = errors.New("config: MOBTALE_PUBLISHER_SHARE_BASIS_POINTS must be 1 to 10000")
	ErrMinWatchRange           = errors.New("config: MOBTALE_MIN_WATCH_BASIS_POINTS must be 1 to 10000")
	ErrCreditHistoryPageSizes  = errors.New("config: MOBTALE_CREDIT_HISTORY_PAGE_SIZE_DEFAULT must not be above MOBTALE_CREDIT_HISTORY_PAGE_SIZE_MAX, which must be at most 100")
	ErrSDKDeprecatedBelowMin   = errors.New("config: MOBTALE_SDK_DEPRECATED_BELOW must be newer than MOBTALE_SDK_MIN_VERSION, or empty")
	ErrCreditExpiryDays        = errors.New("config: MOBTALE_CREDIT_EXPIRE_AFTER_DAYS must be 1 or more, or empty for credits that never expire")
	ErrCreditIconURL           = errors.New("config: MOBTALE_CREDIT_ICON_URL must be an https:// URL when set")
	ErrThemeMode               = errors.New("config: MOBTALE_THEME_MODE must be light, dark or system")
	ErrThemeColor              = errors.New("config: MOBTALE_THEME_PRIMARY_COLOR, MOBTALE_THEME_BACKGROUND_COLOR and MOBTALE_THEME_TEXT_COLOR must each be like #1A2B3C, or empty")
	ErrPayoutProfileKey        = errors.New("config: MOBTALE_PAYOUT_PROFILE_KEY must be base64 of exactly 32 random bytes when set, and MOBTALE_PAYOUT_PROFILE_KEY_VERSION 1 or more")
	ErrWebhookKeyTooShort      = errors.New("config: MOBTALE_WEBHOOK_SIGNING_KEY must be at least 32 characters when set")
	ErrWebhookLease            = errors.New("config: MOBTALE_WEBHOOK_LEASE must be longer than MOBTALE_WEBHOOK_TIMEOUT, or an event could be sent twice at once")
	ErrWebhookRetryWaits       = errors.New("config: MOBTALE_WEBHOOK_RETRY_BASE must not be above MOBTALE_WEBHOOK_RETRY_MAX")
	ErrEventRollupLookback     = errors.New("config: MOBTALE_EVENT_ROLLUP_LOOKBACK must be at least a day shorter than MOBTALE_EVENT_RETENTION, or rebuilt days would lose events already deleted")
	ErrPilotAmounts            = errors.New("config: MOBTALE_PILOT_FUND_PAISE must be at least MOBTALE_PILOT_PRICE_PAISE, and MOBTALE_PILOT_REDEEM_CREDITS at most MOBTALE_PILOT_REWARD_CREDITS")
)

// Load reads .env (or the file named by MOBTALE_ENV_FILE), then the
// environment. Real environment variables override the file.
func Load() (Config, error) {
	envFile, envFileSet := os.LookupEnv("MOBTALE_ENV_FILE")
	if !envFileSet {
		envFile = defaultEnvFile
	}
	if err := loadEnvFile(envFile, envFileSet); err != nil {
		return Config{}, err
	}

	var r envReader
	cfg := Config{
		Env:         r.string("MOBTALE_ENV", "dev"),
		LogLevel:    r.string("MOBTALE_LOG_LEVEL", "info"),
		AutoMigrate: r.bool("MOBTALE_AUTO_MIGRATE", true),
		RedisURL:    r.string("MOBTALE_REDIS_URL", "redis://localhost:6379/0"),
		HTTP: HTTP{
			Addr:              r.string("MOBTALE_HTTP_ADDR", ":8080"),
			ReadHeaderTimeout: r.duration("MOBTALE_HTTP_READ_HEADER_TIMEOUT", 5*time.Second),
			ReadTimeout:       r.duration("MOBTALE_HTTP_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:      r.duration("MOBTALE_HTTP_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:       r.duration("MOBTALE_HTTP_IDLE_TIMEOUT", 60*time.Second),
			ShutdownTimeout:   r.duration("MOBTALE_HTTP_SHUTDOWN_TIMEOUT", 15*time.Second),
			ReadinessTimeout:  r.duration("MOBTALE_HTTP_READINESS_TIMEOUT", 2*time.Second),
			MaxBodyBytes:      int64(r.int("MOBTALE_HTTP_MAX_BODY_BYTES", 1<<20)),
		},
		Browser: Browser{
			AllowedOrigins:  r.origins("MOBTALE_BROWSER_ALLOWED_ORIGINS"),
			PreflightMaxAge: r.duration("MOBTALE_BROWSER_PREFLIGHT_MAX_AGE", 10*time.Minute),
		},
		Database: Database{
			URL:             r.string("MOBTALE_DATABASE_URL", ""),
			MaxConns:        int32(r.int("MOBTALE_DB_MAX_CONNS", 20)),
			MaxConnIdleTime: r.duration("MOBTALE_DB_MAX_CONN_IDLE_TIME", 5*time.Minute),
			PingTimeout:     r.duration("MOBTALE_DB_PING_TIMEOUT", 5*time.Second),
		},
		Admin: Admin{
			Token:             r.string("MOBTALE_ADMIN_TOKEN", ""),
			PageSizeDefault:   r.int("MOBTALE_ADMIN_PAGE_SIZE_DEFAULT", 20),
			PageSizeMax:       r.int("MOBTALE_ADMIN_PAGE_SIZE_MAX", 100),
			SessionTTL:        r.duration("MOBTALE_DASHBOARD_SESSION_TTL", 7*24*time.Hour),
			InviteTTL:         r.duration("MOBTALE_DASHBOARD_INVITE_TTL", 7*24*time.Hour),
			SignInMaxFailures: r.int("MOBTALE_DASHBOARD_SIGN_IN_MAX_FAILURES", 10),
			SignInLockout:     r.duration("MOBTALE_DASHBOARD_SIGN_IN_LOCKOUT", 15*time.Minute),
		},
		Session: Session{
			TTL:          r.duration("MOBTALE_SDK_SESSION_TTL", 15*time.Minute),
			RateWindow:   r.duration("MOBTALE_SDK_SESSION_RATE_WINDOW", time.Minute),
			PerAppLimit:  r.int("MOBTALE_SDK_SESSION_PER_APP_LIMIT", 600),
			PerUserLimit: r.int("MOBTALE_SDK_SESSION_PER_USER_LIMIT", 10),
		},
		SDK: SDK{
			MinVersion:      r.version("MOBTALE_SDK_MIN_VERSION", "0.1.0"),
			DeprecatedBelow: r.optionalVersion("MOBTALE_SDK_DEPRECATED_BELOW"),
		},
		Credits: Credits{
			ValuePaise:                int64(r.int("MOBTALE_CREDIT_VALUE_PAISE", 100)),
			Name:                      r.string("MOBTALE_CREDIT_NAME", "Credits"),
			IconURL:                   r.string("MOBTALE_CREDIT_ICON_URL", ""),
			PublisherShareBasisPoints: r.int("MOBTALE_PUBLISHER_SHARE_BASIS_POINTS", 5000),
			HistoryPageSizeDefault:    r.int("MOBTALE_CREDIT_HISTORY_PAGE_SIZE_DEFAULT", 20),
			HistoryPageSizeMax:        r.int("MOBTALE_CREDIT_HISTORY_PAGE_SIZE_MAX", 100),
			ExpireAfterDays:           r.optionalCount("MOBTALE_CREDIT_EXPIRE_AFTER_DAYS"),
		},
		Verification: Verification{
			StartTokenTTL:       r.duration("MOBTALE_START_TOKEN_TTL", 24*time.Hour),
			MinWatchBasisPoints: r.int("MOBTALE_MIN_WATCH_BASIS_POINTS", 9500),
		},
		Redemption: Redemption{
			TTL: r.duration("MOBTALE_REDEMPTION_TTL", 15*time.Minute),
		},
		PartnerConfig: PartnerConfig{
			CacheTTL: r.duration("MOBTALE_PARTNER_CONFIG_CACHE_TTL", 5*time.Minute),
			Theme: Theme{
				Mode:            r.string("MOBTALE_THEME_MODE", "system"),
				PrimaryColor:    r.string("MOBTALE_THEME_PRIMARY_COLOR", ""),
				BackgroundColor: r.string("MOBTALE_THEME_BACKGROUND_COLOR", ""),
				TextColor:       r.string("MOBTALE_THEME_TEXT_COLOR", ""),
				FontFamily:      r.string("MOBTALE_THEME_FONT_FAMILY", ""),
				CornerRadiusPx:  r.optionalCount("MOBTALE_THEME_CORNER_RADIUS_PX"),
			},
		},
		Webhooks: Webhooks{
			SigningKey:            r.string("MOBTALE_WEBHOOK_SIGNING_KEY", ""),
			Timeout:               r.duration("MOBTALE_WEBHOOK_TIMEOUT", 10*time.Second),
			MaxAttempts:           r.int("MOBTALE_WEBHOOK_MAX_ATTEMPTS", 12),
			RetryBase:             r.duration("MOBTALE_WEBHOOK_RETRY_BASE", 30*time.Second),
			RetryMax:              r.duration("MOBTALE_WEBHOOK_RETRY_MAX", 6*time.Hour),
			Lease:                 r.duration("MOBTALE_WEBHOOK_LEASE", time.Minute),
			AllowInsecureURLs:     r.bool("MOBTALE_WEBHOOK_ALLOW_INSECURE_URLS", false),
			AllowPrivateAddresses: r.bool("MOBTALE_WEBHOOK_ALLOW_PRIVATE_ADDRESSES", false),
		},
		Campaigns: Campaigns{
			DayLocation: r.location("MOBTALE_CAMPAIGN_DAY_TIMEZONE", "Asia/Kolkata"),
		},
		Decisioning: Decisioning{
			MaxGigs:                        r.int("MOBTALE_DECISION_MAX_GIGS", 3),
			DeliveryTTL:                    r.duration("MOBTALE_DELIVERY_TTL", 30*time.Minute),
			EmptyRetryAfter:                r.duration("MOBTALE_DECISION_EMPTY_RETRY_AFTER", 30*time.Minute),
			PacingSlackBasisPoints:         r.int("MOBTALE_PACING_SLACK_BASIS_POINTS", 1000),
			SigningKey:                     r.string("MOBTALE_DELIVERY_SIGNING_KEY", ""),
			UserDailyCompletionCap:         r.int("MOBTALE_USER_DAILY_COMPLETION_CAP", 10),
			UserCampaignDailyCompletionCap: r.int("MOBTALE_USER_CAMPAIGN_DAILY_COMPLETION_CAP", 1),
			RateWindow:                     r.duration("MOBTALE_AD_REQUEST_RATE_WINDOW", time.Minute),
			RequestLimit:                   r.int("MOBTALE_AD_REQUEST_PER_USER_LIMIT", 30),
		},
		Events: Events{
			MaxBatchEvents:          r.int("MOBTALE_EVENT_BATCH_MAX", 100),
			MaxPropertiesBytes:      r.int("MOBTALE_EVENT_PROPERTIES_MAX_BYTES", 2048),
			MaxPropertyKeys:         r.int("MOBTALE_EVENT_PROPERTIES_MAX_KEYS", 20),
			MaxPropertyStringLength: r.int("MOBTALE_EVENT_PROPERTY_STRING_MAX_LENGTH", 256),
			RateWindow:              r.duration("MOBTALE_EVENT_RATE_WINDOW", time.Minute),
			SessionLimit:            r.int("MOBTALE_EVENTS_PER_SESSION_LIMIT", 600),
			MaxSummaryDays:          r.int("MOBTALE_EVENT_SUMMARY_MAX_DAYS", 92),
			IntegrationRecentWindow: r.duration("MOBTALE_INTEGRATION_RECENT_WINDOW", 24*time.Hour),
		},
		Pilot: Pilot{
			BaseURL:           r.string("MOBTALE_PILOT_BASE_URL", "http://localhost:8080"),
			WebhookListenAddr: r.string("MOBTALE_PILOT_WEBHOOK_LISTEN_ADDR", "127.0.0.1:8099"),
			WebhookURL:        r.string("MOBTALE_PILOT_WEBHOOK_URL", "http://127.0.0.1:8099/webhooks"),
			RequestTimeout:    r.duration("MOBTALE_PILOT_REQUEST_TIMEOUT", 10*time.Second),
			WaitTimeout:       r.duration("MOBTALE_PILOT_WAIT_TIMEOUT", 6*time.Minute),
			PollInterval:      r.duration("MOBTALE_PILOT_POLL_INTERVAL", time.Second),
			VideoDuration:     r.duration("MOBTALE_PILOT_VIDEO_DURATION", 2*time.Second),
			CreativeBaseURL:   r.string("MOBTALE_PILOT_CREATIVE_BASE_URL", "https://cdn.example.com/pilot"),
			PricePaise:        int64(r.int("MOBTALE_PILOT_PRICE_PAISE", 1000)),
			RewardCredits:     int64(r.int("MOBTALE_PILOT_REWARD_CREDITS", 5)),
			FundPaise:         int64(r.int("MOBTALE_PILOT_FUND_PAISE", 50000)),
			RedeemCredits:     int64(r.int("MOBTALE_PILOT_REDEEM_CREDITS", 3)),
		},
		Worker: Worker{
			LedgerIntegrityInterval:  r.duration("MOBTALE_LEDGER_INTEGRITY_INTERVAL", time.Hour),
			SessionCleanupInterval:   r.duration("MOBTALE_SDK_SESSION_CLEANUP_INTERVAL", time.Hour),
			SessionRetention:         r.duration("MOBTALE_SDK_SESSION_RETENTION", 24*time.Hour),
			SessionCleanupBatch:      r.int("MOBTALE_SDK_SESSION_CLEANUP_BATCH", 1000),
			CampaignExpiryInterval:   r.duration("MOBTALE_CAMPAIGN_EXPIRY_INTERVAL", time.Minute),
			CampaignExpiryBatch:      r.int("MOBTALE_CAMPAIGN_EXPIRY_BATCH", 100),
			DecisionCleanupInterval:  r.duration("MOBTALE_DECISION_LOG_CLEANUP_INTERVAL", time.Hour),
			DecisionRetention:        r.duration("MOBTALE_DECISION_LOG_RETENTION", 90*24*time.Hour),
			DecisionCleanupBatch:     r.int("MOBTALE_DECISION_LOG_CLEANUP_BATCH", 1000),
			EventCleanupInterval:     r.duration("MOBTALE_EVENT_CLEANUP_INTERVAL", time.Hour),
			EventRetention:           r.duration("MOBTALE_EVENT_RETENTION", 90*24*time.Hour),
			EventCleanupBatch:        r.int("MOBTALE_EVENT_CLEANUP_BATCH", 5000),
			EventRollupInterval:      r.duration("MOBTALE_EVENT_ROLLUP_INTERVAL", 5*time.Minute),
			EventRollupLookback:      r.duration("MOBTALE_EVENT_ROLLUP_LOOKBACK", 24*time.Hour),
			RedemptionExpiryInterval: r.duration("MOBTALE_REDEMPTION_EXPIRY_INTERVAL", time.Minute),
			RedemptionExpiryBatch:    r.int("MOBTALE_REDEMPTION_EXPIRY_BATCH", 500),
			CreditExpiryInterval:     r.duration("MOBTALE_CREDIT_EXPIRY_INTERVAL", time.Hour),
			CreditExpiryBatch:        r.int("MOBTALE_CREDIT_EXPIRY_BATCH", 500),
			ReconciliationInterval:   r.duration("MOBTALE_RECONCILIATION_INTERVAL", time.Hour),
			ReconciliationLookback:   r.duration("MOBTALE_RECONCILIATION_LOOKBACK", 48*time.Hour),
			ReconciliationMaxIssues:  r.int("MOBTALE_RECONCILIATION_MAX_ISSUES", 100),
			WebhookDeliveryInterval:  r.duration("MOBTALE_WEBHOOK_DELIVERY_INTERVAL", 5*time.Second),
			WebhookDeliveryBatch:     r.int("MOBTALE_WEBHOOK_DELIVERY_BATCH", 50),
		},
	}
	if below := cfg.SDK.DeprecatedBelow; below != nil && !cfg.SDK.MinVersion.Less(*below) {
		r.errs = append(r.errs, ErrSDKDeprecatedBelowMin)
	}
	if cfg.Admin.SessionTTL <= 0 || cfg.Admin.InviteTTL <= 0 || cfg.Admin.SignInMaxFailures <= 0 || cfg.Admin.SignInLockout <= 0 {
		return Config{}, ErrDashboardSignIn
	}
	if cfg.Admin.PageSizeDefault > cfg.Admin.PageSizeMax {
		r.errs = append(r.errs, ErrPageSizeDefaultAboveMax)
	}
	if cfg.Decisioning.MaxGigs < 1 || cfg.Decisioning.MaxGigs > maxGigsInContract {
		r.errs = append(r.errs, ErrDecisionMaxGigsRange)
	}
	if cfg.Decisioning.PacingSlackBasisPoints < 0 || cfg.Decisioning.PacingSlackBasisPoints > fullBasisPoints {
		r.errs = append(r.errs, ErrPacingSlackRange)
	}
	if key := cfg.Decisioning.SigningKey; key != "" && len(key) < minSigningKeyLength {
		r.errs = append(r.errs, ErrSigningKeyTooShort)
	}
	if days := cfg.Credits.ExpireAfterDays; days != nil && *days == 0 {
		r.errs = append(r.errs, ErrCreditExpiryDays)
	}
	if cfg.Credits.PublisherShareBasisPoints > fullBasisPoints {
		r.errs = append(r.errs, ErrPublisherShareRange)
	}
	if cfg.Verification.MinWatchBasisPoints > fullBasisPoints {
		r.errs = append(r.errs, ErrMinWatchRange)
	}
	if cfg.Credits.HistoryPageSizeDefault > cfg.Credits.HistoryPageSizeMax || cfg.Credits.HistoryPageSizeMax > maxHistoryPageInContract {
		r.errs = append(r.errs, ErrCreditHistoryPageSizes)
	}
	if icon := cfg.Credits.IconURL; icon != "" && !strings.HasPrefix(icon, "https://") {
		r.errs = append(r.errs, ErrCreditIconURL)
	}
	if !isThemeMode(cfg.PartnerConfig.Theme.Mode) {
		r.errs = append(r.errs, ErrThemeMode)
	}
	if theme := cfg.PartnerConfig.Theme; !isHexColorOrEmpty(theme.PrimaryColor) || !isHexColorOrEmpty(theme.BackgroundColor) || !isHexColorOrEmpty(theme.TextColor) {
		r.errs = append(r.errs, ErrThemeColor)
	}
	payoutKey, payoutKeyOK := decodePayoutKey(r.string("MOBTALE_PAYOUT_PROFILE_KEY", ""))
	payoutKeyVersion := r.int("MOBTALE_PAYOUT_PROFILE_KEY_VERSION", 1)
	cfg.PayoutProfiles = PayoutProfiles{Key: payoutKey, KeyVersion: int16(min(max(payoutKeyVersion, 0), math.MaxInt16))}
	if !payoutKeyOK || payoutKeyVersion < 1 || payoutKeyVersion > math.MaxInt16 {
		r.errs = append(r.errs, ErrPayoutProfileKey)
	}
	if key := cfg.Webhooks.SigningKey; key != "" && len(key) < minSigningKeyLength {
		r.errs = append(r.errs, ErrWebhookKeyTooShort)
	}
	if cfg.Webhooks.Lease <= cfg.Webhooks.Timeout {
		r.errs = append(r.errs, ErrWebhookLease)
	}
	if cfg.Webhooks.RetryBase > cfg.Webhooks.RetryMax {
		r.errs = append(r.errs, ErrWebhookRetryWaits)
	}
	if cfg.Events.MaxBatchEvents < 1 || cfg.Events.MaxBatchEvents > maxEventsInContract {
		r.errs = append(r.errs, ErrEventBatchMaxRange)
	}
	if cfg.Events.SessionLimit < cfg.Events.MaxBatchEvents {
		r.errs = append(r.errs, ErrEventLimitBelowBatch)
	}
	// A rebuilt day must still hold all its raw events, and the oldest one
	// reached may start up to a day before now-lookback.
	if cfg.Worker.EventRollupLookback+24*time.Hour >= cfg.Worker.EventRetention {
		r.errs = append(r.errs, ErrEventRollupLookback)
	}
	if p := cfg.Pilot; p.FundPaise < p.PricePaise || p.RedeemCredits > p.RewardCredits {
		r.errs = append(r.errs, ErrPilotAmounts)
	}
	if cfg.Database.URL == "" {
		r.errs = append(r.errs, ErrMissingDatabaseURL)
	}
	if err := r.err(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
