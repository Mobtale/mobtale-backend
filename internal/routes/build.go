package routes

import (
	"log/slog"
	"net/http"

	adminhandlers "github.com/Mobtale/mobtale-backend/internal/admin/handlers"
	adminmodels "github.com/Mobtale/mobtale-backend/internal/admin/models"
	campaignhandlers "github.com/Mobtale/mobtale-backend/internal/campaigns/handlers"
	campaignmodels "github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	credithandlers "github.com/Mobtale/mobtale-backend/internal/credits/handlers"
	decisioninghandlers "github.com/Mobtale/mobtale-backend/internal/decisioning/handlers"
	eventhandlers "github.com/Mobtale/mobtale-backend/internal/events/handlers"
	"github.com/Mobtale/mobtale-backend/internal/handlers"
	noticehandlers "github.com/Mobtale/mobtale-backend/internal/notices/handlers"
	partnerconfighandlers "github.com/Mobtale/mobtale-backend/internal/partnerconfig/handlers"
	payoutprofilehandlers "github.com/Mobtale/mobtale-backend/internal/payoutprofile/handlers"
	payouthandlers "github.com/Mobtale/mobtale-backend/internal/payouts/handlers"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	redemptionhandlers "github.com/Mobtale/mobtale-backend/internal/redemption/handlers"
	sessionhandlers "github.com/Mobtale/mobtale-backend/internal/session/handlers"
	supporthandlers "github.com/Mobtale/mobtale-backend/internal/support/handlers"
	tenancyhandlers "github.com/Mobtale/mobtale-backend/internal/tenancy/handlers"
	verificationhandlers "github.com/Mobtale/mobtale-backend/internal/verification/handlers"
	webhookhandlers "github.com/Mobtale/mobtale-backend/internal/webhooks/handlers"
)

func Build(log *slog.Logger, deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	health := handlers.NewHealth(deps.Pool, deps.ReadinessTimeout)
	mux.HandleFunc("GET /healthz", health.Live)
	mux.HandleFunc("GET /readyz", health.Ready)

	partner := tenancyhandlers.NewPartner(deps.Tenancy, log)
	mux.Handle("GET /v1/partner/me", partner.RequireSecret(http.HandlerFunc(partner.Me)))

	sessions := sessionhandlers.NewSessions(deps.Sessions, log, deps.MaxBodyBytes, sessionPartnerFrom)
	mux.Handle("POST /v1/sdk/sessions", partner.RequireSecret(http.HandlerFunc(sessions.Create)))

	partnerConfigs := partnerconfighandlers.NewPartnerConfigs(deps.PartnerConfigs, log, partnerConfigRequesterFrom)
	handleForBrowser(mux, deps.CORS, "GET /v1/partner/config", sdkOnly(deps.MinSDKVersion, sessions, http.HandlerFunc(partnerConfigs.Get)))

	if deps.Decisioning != nil {
		adRequests := decisioninghandlers.NewAdRequests(deps.Decisioning, log, deps.MaxBodyBytes, decisioningRequesterFrom)
		handleForBrowser(mux, deps.CORS, "POST /v1/ad-requests", sdkOnly(deps.MinSDKVersion, sessions, http.HandlerFunc(adRequests.Create)))
	}

	if deps.Verification != nil {
		engagements := verificationhandlers.NewEngagements(deps.Verification, log, deps.MaxBodyBytes, verificationRequesterFrom)
		handleForBrowser(mux, deps.CORS, "POST /v1/engagement-sessions", sdkOnly(deps.MinSDKVersion, sessions, http.HandlerFunc(engagements.Start)))
		handleForBrowser(mux, deps.CORS, "POST /v1/engagements/{engagementId}/complete", sdkOnly(deps.MinSDKVersion, sessions, http.HandlerFunc(engagements.Complete)))
	}
	wallets := credithandlers.NewWallets(deps.Credits, log, walletUserFrom)
	handleForBrowser(mux, deps.CORS, "GET /v1/credits/balance", walletAuth(sessions, partner, http.HandlerFunc(wallets.Balance)))
	handleForBrowser(mux, deps.CORS, "GET /v1/credits/transactions", walletAuth(sessions, partner, http.HandlerFunc(wallets.Transactions)))
	redemptions := redemptionhandlers.NewRedemptions(deps.Redemptions, log, deps.MaxBodyBytes, redemptionCallerFrom)
	mux.Handle("POST /v1/redemptions", partner.RequireSecret(http.HandlerFunc(redemptions.Create)))
	mux.Handle("POST /v1/redemptions/{redemptionId}/confirm", partner.RequireSecret(http.HandlerFunc(redemptions.Confirm)))
	mux.Handle("POST /v1/redemptions/{redemptionId}/cancel", partner.RequireSecret(http.HandlerFunc(redemptions.Cancel)))
	if deps.Webhooks != nil {
		partnerWebhooks := webhookhandlers.NewPartner(deps.Webhooks, log, deps.MaxBodyBytes, webhookOwnerFrom)
		mux.Handle("GET /v1/partner/webhook-endpoint", partner.RequireSecret(http.HandlerFunc(partnerWebhooks.Endpoint)))
		mux.Handle("PUT /v1/partner/webhook-endpoint", partner.RequireSecret(http.HandlerFunc(partnerWebhooks.SetEndpoint)))
	}
	eventBatches := eventhandlers.NewBatches(deps.Events, log, deps.MaxBodyBytes, eventsRequesterFrom)
	handleForBrowser(mux, deps.CORS, "POST /v1/events:batch", sdkOnly(deps.MinSDKVersion, sessions, http.HandlerFunc(eventBatches.Create)))

	// The bootstrap token turns the admin and dashboard routes on; dashboard
	// users are made with it.
	if deps.AdminToken != "" {
		dashboard := adminhandlers.NewDashboard(deps.Admin, log, deps.MaxBodyBytes)
		adminOnly := func(h http.HandlerFunc) http.Handler {
			return dashboard.Require([]string{adminmodels.RoleSuperAdmin}, h)
		}
		anyRole := func(h http.HandlerFunc) http.Handler {
			return dashboard.Require([]string{adminmodels.RoleSuperAdmin, adminmodels.RoleBrand, adminmodels.RolePublisher}, h)
		}
		brandOrAdmin := func(h http.HandlerFunc) http.Handler {
			return dashboard.Require([]string{adminmodels.RoleSuperAdmin, adminmodels.RoleBrand}, h)
		}
		publisherOnly := func(h http.HandlerFunc) http.Handler {
			return dashboard.Require([]string{adminmodels.RolePublisher}, h)
		}
		brandOrPublisher := func(h http.HandlerFunc) http.Handler {
			return dashboard.Require([]string{adminmodels.RoleBrand, adminmodels.RolePublisher}, h)
		}
		mux.HandleFunc("POST /v1/auth/sign-in", dashboard.SignIn)
		mux.HandleFunc("POST /v1/auth/accept-invite", dashboard.AcceptInvite)
		mux.HandleFunc("POST /v1/auth/sign-out", dashboard.SignOut)
		mux.Handle("POST /v1/dashboard/me/password", dashboard.RequireSelf([]string{adminmodels.RoleSuperAdmin, adminmodels.RoleBrand, adminmodels.RolePublisher}, dashboard.ChangePassword))
		mux.Handle("GET /v1/dashboard/team", brandOrPublisher(dashboard.Team))
		mux.Handle("POST /v1/dashboard/team/invites", brandOrPublisher(dashboard.InviteTeammate))
		mux.Handle("PUT /v1/dashboard/team/{userId}/role", brandOrPublisher(dashboard.SetTeammateRole))
		mux.Handle("POST /v1/dashboard/team/{userId}/disable", brandOrPublisher(dashboard.DisableTeammate))
		mux.Handle("POST /v1/dashboard/team/{userId}/invite", brandOrPublisher(dashboard.ReinviteTeammate))
		mux.Handle("GET /v1/dashboard/me", anyRole(dashboard.Me))
		dashboardCampaigns := campaignhandlers.NewDashboard(deps.Campaigns, log, campaignsViewerFrom)
		mux.Handle("GET /v1/dashboard/campaigns", brandOrAdmin(dashboardCampaigns.List))
		dashboardReports := eventhandlers.NewDashboard(deps.Events, log, eventsViewerFrom)
		mux.Handle("GET /v1/dashboard/reports/events", anyRole(dashboardReports.Summaries))
		mux.Handle("GET /v1/dashboard/reports/events/export", anyRole(dashboardReports.ExportSummaries))
		mux.Handle("GET /v1/dashboard/reports/performance", anyRole(dashboardReports.Performance))
		dashboardEarnings := payouthandlers.NewDashboard(deps.Payouts, log, dashboardPublisherFrom)
		mux.Handle("GET /v1/dashboard/earnings", publisherOnly(dashboardEarnings.Earnings))
		mux.Handle("GET /v1/dashboard/payouts", publisherOnly(dashboardEarnings.PayoutHistory))
		if deps.PayoutProfiles != nil {
			dashboardPayoutProfile := payoutprofilehandlers.NewDashboard(deps.PayoutProfiles, log, deps.MaxBodyBytes, payoutEditorFrom)
			mux.Handle("GET /v1/dashboard/payout-profile", publisherOnly(dashboardPayoutProfile.Profile))
			mux.Handle("PUT /v1/dashboard/payout-profile", publisherOnly(dashboardPayoutProfile.SetProfile))
			adminPayoutProfile := payoutprofilehandlers.NewAdmin(deps.PayoutProfiles, log)
			mux.Handle("GET /v1/admin/publishers/{publisherId}/payout-profile", adminOnly(adminPayoutProfile.PublisherProfile))
			mux.Handle("POST /v1/admin/publishers/{publisherId}/payout-profile/reveal", adminOnly(adminPayoutProfile.Reveal))
		}
		publisherCampaigns := campaignhandlers.NewPublisherDashboard(deps.Campaigns, log, dashboardPublisherFrom)
		mux.Handle("GET /v1/dashboard/publisher-campaigns", publisherOnly(publisherCampaigns.Campaigns))
		publisherReports := eventhandlers.NewPublisherDashboard(deps.Events, log, dashboardPublisherFrom)
		mux.Handle("GET /v1/dashboard/integration", publisherOnly(publisherReports.Integration))
		mux.Handle("GET /v1/dashboard/reports/delivery", publisherOnly(publisherReports.Delivery))
		mux.Handle("GET /v1/dashboard/reports/audience", publisherOnly(publisherReports.Audience))
		mux.Handle("GET /v1/dashboard/reports/earnings", publisherOnly(publisherReports.Earnings))
		mux.Handle("GET /v1/dashboard/reports/commerce", publisherOnly(publisherReports.Commerce))
		mux.Handle("GET /v1/dashboard/engagements", publisherOnly(publisherReports.Engagements))
		mux.Handle("GET /v1/dashboard/redemptions", publisherOnly(publisherReports.Redemptions))
		dashboardBrands := tenancyhandlers.NewDashboard(deps.Tenancy, log, deps.MaxBodyBytes, dashboardPublisherFrom)
		mux.Handle("GET /v1/dashboard/apps", publisherOnly(dashboardBrands.Apps))
		mux.Handle("POST /v1/dashboard/apps", publisherOnly(dashboardBrands.CreateApp))
		mux.Handle("POST /v1/dashboard/apps/{appId}/placements", publisherOnly(dashboardBrands.CreatePlacement))
		mux.Handle("POST /v1/dashboard/placements/{placementId}/pause", publisherOnly(dashboardBrands.PausePlacement))
		mux.Handle("POST /v1/dashboard/placements/{placementId}/resume", publisherOnly(dashboardBrands.ResumePlacement))
		mux.Handle("GET /v1/dashboard/apps/{appId}/api-credentials", publisherOnly(dashboardBrands.AppCredentials))
		mux.Handle("POST /v1/dashboard/apps/{appId}/api-credentials", publisherOnly(dashboardBrands.IssueCredential))
		mux.Handle("POST /v1/dashboard/api-credentials/{credentialId}/revoke", publisherOnly(dashboardBrands.RevokeCredential))
		mux.Handle("GET /v1/dashboard/brands", publisherOnly(dashboardBrands.Brands))
		mux.Handle("GET /v1/dashboard/blocked-brands", publisherOnly(dashboardBrands.BlockedBrands))
		mux.Handle("PUT /v1/dashboard/blocked-brands/{brandId}", publisherOnly(dashboardBrands.BlockBrand))
		mux.Handle("DELETE /v1/dashboard/blocked-brands/{brandId}", publisherOnly(dashboardBrands.UnblockBrand))
		mux.Handle("GET /v1/dashboard/blocked-categories", publisherOnly(dashboardBrands.BlockedCategories))
		mux.Handle("PUT /v1/dashboard/blocked-categories/{category}", publisherOnly(dashboardBrands.BlockCategory))
		mux.Handle("DELETE /v1/dashboard/blocked-categories/{category}", publisherOnly(dashboardBrands.UnblockCategory))
		if deps.Webhooks != nil {
			dashboardWebhooks := webhookhandlers.NewDashboard(deps.Webhooks, log, deps.MaxBodyBytes, dashboardPublisherFrom)
			mux.Handle("GET /v1/dashboard/webhook-endpoints", publisherOnly(dashboardWebhooks.Endpoints))
			mux.Handle("PUT /v1/dashboard/webhook-endpoints/{environment}", publisherOnly(dashboardWebhooks.SetEndpoint))
		}
		dashboardNotices := noticehandlers.NewDashboard(deps.Notices, log, deps.MaxBodyBytes, noticesViewerFrom)
		mux.Handle("GET /v1/dashboard/notifications", anyRole(dashboardNotices.Notifications))
		// Read marks are each user's own, so a viewer may set theirs.
		mux.Handle("POST /v1/dashboard/notifications/read", dashboard.RequireSelf([]string{adminmodels.RoleSuperAdmin, adminmodels.RoleBrand, adminmodels.RolePublisher}, dashboardNotices.MarkRead))
		mux.Handle("GET /v1/dashboard/announcements", anyRole(dashboardNotices.Announcements))
		mux.Handle("POST /v1/admin/announcements", adminOnly(dashboardNotices.PostAnnouncement))
		dashboardSupport := supporthandlers.NewDashboard(deps.Support, log, deps.MaxBodyBytes, supportCallerFrom)
		mux.Handle("GET /v1/dashboard/support-tickets", anyRole(dashboardSupport.Tickets))
		// Asking Mobtale for help changes nothing on the account, so viewers may too.
		anyRoleViewersToo := func(h http.HandlerFunc) http.Handler {
			return dashboard.RequireSelf([]string{adminmodels.RoleSuperAdmin, adminmodels.RoleBrand, adminmodels.RolePublisher}, h)
		}
		mux.Handle("POST /v1/dashboard/support-tickets", anyRoleViewersToo(dashboardSupport.OpenTicket))
		mux.Handle("GET /v1/dashboard/support-tickets/{ticketId}", anyRole(dashboardSupport.Ticket))
		mux.Handle("POST /v1/dashboard/support-tickets/{ticketId}/messages", anyRoleViewersToo(dashboardSupport.Reply))
		mux.Handle("POST /v1/dashboard/support-tickets/{ticketId}/close", anyRoleViewersToo(dashboardSupport.CloseTicket))
		mux.Handle("POST /v1/admin/invites", adminOnly(dashboard.CreateInvite))
		mux.Handle("POST /v1/admin/dashboard-users", adminOnly(dashboard.CreateUser))
		mux.Handle("GET /v1/admin/dashboard-users", adminOnly(dashboard.ListUsers))
		mux.Handle("POST /v1/admin/dashboard-users/{userId}/disable", adminOnly(dashboard.DisableUser))
		mux.Handle("GET /v1/admin/audit-log", adminOnly(dashboard.AuditLog))
		mux.Handle("GET /v1/admin/emergency-stop", adminOnly(dashboard.EmergencyStop))
		mux.Handle("POST /v1/admin/emergency-stop", adminOnly(dashboard.StartEmergencyStop))
		mux.Handle("POST /v1/admin/emergency-stop/clear", adminOnly(dashboard.ClearEmergencyStop))

		admin := tenancyhandlers.NewAdmin(deps.Tenancy, log, deps.MaxBodyBytes)
		mux.Handle("POST /v1/admin/brands", adminOnly(admin.CreateBrand))
		mux.Handle("GET /v1/admin/brands", adminOnly(admin.ListBrands))
		mux.Handle("GET /v1/admin/brands/{brandId}", adminOnly(admin.GetBrand))
		mux.Handle("PUT /v1/admin/brands/{brandId}/category", adminOnly(admin.SetBrandCategory))
		mux.Handle("POST /v1/admin/publishers", adminOnly(admin.CreatePublisher))
		mux.Handle("GET /v1/admin/publishers", adminOnly(admin.ListPublishers))
		mux.Handle("GET /v1/admin/publishers/{publisherId}", adminOnly(admin.GetPublisher))
		mux.Handle("POST /v1/admin/publishers/{publisherId}/apps", adminOnly(admin.CreateApp))
		mux.Handle("GET /v1/admin/publishers/{publisherId}/apps", adminOnly(admin.ListPublisherApps))
		mux.Handle("GET /v1/admin/publishers/{publisherId}/blocked-brands", adminOnly(admin.ListBlockedBrands))
		mux.Handle("PUT /v1/admin/publishers/{publisherId}/blocked-brands/{brandId}", adminOnly(admin.BlockBrand))
		mux.Handle("DELETE /v1/admin/publishers/{publisherId}/blocked-brands/{brandId}", adminOnly(admin.UnblockBrand))
		mux.Handle("GET /v1/admin/apps/{appId}", adminOnly(admin.GetApp))
		mux.Handle("POST /v1/admin/apps/{appId}/placements", adminOnly(admin.CreatePlacement))
		mux.Handle("GET /v1/admin/apps/{appId}/placements", adminOnly(admin.ListAppPlacements))
		mux.Handle("POST /v1/admin/apps/{appId}/api-credentials", adminOnly(admin.IssueAPICredential))
		mux.Handle("GET /v1/admin/apps/{appId}/api-credentials", adminOnly(admin.ListAppCredentials))
		mux.Handle("POST /v1/admin/api-credentials/{credentialId}/revoke", adminOnly(admin.RevokeAPICredential))
		mux.Handle("GET /v1/admin/placements/{placementId}", adminOnly(admin.GetPlacement))

		campaigns := campaignhandlers.NewAdmin(deps.Campaigns, log, deps.MaxBodyBytes)
		mux.Handle("POST /v1/admin/campaigns", adminOnly(campaigns.Create))
		mux.Handle("GET /v1/admin/campaigns", adminOnly(campaigns.List))
		mux.Handle("GET /v1/admin/campaigns/{campaignId}", adminOnly(campaigns.Get))
		mux.Handle("POST /v1/admin/campaigns/{campaignId}/fund", adminOnly(campaigns.Fund))
		for _, action := range []string{campaignmodels.ActionApprove, campaignmodels.ActionPause, campaignmodels.ActionResume, campaignmodels.ActionEnd} {
			mux.Handle("POST /v1/admin/campaigns/{campaignId}/"+action, adminOnly(campaigns.ChangeStatus(action)))
		}

		if deps.Verification != nil {
			engagementAdmin := verificationhandlers.NewAdmin(deps.Verification, log, deps.MaxBodyBytes)
			mux.Handle("POST /v1/admin/engagements/{engagementId}/reverse", adminOnly(engagementAdmin.Reverse))
		}

		payouts := payouthandlers.NewAdmin(deps.Payouts, log, deps.MaxBodyBytes)
		mux.Handle("GET /v1/admin/publishers/{publisherId}/payable", adminOnly(payouts.Payable))
		mux.Handle("POST /v1/admin/publishers/{publisherId}/payouts", adminOnly(payouts.Create))

		reports := eventhandlers.NewReports(deps.Events, log)
		mux.Handle("GET /v1/admin/reports/events", adminOnly(reports.Summaries))

		if deps.Webhooks != nil {
			webhooks := webhookhandlers.NewAdmin(deps.Webhooks, log, deps.MaxBodyBytes)
			mux.Handle("POST /v1/admin/publishers/{publisherId}/webhook-endpoints", adminOnly(webhooks.SetEndpoint))
		}
	}

	return httpx.WithRecover(log, httpx.WithRequestID(httpx.WithAccessLog(log, httpx.WithoutNullCharacters(mux))))
}
