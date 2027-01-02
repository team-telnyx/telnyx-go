// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
)

// Client creates a struct with services and top level methods that help with
// interacting with the telnyx API. You should not instantiate this client
// directly, and instead use the [NewClient] method instead.
type Client struct {
	Options         []option.RequestOption
	BrowserSessions BrowserSessionService
	Legacy          LegacyService
	OAuth           OAuthService
	OAuthClients    OAuthClientService
	OAuthGrants     OAuthGrantService
	Webhooks        WebhookService
	// IP Address Operations
	AccessIPAddress AccessIPAddressService
	// IP Range Operations
	AccessIPRanges AccessIPRangeService
	Actions        ActionService
	// Operations to work with Address records. Address records are emergency-validated
	// addresses meant to be associated with phone numbers. They are validated for
	// emergency usage purposes at creation time, although you may validate them
	// separately with a custom workflow using the ValidateAddress operation
	// separately. Address records are not usable for physical orders, such as for
	// Telnyx SIM cards, please use UserAddress for that. It is not possible to
	// entirely skip emergency service validation for Address records; if an emergency
	// provider for a phone number rejects the address then it cannot be used on a
	// phone number. To prevent records from getting out of sync, Address records are
	// immutable and cannot be altered once created. If you realize you need to alter
	// an address, a new record must be created with the differing address.
	Addresses      AddressService
	AdvancedOrders AdvancedOrderService
	AI             AIService
	// Audit log operations.
	AuditEvents             AuditEventService
	AuthenticationProviders AuthenticationProviderService
	// Number search
	AvailablePhoneNumberBlocks AvailablePhoneNumberBlockService
	// Number search
	AvailablePhoneNumbers AvailablePhoneNumberService
	// Billing operations
	Balance BalanceService
	// Billing groups operations
	BillingGroups BillingGroupService
	// View SIM card actions, their progress and timestamps using the SIM Card Actions
	// API
	BulkSimCardActions BulkSimCardActionService
	BundlePricing      BundlePricingService
	// Call Control applications operations
	CallControlApplications CallControlApplicationService
	// Call Control debugging
	CallEvents CallEventService
	Calls      CallService
	// Voice Channels
	ChannelZones     ChannelZoneService
	ChargesBreakdown ChargesBreakdownService
	ChargesSummary   ChargesSummaryService
	// Number orders
	Comments CommentService
	// Conference command operations
	Conferences ConferenceService
	Connections ConnectionService
	// Country Coverage
	CountryCoverage CountryCoverageService
	// Credential connection operations
	CredentialConnections CredentialConnectionService
	// Call Recordings operations.
	CustomStorageCredentials CustomStorageCredentialService
	// Customer Service Record operations
	CustomerServiceRecords CustomerServiceRecordService
	// Detail Records operations
	DetailRecords DetailRecordService
	// Dialogflow Connection Operations.
	DialogflowConnections DialogflowConnectionService
	// Documents
	DocumentLinks DocumentLinkService
	// Documents
	Documents DocumentService
	// Dynamic emergency address operations
	DynamicEmergencyAddresses DynamicEmergencyAddressService
	// Dynamic Emergency Endpoints
	DynamicEmergencyEndpoints DynamicEmergencyEndpointService
	// External Connections operations
	ExternalConnections ExternalConnectionService
	// Fax Applications operations
	FaxApplications FaxApplicationService
	// Programmable fax command operations
	Faxes FaxService
	// FQDN connection operations
	FqdnConnections FqdnConnectionService
	// FQDN operations
	Fqdns FqdnService
	// Global IPs
	GlobalIPAllowedPorts GlobalIPAllowedPortService
	// Global IPs
	GlobalIPAssignments GlobalIPAssignmentService
	// Global IPs
	GlobalIPAssignmentsUsage GlobalIPAssignmentsUsageService
	// Global IPs
	GlobalIPHealthCheckTypes GlobalIPHealthCheckTypeService
	// Global IPs
	GlobalIPHealthChecks GlobalIPHealthCheckService
	// Global IPs
	GlobalIPLatency GlobalIPLatencyService
	// Global IPs
	GlobalIPProtocols GlobalIPProtocolService
	// Global IPs
	GlobalIPs GlobalIPService
	// Voice Channels
	InboundChannels InboundChannelService
	// Store and retrieve integration secrets
	IntegrationSecrets IntegrationSecretService
	// Inventory Level
	InventoryCoverage InventoryCoverageService
	Invoices          InvoiceService
	// IP connection operations
	IPConnections IPConnectionService
	// IP operations
	IPs IPService
	// Ledger billing reports
	LedgerBillingGroupReports LedgerBillingGroupReportService
	// Voice Channels
	List ListService
	// Managed Accounts operations
	ManagedAccounts ManagedAccountService
	// Media Storage operations
	Media     MediaService
	Messages  MessageService
	Messaging MessagingService
	// Manage your messaging hosted numbers
	MessagingHostedNumberOrders MessagingHostedNumberOrderService
	MessagingHostedNumbers      MessagingHostedNumberService
	// Configure your phone numbers
	MessagingNumbersBulkUpdates MessagingNumbersBulkUpdateService
	// Opt-Out Management
	MessagingOptouts  MessagingOptoutService
	MessagingProfiles MessagingProfileService
	MessagingTollfree MessagingTollfreeService
	// Messaging URL Domains
	MessagingURLDomains MessagingURLDomainService
	// Mobile network operators operations
	MobileNetworkOperators MobileNetworkOperatorService
	// Mobile push credential management
	MobilePushCredentials MobilePushCredentialService
	NetworkCoverage       NetworkCoverageService
	// Network operations
	Networks NetworkService
	// Notification settings operations
	NotificationChannels NotificationChannelService
	// Notification settings operations
	NotificationEventConditions NotificationEventConditionService
	// Notification settings operations
	NotificationEvents NotificationEventService
	// Notification settings operations
	NotificationProfiles NotificationProfileService
	// Notification settings operations
	NotificationSettings NotificationSettingService
	NumberBlockOrders    NumberBlockOrderService
	// Look up phone number data
	NumberLookup            NumberLookupService
	NumberOrderPhoneNumbers NumberOrderPhoneNumberService
	// Number orders
	NumberOrders NumberOrderService
	// Number reservations
	NumberReservations NumberReservationService
	NumbersFeatures    NumbersFeatureService
	OperatorConnect    OperatorConnectService
	// OTA updates operations
	OtaUpdates OtaUpdateService
	// Outbound voice profiles operations
	OutboundVoiceProfiles OutboundVoiceProfileService
	// Operations for managing stored payment transactions.
	Payment           PaymentService
	PhoneNumberBlocks PhoneNumberBlockService
	// Configure your phone numbers
	PhoneNumbers PhoneNumberService
	// Regulatory Requirements
	PhoneNumbersRegulatoryRequirements PhoneNumbersRegulatoryRequirementService
	// Determining portability of phone numbers
	PortabilityChecks PortabilityCheckService
	// Endpoints related to porting orders management.
	Porting PortingService
	// Endpoints related to porting orders management.
	PortingOrders PortingOrderService
	// Endpoints related to porting orders management.
	PortingPhoneNumbers PortingPhoneNumberService
	// Number portout operations
	Portouts PortoutService
	// Private Wireless Gateways operations
	PrivateWirelessGateways PrivateWirelessGatewayService
	// Public Internet Gateway operations
	PublicInternetGateways PublicInternetGatewayService
	// Queue commands operations
	Queues QueueService
	Rcs    RcService
	// Call Recordings operations.
	RecordingTranscriptions RecordingTranscriptionService
	// Call Recordings operations.
	Recordings RecordingService
	// Regions
	Regions RegionService
	// Regulatory Requirements
	RegulatoryRequirements RegulatoryRequirementService
	Reports                ReportService
	SpeechToText           SpeechToTextService
	// Requirement Groups
	RequirementGroups RequirementGroupService
	// Types of requirements for international numbers and porting orders
	RequirementTypes RequirementTypeService
	// Requirements for international numbers and porting orders
	Requirements RequirementService
	// Rooms Compositions operations.
	RoomCompositions RoomCompositionService
	// Rooms Participants operations.
	RoomParticipants RoomParticipantService
	// Rooms Recordings operations.
	RoomRecordings RoomRecordingService
	// Rooms operations.
	Rooms RoomService
	// Observability into Telnyx platform stability and performance.
	Seti SetiService
	// Short codes
	ShortCodes ShortCodeService
	// SIM Cards operations
	SimCardDataUsageNotifications SimCardDataUsageNotificationService
	// SIM Card Groups operations
	SimCardGroups SimCardGroupService
	// SIM Card Orders operations
	SimCardOrderPreview SimCardOrderPreviewService
	// SIM Card Orders operations
	SimCardOrders SimCardOrderService
	// SIM Cards operations
	SimCards SimCardService
	// SIPREC connectors configuration.
	SiprecConnectors SiprecConnectorService
	// Migrate data from an external provider into Telnyx Cloud Storage
	Storage         StorageService
	SubNumberOrders SubNumberOrderService
	// Number orders
	SubNumberOrdersReport SubNumberOrdersReportService
	TelephonyCredentials  TelephonyCredentialService
	// TeXML REST Commands
	Texml TexmlService
	// TeXML Applications operations
	TexmlApplications TexmlApplicationService
	// Text to speech streaming command operations
	TextToSpeech TextToSpeechService
	// Usage data reporting across Telnyx products
	UsageReports UsageReportService
	// Operations for working with UserAddress records. UserAddress records are stored
	// addresses that users can use for non-emergency-calling purposes, such as for
	// shipping addresses for orders of wireless SIMs (or other physical items). They
	// cannot be used for emergency calling and are distinct from Address records,
	// which are used on phone numbers.
	UserAddresses UserAddressService
	// User-defined tags for Telnyx resources
	UserTags UserTagService
	// Two factor authentication API
	Verifications VerificationService
	// Verified Numbers operations
	VerifiedNumbers VerifiedNumberService
	// Two factor authentication API
	VerifyProfiles VerifyProfileService
	// Virtual Cross Connect operations
	VirtualCrossConnects VirtualCrossConnectService
	// Virtual Cross Connect operations
	VirtualCrossConnectsCoverage VirtualCrossConnectsCoverageService
	// Webhooks operations
	WebhookDeliveries WebhookDeliveryService
	// WireGuard Interface operations
	WireguardInterfaces WireguardInterfaceService
	// WireGuard Interface operations
	WireguardPeers WireguardPeerService
	// Regions for wireless services
	Wireless WirelessService
	// Wireless Blocklists operations
	WirelessBlocklistValues WirelessBlocklistValueService
	// Wireless Blocklists operations
	WirelessBlocklists WirelessBlocklistService
	WellKnown          WellKnownService
	// Inexplicit number orders for bulk purchasing without specifying exact numbers
	InexplicitNumberOrders InexplicitNumberOrderService
	// Mobile phone number operations
	MobilePhoneNumbers MobilePhoneNumberService
	// Mobile voice connection operations
	MobileVoiceConnections  MobileVoiceConnectionService
	Messaging10dlc          Messaging10dlcService
	Organizations           OrganizationService
	AlphanumericSenderIDs   AlphanumericSenderIDService
	MessagingProfileMetrics MessagingProfileMetricService
	// Analyze voice AI sessions, costs, and event hierarchies across Telnyx products.
	SessionAnalysis SessionAnalysisService
	Whatsapp        WhatsappService
	// Manage Whatsapp message templates
	WhatsappMessageTemplates WhatsappMessageTemplateService
	X402                     X402Service
	// Capture and manage voice identities as clones for use in text-to-speech
	// synthesis.
	VoiceClones VoiceCloneService
	// Create and manage AI-generated voice designs using natural language prompts.
	VoiceDesigns VoiceDesignService
	// Traffic Policy Profiles operations
	TrafficPolicyProfiles TrafficPolicyProfileService
	// Manage the legal-entity record that owns your DIRs and phone numbers.
	Enterprises EnterpriseService
	Reputation  ReputationService
	// Accept and review the Branded Calling and Phone Number Reputation terms of
	// service.
	TermsOfService TermsOfServiceService
	// Manage pronunciation dictionaries for text-to-speech synthesis. Dictionaries
	// contain alias items (text replacement) and phoneme items (IPA pronunciation
	// notation) that control how specific words are spoken.
	PronunciationDicts PronunciationDictService
	// UAC connection operations
	UacConnections UacConnectionService
	// Retrieve raw Voice SDK call report stats payloads for WebRTC call
	// troubleshooting.
	VoiceSDKCallReports VoiceSDKCallReportService
	// Static reference values the API accepts: call reasons, document types, rejection
	// types.
	CallReasons CallReasonService
	Dir         DirService
	// Trademark or impersonation claims filed against your DIR. Customers may contest
	// a claim with supporting evidence.
	InfringementClaims InfringementClaimService
	// Recipient suppression records (`/v2/email_blocks`).
	EmailBlocks  EmailBlockService
	EmailDomains EmailDomainService
	// Retrieve account-level email events and event statistics.
	EmailEvents EmailEventService
	// Create and manage agent inboxes, retrieve inbound messages and threads, and
	// reply to or forward messages.
	EmailInboxes EmailInboxService
	// Send and manage email messages. Legacy `/v2/emails` routes are aliases for these
	// endpoints.
	EmailMessages EmailMessageService
	// Create, list, retrieve, update, delete, and render Liquid email templates.
	EmailTemplates EmailTemplateService
	// Account-wide conversation threads across every inbox, for agents operating many
	// inboxes at once.
	EmailThreads EmailThreadService
	// Named groups and group-scoped suppressions.
	EmailUnsubscribeGroups EmailUnsubscribeGroupService
	// Validate email addresses synchronously or in asynchronous batches.
	EmailValidations     EmailValidationService
	Pricing              PricingService
	WebSearch            WebSearchService
	MeetingSessions      MeetingSessionService
	ExternalRequirements ExternalRequirementService
	// Inspect Stateful Actor types
	Compute ComputeService
	// Noise suppression engines that can be selected when configuring noise
	// suppression on voice connections.
	NoiseSuppressionEngines NoiseSuppressionEngineService
	// Agentic (bot) signup for Telnyx accounts. An AI agent solves a reverse-CAPTCHA
	// challenge designed to be easy for LLMs and hard for humans, registers an
	// account, and signs in by consuming a magic link emailed to the account owner.
	// All endpoints are public and unauthenticated; signup endpoints are additionally
	// gated by the freemium feature flags and per-country availability.
	BotChallenge BotChallengeService
	// Agentic (bot) signup for Telnyx accounts. An AI agent solves a reverse-CAPTCHA
	// challenge designed to be easy for LLMs and hard for humans, registers an
	// account, and signs in by consuming a magic link emailed to the account owner.
	// All endpoints are public and unauthenticated; signup endpoints are additionally
	// gated by the freemium feature flags and per-country availability.
	BotSessions BotSessionService
	// Agentic (bot) signup for Telnyx accounts. An AI agent solves a reverse-CAPTCHA
	// challenge designed to be easy for LLMs and hard for humans, registers an
	// account, and signs in by consuming a magic link emailed to the account owner.
	// All endpoints are public and unauthenticated; signup endpoints are additionally
	// gated by the freemium feature flags and per-country availability.
	BotSignup BotSignupService
	// Machine payment (MPP) account-credit operations. Fund your Telnyx account
	// programmatically from a machine or agent using the Machine Payment Protocol, an
	// HTTP-402 flow settled via Stripe or Tempo.
	MachinePayments MachinePaymentService
	// Daily and monthly spend limits per product. A limit applies to the organization
	// of the authenticated user, or to the user's own account when they belong to no
	// organization; every user of the organization sees and changes the same limits.
	//
	//   - **Periods.** `daily` covers the current UTC day and `monthly` the current UTC
	//     calendar month. The two limits are independent: you can set either, both or
	//     neither.
	//   - **Blocking.** When spend in a period goes above the limit (strictly greater),
	//     the product is blocked until the period ends: 00:00 UTC the next day for
	//     `daily`, 00:00 UTC on the 1st of the next month for `monthly`. A block appears
	//     within about 2 minutes (daily) or 10 minutes (monthly) of the spend being
	//     recorded.
	//   - **Changes apply immediately.** Creating, updating or deleting a limit checks
	//     the period's spend in the same request: raising the limit above the spend, or
	//     removing it, lifts that period's block, and lowering it below the spend blocks
	//     the product at once. The `evaluation` object in the response says what
	//     happened.
	//   - **Supported products.** Today only `inference` supports spend limits. A
	//     blocked account gets HTTP 403 with the error title
	//     `Inference spend limit reached` (code `10039`) on new billable chat
	//     completions, Responses, Anthropic Messages and classification requests;
	//     requests already running finish normally. Take the list of products from the
	//     list operation.
	//   - **API key limits.** For `inference`, a limit can also apply to one API key,
	//     named by `credential_id`: the key's identifier as recorded on usage, never its
	//     secret. When the key's spend goes above its own limit, only that key is
	//     blocked, with the error title `API key spend limit reached` (code `10039`);
	//     the account's other keys keep working. The API key limits of a period cannot
	//     add up to more than the total limit when the total has an amount. Only
	//     language-model requests authenticated with an API key count toward its limit.
	//   - **Limits set by Telnyx.** Telnyx support can also set a limit on your account.
	//     It is listed with `origin: operator` and you can update or delete it like your
	//     own.
	SpendLimits     SpendLimitService
	LlmTokenGateway LlmTokenGatewayService
	// UAC connection operations
	SipRegistrationStatus SipRegistrationStatusService
	// Call information
	DialMetrics DialMetricService
	// Tailscale Subnet Router operations
	TailscaleSubnetRouters TailscaleSubnetRouterService
	// Download screenshots and other artifacts.
	ArtifactDownloads ArtifactDownloadService
	Email             EmailService
	// Routes on a Network that send a CIDR to a next hop, such as a tunnel.
	NetworkRoutes NetworkRouteService
	// Generic payment connector configuration.
	PayConnectors PayConnectorService
	// Tunnels connect a Network to hosts behind a tunnel process within the user's
	// network.
	Tunnels TunnelService
	// Read and update the authenticated user's profile and data locality.
	UserProfile   UserProfileService
	AgentGateways AgentGatewayService
	// Connect calendars and manage automatic meeting joins.
	CalendarConnections CalendarConnectionService
	MeetingBot          MeetingBotService
	// DNS servers resolve private names and forward queries through a Network.
	DNSServers DNSServerService
	Iam        IamService
	// Register and manage speech-to-text (STT) engines you publish, and find the
	// public engines other organizations published, so an AI Assistant, TeXML, Call
	// Control or a WebSocket session can transcribe with one, using your own key for
	// it, instead of a Telnyx-integrated vendor.
	SttIntegrations SttIntegrationService
	// Detect the Telnyx text-to-speech watermark in audio.
	AudioWatermarkDetections AudioWatermarkDetectionService
	// Push and import events, and their signed webhook delivery.
	AgentRepos AgentRepoService
	// Manage the customer-owned Google Meet and Teams accounts that signed-in bots
	// join as.
	MeetingBotLoginGroups MeetingBotLoginGroupService
	// Store reusable reference recordings and clone them with any voice clone provider
	// and model.
	VoiceSamples VoiceSampleService
}

// DefaultClientOptions read from the environment (TELNYX_API_KEY,
// TELNYX_PUBLIC_KEY, TELNYX_CLIENT_ID, TELNYX_CLIENT_SECRET, TELNYX_BASE_URL).
// This should be used to initialize new clients.
func DefaultClientOptions() []option.RequestOption {
	defaults := []option.RequestOption{option.WithHTTPClient(defaultHTTPClient()), option.WithEnvironmentProduction()}
	if o, ok := os.LookupEnv("TELNYX_BASE_URL"); ok {
		defaults = append(defaults, option.WithBaseURL(o))
	}
	if o, ok := os.LookupEnv("TELNYX_API_KEY"); ok {
		defaults = append(defaults, option.WithAPIKey(o))
	}
	if o, ok := os.LookupEnv("TELNYX_PUBLIC_KEY"); ok {
		defaults = append(defaults, option.WithPublicKey(o))
	}
	if o, ok := os.LookupEnv("TELNYX_CLIENT_ID"); ok {
		defaults = append(defaults, option.WithClientID(o))
	}
	if o, ok := os.LookupEnv("TELNYX_CLIENT_SECRET"); ok {
		defaults = append(defaults, option.WithClientSecret(o))
	}
	if o, ok := os.LookupEnv("TELNYX_CUSTOM_HEADERS"); ok {
		for _, line := range strings.Split(o, "\n") {
			colon := strings.Index(line, ":")
			if colon >= 0 {
				defaults = append(defaults, option.WithHeader(strings.TrimSpace(line[:colon]), strings.TrimSpace(line[colon+1:])))
			}
		}
	}
	return defaults
}

// NewClient generates a new client with the default option read from the
// environment (TELNYX_API_KEY, TELNYX_PUBLIC_KEY, TELNYX_CLIENT_ID,
// TELNYX_CLIENT_SECRET, TELNYX_BASE_URL). The option passed in as arguments are
// applied after these default arguments, and all option will be passed down to the
// services and requests that this client makes.
func NewClient(opts ...option.RequestOption) (r Client) {
	opts = append(DefaultClientOptions(), opts...)

	r = Client{Options: opts}

	r.BrowserSessions = NewBrowserSessionService(opts...)
	r.Legacy = NewLegacyService(opts...)
	r.OAuth = NewOAuthService(opts...)
	r.OAuthClients = NewOAuthClientService(opts...)
	r.OAuthGrants = NewOAuthGrantService(opts...)
	r.Webhooks = NewWebhookService(opts...)
	r.AccessIPAddress = NewAccessIPAddressService(opts...)
	r.AccessIPRanges = NewAccessIPRangeService(opts...)
	r.Actions = NewActionService(opts...)
	r.Addresses = NewAddressService(opts...)
	r.AdvancedOrders = NewAdvancedOrderService(opts...)
	r.AI = NewAIService(opts...)
	r.AuditEvents = NewAuditEventService(opts...)
	r.AuthenticationProviders = NewAuthenticationProviderService(opts...)
	r.AvailablePhoneNumberBlocks = NewAvailablePhoneNumberBlockService(opts...)
	r.AvailablePhoneNumbers = NewAvailablePhoneNumberService(opts...)
	r.Balance = NewBalanceService(opts...)
	r.BillingGroups = NewBillingGroupService(opts...)
	r.BulkSimCardActions = NewBulkSimCardActionService(opts...)
	r.BundlePricing = NewBundlePricingService(opts...)
	r.CallControlApplications = NewCallControlApplicationService(opts...)
	r.CallEvents = NewCallEventService(opts...)
	r.Calls = NewCallService(opts...)
	r.ChannelZones = NewChannelZoneService(opts...)
	r.ChargesBreakdown = NewChargesBreakdownService(opts...)
	r.ChargesSummary = NewChargesSummaryService(opts...)
	r.Comments = NewCommentService(opts...)
	r.Conferences = NewConferenceService(opts...)
	r.Connections = NewConnectionService(opts...)
	r.CountryCoverage = NewCountryCoverageService(opts...)
	r.CredentialConnections = NewCredentialConnectionService(opts...)
	r.CustomStorageCredentials = NewCustomStorageCredentialService(opts...)
	r.CustomerServiceRecords = NewCustomerServiceRecordService(opts...)
	r.DetailRecords = NewDetailRecordService(opts...)
	r.DialogflowConnections = NewDialogflowConnectionService(opts...)
	r.DocumentLinks = NewDocumentLinkService(opts...)
	r.Documents = NewDocumentService(opts...)
	r.DynamicEmergencyAddresses = NewDynamicEmergencyAddressService(opts...)
	r.DynamicEmergencyEndpoints = NewDynamicEmergencyEndpointService(opts...)
	r.ExternalConnections = NewExternalConnectionService(opts...)
	r.FaxApplications = NewFaxApplicationService(opts...)
	r.Faxes = NewFaxService(opts...)
	r.FqdnConnections = NewFqdnConnectionService(opts...)
	r.Fqdns = NewFqdnService(opts...)
	r.GlobalIPAllowedPorts = NewGlobalIPAllowedPortService(opts...)
	r.GlobalIPAssignments = NewGlobalIPAssignmentService(opts...)
	r.GlobalIPAssignmentsUsage = NewGlobalIPAssignmentsUsageService(opts...)
	r.GlobalIPHealthCheckTypes = NewGlobalIPHealthCheckTypeService(opts...)
	r.GlobalIPHealthChecks = NewGlobalIPHealthCheckService(opts...)
	r.GlobalIPLatency = NewGlobalIPLatencyService(opts...)
	r.GlobalIPProtocols = NewGlobalIPProtocolService(opts...)
	r.GlobalIPs = NewGlobalIPService(opts...)
	r.InboundChannels = NewInboundChannelService(opts...)
	r.IntegrationSecrets = NewIntegrationSecretService(opts...)
	r.InventoryCoverage = NewInventoryCoverageService(opts...)
	r.Invoices = NewInvoiceService(opts...)
	r.IPConnections = NewIPConnectionService(opts...)
	r.IPs = NewIPService(opts...)
	r.LedgerBillingGroupReports = NewLedgerBillingGroupReportService(opts...)
	r.List = NewListService(opts...)
	r.ManagedAccounts = NewManagedAccountService(opts...)
	r.Media = NewMediaService(opts...)
	r.Messages = NewMessageService(opts...)
	r.Messaging = NewMessagingService(opts...)
	r.MessagingHostedNumberOrders = NewMessagingHostedNumberOrderService(opts...)
	r.MessagingHostedNumbers = NewMessagingHostedNumberService(opts...)
	r.MessagingNumbersBulkUpdates = NewMessagingNumbersBulkUpdateService(opts...)
	r.MessagingOptouts = NewMessagingOptoutService(opts...)
	r.MessagingProfiles = NewMessagingProfileService(opts...)
	r.MessagingTollfree = NewMessagingTollfreeService(opts...)
	r.MessagingURLDomains = NewMessagingURLDomainService(opts...)
	r.MobileNetworkOperators = NewMobileNetworkOperatorService(opts...)
	r.MobilePushCredentials = NewMobilePushCredentialService(opts...)
	r.NetworkCoverage = NewNetworkCoverageService(opts...)
	r.Networks = NewNetworkService(opts...)
	r.NotificationChannels = NewNotificationChannelService(opts...)
	r.NotificationEventConditions = NewNotificationEventConditionService(opts...)
	r.NotificationEvents = NewNotificationEventService(opts...)
	r.NotificationProfiles = NewNotificationProfileService(opts...)
	r.NotificationSettings = NewNotificationSettingService(opts...)
	r.NumberBlockOrders = NewNumberBlockOrderService(opts...)
	r.NumberLookup = NewNumberLookupService(opts...)
	r.NumberOrderPhoneNumbers = NewNumberOrderPhoneNumberService(opts...)
	r.NumberOrders = NewNumberOrderService(opts...)
	r.NumberReservations = NewNumberReservationService(opts...)
	r.NumbersFeatures = NewNumbersFeatureService(opts...)
	r.OperatorConnect = NewOperatorConnectService(opts...)
	r.OtaUpdates = NewOtaUpdateService(opts...)
	r.OutboundVoiceProfiles = NewOutboundVoiceProfileService(opts...)
	r.Payment = NewPaymentService(opts...)
	r.PhoneNumberBlocks = NewPhoneNumberBlockService(opts...)
	r.PhoneNumbers = NewPhoneNumberService(opts...)
	r.PhoneNumbersRegulatoryRequirements = NewPhoneNumbersRegulatoryRequirementService(opts...)
	r.PortabilityChecks = NewPortabilityCheckService(opts...)
	r.Porting = NewPortingService(opts...)
	r.PortingOrders = NewPortingOrderService(opts...)
	r.PortingPhoneNumbers = NewPortingPhoneNumberService(opts...)
	r.Portouts = NewPortoutService(opts...)
	r.PrivateWirelessGateways = NewPrivateWirelessGatewayService(opts...)
	r.PublicInternetGateways = NewPublicInternetGatewayService(opts...)
	r.Queues = NewQueueService(opts...)
	r.Rcs = NewRcService(opts...)
	r.RecordingTranscriptions = NewRecordingTranscriptionService(opts...)
	r.Recordings = NewRecordingService(opts...)
	r.Regions = NewRegionService(opts...)
	r.RegulatoryRequirements = NewRegulatoryRequirementService(opts...)
	r.Reports = NewReportService(opts...)
	r.SpeechToText = NewSpeechToTextService(opts...)
	r.RequirementGroups = NewRequirementGroupService(opts...)
	r.RequirementTypes = NewRequirementTypeService(opts...)
	r.Requirements = NewRequirementService(opts...)
	r.RoomCompositions = NewRoomCompositionService(opts...)
	r.RoomParticipants = NewRoomParticipantService(opts...)
	r.RoomRecordings = NewRoomRecordingService(opts...)
	r.Rooms = NewRoomService(opts...)
	r.Seti = NewSetiService(opts...)
	r.ShortCodes = NewShortCodeService(opts...)
	r.SimCardDataUsageNotifications = NewSimCardDataUsageNotificationService(opts...)
	r.SimCardGroups = NewSimCardGroupService(opts...)
	r.SimCardOrderPreview = NewSimCardOrderPreviewService(opts...)
	r.SimCardOrders = NewSimCardOrderService(opts...)
	r.SimCards = NewSimCardService(opts...)
	r.SiprecConnectors = NewSiprecConnectorService(opts...)
	r.Storage = NewStorageService(opts...)
	r.SubNumberOrders = NewSubNumberOrderService(opts...)
	r.SubNumberOrdersReport = NewSubNumberOrdersReportService(opts...)
	r.TelephonyCredentials = NewTelephonyCredentialService(opts...)
	r.Texml = NewTexmlService(opts...)
	r.TexmlApplications = NewTexmlApplicationService(opts...)
	r.TextToSpeech = NewTextToSpeechService(opts...)
	r.UsageReports = NewUsageReportService(opts...)
	r.UserAddresses = NewUserAddressService(opts...)
	r.UserTags = NewUserTagService(opts...)
	r.Verifications = NewVerificationService(opts...)
	r.VerifiedNumbers = NewVerifiedNumberService(opts...)
	r.VerifyProfiles = NewVerifyProfileService(opts...)
	r.VirtualCrossConnects = NewVirtualCrossConnectService(opts...)
	r.VirtualCrossConnectsCoverage = NewVirtualCrossConnectsCoverageService(opts...)
	r.WebhookDeliveries = NewWebhookDeliveryService(opts...)
	r.WireguardInterfaces = NewWireguardInterfaceService(opts...)
	r.WireguardPeers = NewWireguardPeerService(opts...)
	r.Wireless = NewWirelessService(opts...)
	r.WirelessBlocklistValues = NewWirelessBlocklistValueService(opts...)
	r.WirelessBlocklists = NewWirelessBlocklistService(opts...)
	r.WellKnown = NewWellKnownService(opts...)
	r.InexplicitNumberOrders = NewInexplicitNumberOrderService(opts...)
	r.MobilePhoneNumbers = NewMobilePhoneNumberService(opts...)
	r.MobileVoiceConnections = NewMobileVoiceConnectionService(opts...)
	r.Messaging10dlc = NewMessaging10dlcService(opts...)
	r.Organizations = NewOrganizationService(opts...)
	r.AlphanumericSenderIDs = NewAlphanumericSenderIDService(opts...)
	r.MessagingProfileMetrics = NewMessagingProfileMetricService(opts...)
	r.SessionAnalysis = NewSessionAnalysisService(opts...)
	r.Whatsapp = NewWhatsappService(opts...)
	r.WhatsappMessageTemplates = NewWhatsappMessageTemplateService(opts...)
	r.X402 = NewX402Service(opts...)
	r.VoiceClones = NewVoiceCloneService(opts...)
	r.VoiceDesigns = NewVoiceDesignService(opts...)
	r.TrafficPolicyProfiles = NewTrafficPolicyProfileService(opts...)
	r.Enterprises = NewEnterpriseService(opts...)
	r.Reputation = NewReputationService(opts...)
	r.TermsOfService = NewTermsOfServiceService(opts...)
	r.PronunciationDicts = NewPronunciationDictService(opts...)
	r.UacConnections = NewUacConnectionService(opts...)
	r.VoiceSDKCallReports = NewVoiceSDKCallReportService(opts...)
	r.CallReasons = NewCallReasonService(opts...)
	r.Dir = NewDirService(opts...)
	r.InfringementClaims = NewInfringementClaimService(opts...)
	r.EmailBlocks = NewEmailBlockService(opts...)
	r.EmailDomains = NewEmailDomainService(opts...)
	r.EmailEvents = NewEmailEventService(opts...)
	r.EmailInboxes = NewEmailInboxService(opts...)
	r.EmailMessages = NewEmailMessageService(opts...)
	r.EmailTemplates = NewEmailTemplateService(opts...)
	r.EmailThreads = NewEmailThreadService(opts...)
	r.EmailUnsubscribeGroups = NewEmailUnsubscribeGroupService(opts...)
	r.EmailValidations = NewEmailValidationService(opts...)
	r.Pricing = NewPricingService(opts...)
	r.WebSearch = NewWebSearchService(opts...)
	r.MeetingSessions = NewMeetingSessionService(opts...)
	r.ExternalRequirements = NewExternalRequirementService(opts...)
	r.Compute = NewComputeService(opts...)
	r.NoiseSuppressionEngines = NewNoiseSuppressionEngineService(opts...)
	r.BotChallenge = NewBotChallengeService(opts...)
	r.BotSessions = NewBotSessionService(opts...)
	r.BotSignup = NewBotSignupService(opts...)
	r.MachinePayments = NewMachinePaymentService(opts...)
	r.SpendLimits = NewSpendLimitService(opts...)
	r.LlmTokenGateway = NewLlmTokenGatewayService(opts...)
	r.SipRegistrationStatus = NewSipRegistrationStatusService(opts...)
	r.DialMetrics = NewDialMetricService(opts...)
	r.TailscaleSubnetRouters = NewTailscaleSubnetRouterService(opts...)
	r.ArtifactDownloads = NewArtifactDownloadService(opts...)
	r.Email = NewEmailService(opts...)
	r.NetworkRoutes = NewNetworkRouteService(opts...)
	r.PayConnectors = NewPayConnectorService(opts...)
	r.Tunnels = NewTunnelService(opts...)
	r.UserProfile = NewUserProfileService(opts...)
	r.AgentGateways = NewAgentGatewayService(opts...)
	r.CalendarConnections = NewCalendarConnectionService(opts...)
	r.MeetingBot = NewMeetingBotService(opts...)
	r.DNSServers = NewDNSServerService(opts...)
	r.Iam = NewIamService(opts...)
	r.SttIntegrations = NewSttIntegrationService(opts...)
	r.AudioWatermarkDetections = NewAudioWatermarkDetectionService(opts...)
	r.AgentRepos = NewAgentRepoService(opts...)
	r.MeetingBotLoginGroups = NewMeetingBotLoginGroupService(opts...)
	r.VoiceSamples = NewVoiceSampleService(opts...)

	return
}

// Execute makes a request with the given context, method, URL, request params,
// response, and request options. This is useful for hitting undocumented endpoints
// while retaining the base URL, auth, retries, and other options from the client.
//
// If a byte slice or an [io.Reader] is supplied to params, it will be used as-is
// for the request body.
//
// The params is by default serialized into the body using [encoding/json]. If your
// type implements a MarshalJSON function, it will be used instead to serialize the
// request. If a URLQuery method is implemented, the returned [url.Values] will be
// used as query strings to the url.
//
// If your params struct uses [param.Field], you must provide either [MarshalJSON],
// [URLQuery], and/or [MarshalForm] functions. It is undefined behavior to use a
// struct uses [param.Field] without specifying how it is serialized.
//
// Any "…Params" object defined in this library can be used as the request
// argument. Note that 'path' arguments will not be forwarded into the url.
//
// The response body will be deserialized into the res variable, depending on its
// type:
//
//   - A pointer to a [*http.Response] is populated by the raw response.
//   - A pointer to a byte array will be populated with the contents of the request
//     body.
//   - A pointer to any other type uses this library's default JSON decoding, which
//     respects UnmarshalJSON if it is defined on the type.
//   - A nil value will not read the response body.
//
// For even greater flexibility, see [option.WithResponseInto] and
// [option.WithResponseBodyInto].
func (r *Client) Execute(ctx context.Context, method string, path string, params any, res any, opts ...option.RequestOption) error {
	opts = slices.Concat(r.Options, opts)
	return requestconfig.ExecuteNewRequest(ctx, method, path, params, res, opts...)
}

// Get makes a GET request with the given URL, params, and optionally deserializes
// to a response. See [Execute] documentation on the params and response.
func (r *Client) Get(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodGet, path, params, res, opts...)
}

// Post makes a POST request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Post(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPost, path, params, res, opts...)
}

// Put makes a PUT request with the given URL, params, and optionally deserializes
// to a response. See [Execute] documentation on the params and response.
func (r *Client) Put(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPut, path, params, res, opts...)
}

// Patch makes a PATCH request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Patch(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPatch, path, params, res, opts...)
}

// Delete makes a DELETE request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Delete(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodDelete, path, params, res, opts...)
}
