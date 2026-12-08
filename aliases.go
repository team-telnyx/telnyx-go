// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"github.com/team-telnyx/telnyx-go/v4/internal/apierror"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/shared"
)

// aliased to make [param.APIUnion] private when embedding
type paramUnion = param.APIUnion

// aliased to make [param.APIObject] private when embedding
type paramObj = param.APIObject

type Error = apierror.Error

// This is an alias to an internal type.
type APIError = shared.APIError

// This is an alias to an internal type.
type APIErrorSource = shared.APIErrorSource

// This is an alias to an internal type.
type AvailablePhoneNumbersMetadata = shared.AvailablePhoneNumbersMetadata

// This is an alias to an internal type.
type AzureVoiceSettingsParam = shared.AzureVoiceSettingsParam

// Voice settings provider type
//
// This is an alias to an internal type.
type AzureVoiceSettingsType = shared.AzureVoiceSettingsType

// Equals "azure"
const AzureVoiceSettingsTypeAzure = shared.AzureVoiceSettingsTypeAzure

// Audio effect to apply.
//
// This is an alias to an internal type.
type AzureVoiceSettingsEffect = shared.AzureVoiceSettingsEffect

// Equals "eq_car"
const AzureVoiceSettingsEffectEqCar = shared.AzureVoiceSettingsEffectEqCar

// Equals "eq_telecomhp8k"
const AzureVoiceSettingsEffectEqTelecomhp8k = shared.AzureVoiceSettingsEffectEqTelecomhp8k

// Voice gender filter.
//
// This is an alias to an internal type.
type AzureVoiceSettingsGender = shared.AzureVoiceSettingsGender

// Equals "Male"
const AzureVoiceSettingsGenderMale = shared.AzureVoiceSettingsGenderMale

// Equals "Female"
const AzureVoiceSettingsGenderFemale = shared.AzureVoiceSettingsGenderFemale

// This is an alias to an internal type.
type BookAppointmentToolParam = shared.BookAppointmentToolParam

// This is an alias to an internal type.
type BookAppointmentToolType = shared.BookAppointmentToolType

// Equals "book_appointment"
const BookAppointmentToolTypeBookAppointment = shared.BookAppointmentToolTypeBookAppointment

// This is an alias to an internal type.
type BookAppointmentToolParams = shared.BookAppointmentToolParams

// This is an alias to an internal type.
type CallControlBucketIDsParam = shared.CallControlBucketIDsParam

// This is an alias to an internal type.
type CallControlRetrievalToolParam = shared.CallControlRetrievalToolParam

// This is an alias to an internal type.
type CallControlRetrievalToolType = shared.CallControlRetrievalToolType

// Equals "retrieval"
const CallControlRetrievalToolTypeRetrieval = shared.CallControlRetrievalToolTypeRetrieval

// This is an alias to an internal type.
type CheckAvailabilityToolParam = shared.CheckAvailabilityToolParam

// This is an alias to an internal type.
type CheckAvailabilityToolType = shared.CheckAvailabilityToolType

// Equals "check_availability"
const CheckAvailabilityToolTypeCheckAvailability = shared.CheckAvailabilityToolTypeCheckAvailability

// This is an alias to an internal type.
type CheckAvailabilityToolParams = shared.CheckAvailabilityToolParams

// Configuration options for Jitter Buffer. Enables Jitter Buffer for RTP streams
// of SIP Trunking calls. The feature is off unless enabled. You may define min and
// max values in msec for customized buffering behaviors. Larger values add latency
// but tolerate more jitter, while smaller values reduce latency but are more
// sensitive to jitter and reordering.
//
// This is an alias to an internal type.
type ConnectionJitterBuffer = shared.ConnectionJitterBuffer

// Configuration options for Jitter Buffer. Enables Jitter Buffer for RTP streams
// of SIP Trunking calls. The feature is off unless enabled. You may define min and
// max values in msec for customized buffering behaviors. Larger values add latency
// but tolerate more jitter, while smaller values reduce latency but are more
// sensitive to jitter and reordering.
//
// This is an alias to an internal type.
type ConnectionJitterBufferParam = shared.ConnectionJitterBufferParam

// Configuration options for noise suppression. These settings are stored
// regardless of the noise_suppression value, but only take effect when
// noise_suppression is not 'disabled'. If you disable noise suppression and later
// re-enable it, the previously configured settings will be used.
//
// This is an alias to an internal type.
type ConnectionNoiseSuppressionDetails = shared.ConnectionNoiseSuppressionDetails

// The noise suppression engine to use. 'denoiser' is the default engine.
// 'deep_filter_net' and 'deep_filter_net_large' are alternative engines with
// different performance characteristics. Krisp engines ('krisp_viva_tel',
// 'krisp_viva_tel_lite', 'krisp_viva_promodel', 'krisp_viva_ss') provide advanced
// noise suppression capabilities. 'quail_voice_focus' provides Quail-based voice
// focus noise suppression.
//
// This is an alias to an internal type.
type ConnectionNoiseSuppressionDetailsEngine = shared.ConnectionNoiseSuppressionDetailsEngine

// Equals "denoiser"
const ConnectionNoiseSuppressionDetailsEngineDenoiser = shared.ConnectionNoiseSuppressionDetailsEngineDenoiser

// Equals "deep_filter_net"
const ConnectionNoiseSuppressionDetailsEngineDeepFilterNet = shared.ConnectionNoiseSuppressionDetailsEngineDeepFilterNet

// Equals "deep_filter_net_large"
const ConnectionNoiseSuppressionDetailsEngineDeepFilterNetLarge = shared.ConnectionNoiseSuppressionDetailsEngineDeepFilterNetLarge

// Equals "krisp_viva_tel"
const ConnectionNoiseSuppressionDetailsEngineKrispVivaTel = shared.ConnectionNoiseSuppressionDetailsEngineKrispVivaTel

// Equals "krisp_viva_tel_lite"
const ConnectionNoiseSuppressionDetailsEngineKrispVivaTelLite = shared.ConnectionNoiseSuppressionDetailsEngineKrispVivaTelLite

// Equals "krisp_viva_promodel"
const ConnectionNoiseSuppressionDetailsEngineKrispVivaPromodel = shared.ConnectionNoiseSuppressionDetailsEngineKrispVivaPromodel

// Equals "krisp_viva_ss"
const ConnectionNoiseSuppressionDetailsEngineKrispVivaSS = shared.ConnectionNoiseSuppressionDetailsEngineKrispVivaSS

// Equals "quail_voice_focus"
const ConnectionNoiseSuppressionDetailsEngineQuailVoiceFocus = shared.ConnectionNoiseSuppressionDetailsEngineQuailVoiceFocus

// Configuration options for noise suppression. These settings are stored
// regardless of the noise_suppression value, but only take effect when
// noise_suppression is not 'disabled'. If you disable noise suppression and later
// re-enable it, the previously configured settings will be used.
//
// This is an alias to an internal type.
type ConnectionNoiseSuppressionDetailsParam = shared.ConnectionNoiseSuppressionDetailsParam

// This is an alias to an internal type.
type ConnectionsPaginationMeta = shared.ConnectionsPaginationMeta

// This is an alias to an internal type.
type CostInformation = shared.CostInformation

// This is an alias to an internal type.
type Cursor = shared.Cursor

// This is an alias to an internal type.
type DocReqsRequirementType = shared.DocReqsRequirementType

// Specifies objective criteria for acceptance
//
// This is an alias to an internal type.
type DocReqsRequirementTypeAcceptanceCriteria = shared.DocReqsRequirementTypeAcceptanceCriteria

// Defines the type of this requirement type
//
// This is an alias to an internal type.
type DocReqsRequirementTypeType = shared.DocReqsRequirementTypeType

// Equals "document"
const DocReqsRequirementTypeTypeDocument = shared.DocReqsRequirementTypeTypeDocument

// Equals "address"
const DocReqsRequirementTypeTypeAddress = shared.DocReqsRequirementTypeTypeAddress

// Equals "textual"
const DocReqsRequirementTypeTypeTextual = shared.DocReqsRequirementTypeTypeTextual

// This is an alias to an internal type.
type Feature = shared.Feature

// This is an alias to an internal type.
type HostedNumber = shared.HostedNumber

// This is an alias to an internal type.
type HostedNumberStatus = shared.HostedNumberStatus

// Equals "deleted"
const HostedNumberStatusDeleted = shared.HostedNumberStatusDeleted

// Equals "failed"
const HostedNumberStatusFailed = shared.HostedNumberStatusFailed

// Equals "failed_activation"
const HostedNumberStatusFailedActivation = shared.HostedNumberStatusFailedActivation

// Equals "failed_carrier_rejected"
const HostedNumberStatusFailedCarrierRejected = shared.HostedNumberStatusFailedCarrierRejected

// Equals "failed_ineligible_carrier"
const HostedNumberStatusFailedIneligibleCarrier = shared.HostedNumberStatusFailedIneligibleCarrier

// Equals "failed_number_already_hosted"
const HostedNumberStatusFailedNumberAlreadyHosted = shared.HostedNumberStatusFailedNumberAlreadyHosted

// Equals "failed_number_not_found"
const HostedNumberStatusFailedNumberNotFound = shared.HostedNumberStatusFailedNumberNotFound

// Equals "failed_ownership_verification"
const HostedNumberStatusFailedOwnershipVerification = shared.HostedNumberStatusFailedOwnershipVerification

// Equals "failed_timeout"
const HostedNumberStatusFailedTimeout = shared.HostedNumberStatusFailedTimeout

// Equals "pending"
const HostedNumberStatusPending = shared.HostedNumberStatusPending

// Equals "provisioning"
const HostedNumberStatusProvisioning = shared.HostedNumberStatusProvisioning

// Equals "successful"
const HostedNumberStatusSuccessful = shared.HostedNumberStatusSuccessful

// This is an alias to an internal type.
type InworldVoiceSettingsParam = shared.InworldVoiceSettingsParam

// Voice settings provider type
//
// This is an alias to an internal type.
type InworldVoiceSettingsType = shared.InworldVoiceSettingsType

// Equals "inworld"
const InworldVoiceSettingsTypeInworld = shared.InworldVoiceSettingsTypeInworld

// Controls the expressiveness and consistency of the Inworld `TTS2` model's speech
// synthesis. `STABLE` favors consistent, predictable output, `CREATIVE` allows
// more expressive variation, and `BALANCED` sits in between. Optional and only
// supported by `TTS2`; when omitted, the provider default applies.
//
// This is an alias to an internal type.
type InworldVoiceSettingsDeliveryMode = shared.InworldVoiceSettingsDeliveryMode

// Equals "STABLE"
const InworldVoiceSettingsDeliveryModeStable = shared.InworldVoiceSettingsDeliveryModeStable

// Equals "BALANCED"
const InworldVoiceSettingsDeliveryModeBalanced = shared.InworldVoiceSettingsDeliveryModeBalanced

// Equals "CREATIVE"
const InworldVoiceSettingsDeliveryModeCreative = shared.InworldVoiceSettingsDeliveryModeCreative

// The set of features available for a specific messaging use case (SMS or MMS).
// Features can vary depending on the characteristics the phone number, as well as
// its current product configuration.
//
// This is an alias to an internal type.
type MessagingFeatureSet = shared.MessagingFeatureSet

// This is an alias to an internal type.
type MessagingHostedNumberOrder = shared.MessagingHostedNumberOrder

// This is an alias to an internal type.
type MessagingHostedNumberOrderStatus = shared.MessagingHostedNumberOrderStatus

// Equals "carrier_rejected"
const MessagingHostedNumberOrderStatusCarrierRejected = shared.MessagingHostedNumberOrderStatusCarrierRejected

// Equals "compliance_review_failed"
const MessagingHostedNumberOrderStatusComplianceReviewFailed = shared.MessagingHostedNumberOrderStatusComplianceReviewFailed

// Equals "deleted"
const MessagingHostedNumberOrderStatusDeleted = shared.MessagingHostedNumberOrderStatusDeleted

// Equals "failed"
const MessagingHostedNumberOrderStatusFailed = shared.MessagingHostedNumberOrderStatusFailed

// Equals "incomplete_documentation"
const MessagingHostedNumberOrderStatusIncompleteDocumentation = shared.MessagingHostedNumberOrderStatusIncompleteDocumentation

// Equals "incorrect_billing_information"
const MessagingHostedNumberOrderStatusIncorrectBillingInformation = shared.MessagingHostedNumberOrderStatusIncorrectBillingInformation

// Equals "ineligible_carrier"
const MessagingHostedNumberOrderStatusIneligibleCarrier = shared.MessagingHostedNumberOrderStatusIneligibleCarrier

// Equals "loa_file_invalid"
const MessagingHostedNumberOrderStatusLoaFileInvalid = shared.MessagingHostedNumberOrderStatusLoaFileInvalid

// Equals "loa_file_successful"
const MessagingHostedNumberOrderStatusLoaFileSuccessful = shared.MessagingHostedNumberOrderStatusLoaFileSuccessful

// Equals "pending"
const MessagingHostedNumberOrderStatusPending = shared.MessagingHostedNumberOrderStatusPending

// Equals "provisioning"
const MessagingHostedNumberOrderStatusProvisioning = shared.MessagingHostedNumberOrderStatusProvisioning

// Equals "successful"
const MessagingHostedNumberOrderStatusSuccessful = shared.MessagingHostedNumberOrderStatusSuccessful

// This is an alias to an internal type.
type MessagingPaginationMeta = shared.MessagingPaginationMeta

// This is an alias to an internal type.
type Metadata = shared.Metadata

// This is an alias to an internal type.
type MinimaxVoiceSettingsParam = shared.MinimaxVoiceSettingsParam

// Voice settings provider type
//
// This is an alias to an internal type.
type MinimaxVoiceSettingsType = shared.MinimaxVoiceSettingsType

// Equals "minimax"
const MinimaxVoiceSettingsTypeMinimax = shared.MinimaxVoiceSettingsTypeMinimax

// Enhances recognition for specific languages and dialects during MiniMax TTS
// synthesis. Default is null (no boost). Set to 'auto' for automatic language
// detection.
//
// This is an alias to an internal type.
type MinimaxVoiceSettingsLanguageBoost = shared.MinimaxVoiceSettingsLanguageBoost

// Equals "auto"
const MinimaxVoiceSettingsLanguageBoostAuto = shared.MinimaxVoiceSettingsLanguageBoostAuto

// Equals "Chinese"
const MinimaxVoiceSettingsLanguageBoostChinese = shared.MinimaxVoiceSettingsLanguageBoostChinese

// Equals "Chinese,Yue"
const MinimaxVoiceSettingsLanguageBoostChineseYue = shared.MinimaxVoiceSettingsLanguageBoostChineseYue

// Equals "English"
const MinimaxVoiceSettingsLanguageBoostEnglish = shared.MinimaxVoiceSettingsLanguageBoostEnglish

// Equals "Arabic"
const MinimaxVoiceSettingsLanguageBoostArabic = shared.MinimaxVoiceSettingsLanguageBoostArabic

// Equals "Russian"
const MinimaxVoiceSettingsLanguageBoostRussian = shared.MinimaxVoiceSettingsLanguageBoostRussian

// Equals "Spanish"
const MinimaxVoiceSettingsLanguageBoostSpanish = shared.MinimaxVoiceSettingsLanguageBoostSpanish

// Equals "French"
const MinimaxVoiceSettingsLanguageBoostFrench = shared.MinimaxVoiceSettingsLanguageBoostFrench

// Equals "Portuguese"
const MinimaxVoiceSettingsLanguageBoostPortuguese = shared.MinimaxVoiceSettingsLanguageBoostPortuguese

// Equals "German"
const MinimaxVoiceSettingsLanguageBoostGerman = shared.MinimaxVoiceSettingsLanguageBoostGerman

// Equals "Turkish"
const MinimaxVoiceSettingsLanguageBoostTurkish = shared.MinimaxVoiceSettingsLanguageBoostTurkish

// Equals "Dutch"
const MinimaxVoiceSettingsLanguageBoostDutch = shared.MinimaxVoiceSettingsLanguageBoostDutch

// Equals "Ukrainian"
const MinimaxVoiceSettingsLanguageBoostUkrainian = shared.MinimaxVoiceSettingsLanguageBoostUkrainian

// Equals "Vietnamese"
const MinimaxVoiceSettingsLanguageBoostVietnamese = shared.MinimaxVoiceSettingsLanguageBoostVietnamese

// Equals "Indonesian"
const MinimaxVoiceSettingsLanguageBoostIndonesian = shared.MinimaxVoiceSettingsLanguageBoostIndonesian

// Equals "Japanese"
const MinimaxVoiceSettingsLanguageBoostJapanese = shared.MinimaxVoiceSettingsLanguageBoostJapanese

// Equals "Italian"
const MinimaxVoiceSettingsLanguageBoostItalian = shared.MinimaxVoiceSettingsLanguageBoostItalian

// Equals "Korean"
const MinimaxVoiceSettingsLanguageBoostKorean = shared.MinimaxVoiceSettingsLanguageBoostKorean

// Equals "Thai"
const MinimaxVoiceSettingsLanguageBoostThai = shared.MinimaxVoiceSettingsLanguageBoostThai

// Equals "Polish"
const MinimaxVoiceSettingsLanguageBoostPolish = shared.MinimaxVoiceSettingsLanguageBoostPolish

// Equals "Romanian"
const MinimaxVoiceSettingsLanguageBoostRomanian = shared.MinimaxVoiceSettingsLanguageBoostRomanian

// Equals "Greek"
const MinimaxVoiceSettingsLanguageBoostGreek = shared.MinimaxVoiceSettingsLanguageBoostGreek

// Equals "Czech"
const MinimaxVoiceSettingsLanguageBoostCzech = shared.MinimaxVoiceSettingsLanguageBoostCzech

// Equals "Finnish"
const MinimaxVoiceSettingsLanguageBoostFinnish = shared.MinimaxVoiceSettingsLanguageBoostFinnish

// Equals "Hindi"
const MinimaxVoiceSettingsLanguageBoostHindi = shared.MinimaxVoiceSettingsLanguageBoostHindi

// Equals "Bulgarian"
const MinimaxVoiceSettingsLanguageBoostBulgarian = shared.MinimaxVoiceSettingsLanguageBoostBulgarian

// Equals "Danish"
const MinimaxVoiceSettingsLanguageBoostDanish = shared.MinimaxVoiceSettingsLanguageBoostDanish

// Equals "Hebrew"
const MinimaxVoiceSettingsLanguageBoostHebrew = shared.MinimaxVoiceSettingsLanguageBoostHebrew

// Equals "Malay"
const MinimaxVoiceSettingsLanguageBoostMalay = shared.MinimaxVoiceSettingsLanguageBoostMalay

// Equals "Persian"
const MinimaxVoiceSettingsLanguageBoostPersian = shared.MinimaxVoiceSettingsLanguageBoostPersian

// Equals "Slovak"
const MinimaxVoiceSettingsLanguageBoostSlovak = shared.MinimaxVoiceSettingsLanguageBoostSlovak

// Equals "Swedish"
const MinimaxVoiceSettingsLanguageBoostSwedish = shared.MinimaxVoiceSettingsLanguageBoostSwedish

// Equals "Croatian"
const MinimaxVoiceSettingsLanguageBoostCroatian = shared.MinimaxVoiceSettingsLanguageBoostCroatian

// Equals "Filipino"
const MinimaxVoiceSettingsLanguageBoostFilipino = shared.MinimaxVoiceSettingsLanguageBoostFilipino

// Equals "Hungarian"
const MinimaxVoiceSettingsLanguageBoostHungarian = shared.MinimaxVoiceSettingsLanguageBoostHungarian

// Equals "Norwegian"
const MinimaxVoiceSettingsLanguageBoostNorwegian = shared.MinimaxVoiceSettingsLanguageBoostNorwegian

// Equals "Slovenian"
const MinimaxVoiceSettingsLanguageBoostSlovenian = shared.MinimaxVoiceSettingsLanguageBoostSlovenian

// Equals "Catalan"
const MinimaxVoiceSettingsLanguageBoostCatalan = shared.MinimaxVoiceSettingsLanguageBoostCatalan

// Equals "Nynorsk"
const MinimaxVoiceSettingsLanguageBoostNynorsk = shared.MinimaxVoiceSettingsLanguageBoostNynorsk

// Equals "Tamil"
const MinimaxVoiceSettingsLanguageBoostTamil = shared.MinimaxVoiceSettingsLanguageBoostTamil

// Equals "Afrikaans"
const MinimaxVoiceSettingsLanguageBoostAfrikaans = shared.MinimaxVoiceSettingsLanguageBoostAfrikaans

// High level health metrics about the number and it's messaging sending patterns.
//
// This is an alias to an internal type.
type NumberHealthMetrics = shared.NumberHealthMetrics

// This is an alias to an internal type.
type PhoneNumberWithMessagingSettings = shared.PhoneNumberWithMessagingSettings

// This is an alias to an internal type.
type PhoneNumberWithMessagingSettingsFeatures = shared.PhoneNumberWithMessagingSettingsFeatures

// Identifies the type of the resource.
//
// This is an alias to an internal type.
type PhoneNumberWithMessagingSettingsRecordType = shared.PhoneNumberWithMessagingSettingsRecordType

// Equals "messaging_phone_number"
const PhoneNumberWithMessagingSettingsRecordTypeMessagingPhoneNumber = shared.PhoneNumberWithMessagingSettingsRecordTypeMessagingPhoneNumber

// Equals "messaging_settings"
const PhoneNumberWithMessagingSettingsRecordTypeMessagingSettings = shared.PhoneNumberWithMessagingSettingsRecordTypeMessagingSettings

// The type of the phone number
//
// This is an alias to an internal type.
type PhoneNumberWithMessagingSettingsType = shared.PhoneNumberWithMessagingSettingsType

// Equals "long-code"
const PhoneNumberWithMessagingSettingsTypeLongCode = shared.PhoneNumberWithMessagingSettingsTypeLongCode

// Equals "toll-free"
const PhoneNumberWithMessagingSettingsTypeTollFree = shared.PhoneNumberWithMessagingSettingsTypeTollFree

// Equals "short-code"
const PhoneNumberWithMessagingSettingsTypeShortCode = shared.PhoneNumberWithMessagingSettingsTypeShortCode

// Equals "longcode"
const PhoneNumberWithMessagingSettingsTypeLongcode = shared.PhoneNumberWithMessagingSettingsTypeLongcode

// Equals "tollfree"
const PhoneNumberWithMessagingSettingsTypeTollfree = shared.PhoneNumberWithMessagingSettingsTypeTollfree

// Equals "shortcode"
const PhoneNumberWithMessagingSettingsTypeShortcode = shared.PhoneNumberWithMessagingSettingsTypeShortcode

// This is an alias to an internal type.
type PhoneNumbersJobPhoneNumber = shared.PhoneNumbersJobPhoneNumber

// Porting order status
//
// This is an alias to an internal type.
type PortingOrderStatus = shared.PortingOrderStatus

// This is an alias to an internal type.
type PortingOrderStatusDetail = shared.PortingOrderStatusDetail

// Structured remediation steps so an agent can map the exception to a fix via the
// API alone
//
// This is an alias to an internal type.
type PortingOrderStatusDetailsRemediation = shared.PortingOrderStatusDetailsRemediation

// The current status of the porting order
//
// This is an alias to an internal type.
type PortingOrderStatusValue = shared.PortingOrderStatusValue

// Equals "draft"
const PortingOrderStatusValueDraft = shared.PortingOrderStatusValueDraft

// Equals "in-process"
const PortingOrderStatusValueInProcess = shared.PortingOrderStatusValueInProcess

// Equals "submitted"
const PortingOrderStatusValueSubmitted = shared.PortingOrderStatusValueSubmitted

// Equals "exception"
const PortingOrderStatusValueException = shared.PortingOrderStatusValueException

// Equals "foc-date-confirmed"
const PortingOrderStatusValueFocDateConfirmed = shared.PortingOrderStatusValueFocDateConfirmed

// Equals "activation-in-progress"
const PortingOrderStatusValueActivationInProgress = shared.PortingOrderStatusValueActivationInProgress

// Equals "ported"
const PortingOrderStatusValuePorted = shared.PortingOrderStatusValuePorted

// Equals "cancelled"
const PortingOrderStatusValueCancelled = shared.PortingOrderStatusValueCancelled

// Equals "cancel-pending"
const PortingOrderStatusValueCancelPending = shared.PortingOrderStatusValueCancelPending

// This is an alias to an internal type.
type PortingOrdersExceptionType = shared.PortingOrdersExceptionType

// Identifier of an exception type
//
// This is an alias to an internal type.
type PortingOrdersExceptionTypeCode = shared.PortingOrdersExceptionTypeCode

// Equals "ACCOUNT_NUMBER_MISMATCH"
const PortingOrdersExceptionTypeCodeAccountNumberMismatch = shared.PortingOrdersExceptionTypeCodeAccountNumberMismatch

// Equals "ACCOUNT_NUMBER_MISMATCH_OR_MISSING"
const PortingOrdersExceptionTypeCodeAccountNumberMismatchOrMissing = shared.PortingOrdersExceptionTypeCodeAccountNumberMismatchOrMissing

// Equals "ACCOUNT_NUMBER_REQUIRED"
const PortingOrdersExceptionTypeCodeAccountNumberRequired = shared.PortingOrdersExceptionTypeCodeAccountNumberRequired

// Equals "ALL_DATA_MISMATCH"
const PortingOrdersExceptionTypeCodeAllDataMismatch = shared.PortingOrdersExceptionTypeCodeAllDataMismatch

// Equals "AUTH_PERSON_MISMATCH"
const PortingOrdersExceptionTypeCodeAuthPersonMismatch = shared.PortingOrdersExceptionTypeCodeAuthPersonMismatch

// Equals "BTN_ATN_MISMATCH"
const PortingOrdersExceptionTypeCodeBtnAtnMismatch = shared.PortingOrdersExceptionTypeCodeBtnAtnMismatch

// Equals "DOCUMENT_BLOCKED"
const PortingOrdersExceptionTypeCodeDocumentBlocked = shared.PortingOrdersExceptionTypeCodeDocumentBlocked

// Equals "ENTITY_NAME_MISMATCH"
const PortingOrdersExceptionTypeCodeEntityNameMismatch = shared.PortingOrdersExceptionTypeCodeEntityNameMismatch

// Equals "FOC_EXPIRED"
const PortingOrdersExceptionTypeCodeFocExpired = shared.PortingOrdersExceptionTypeCodeFocExpired

// Equals "FOC_REJECTED"
const PortingOrdersExceptionTypeCodeFocRejected = shared.PortingOrdersExceptionTypeCodeFocRejected

// Equals "INCORRECT_LOA_TEMPLATE"
const PortingOrdersExceptionTypeCodeIncorrectLoaTemplate = shared.PortingOrdersExceptionTypeCodeIncorrectLoaTemplate

// Equals "INCORRECT_LOSING_COMMUNICATION_PROVIDER"
const PortingOrdersExceptionTypeCodeIncorrectLosingCommunicationProvider = shared.PortingOrdersExceptionTypeCodeIncorrectLosingCommunicationProvider

// Equals "INCORRECT_PORT_TYPE"
const PortingOrdersExceptionTypeCodeIncorrectPortType = shared.PortingOrdersExceptionTypeCodeIncorrectPortType

// Equals "INVALID_OR_MISSING_INVOICE"
const PortingOrdersExceptionTypeCodeInvalidOrMissingInvoice = shared.PortingOrdersExceptionTypeCodeInvalidOrMissingInvoice

// Equals "INVALID_OR_MISSING_LOA"
const PortingOrdersExceptionTypeCodeInvalidOrMissingLoa = shared.PortingOrdersExceptionTypeCodeInvalidOrMissingLoa

// Equals "INVALID_SIGNATURE_ON_THE_LOA"
const PortingOrdersExceptionTypeCodeInvalidSignatureOnTheLoa = shared.PortingOrdersExceptionTypeCodeInvalidSignatureOnTheLoa

// Equals "J2_PASSCODE_PIN_INVALID"
const PortingOrdersExceptionTypeCodeJ2PasscodePinInvalid = shared.PortingOrdersExceptionTypeCodeJ2PasscodePinInvalid

// Equals "LOCATION_MISMATCH"
const PortingOrdersExceptionTypeCodeLocationMismatch = shared.PortingOrdersExceptionTypeCodeLocationMismatch

// Equals "LSR_PENDING"
const PortingOrdersExceptionTypeCodeLsrPending = shared.PortingOrdersExceptionTypeCodeLsrPending

// Equals "MAIN_BTN_PORTING"
const PortingOrdersExceptionTypeCodeMainBtnPorting = shared.PortingOrdersExceptionTypeCodeMainBtnPorting

// Equals "MISSING_MANDATORY_REQUIREMENT"
const PortingOrdersExceptionTypeCodeMissingMandatoryRequirement = shared.PortingOrdersExceptionTypeCodeMissingMandatoryRequirement

// Equals "MISSING_NUMBER_DETAILS"
const PortingOrdersExceptionTypeCodeMissingNumberDetails = shared.PortingOrdersExceptionTypeCodeMissingNumberDetails

// Equals "NUMBER_HAS_ASSOCIATED_SERVICES"
const PortingOrdersExceptionTypeCodeNumberHasAssociatedServices = shared.PortingOrdersExceptionTypeCodeNumberHasAssociatedServices

// Equals "ORDER_REFLOW"
const PortingOrdersExceptionTypeCodeOrderReflow = shared.PortingOrdersExceptionTypeCodeOrderReflow

// Equals "OSP_IRRESPONSIVE"
const PortingOrdersExceptionTypeCodeOspIrresponsive = shared.PortingOrdersExceptionTypeCodeOspIrresponsive

// Equals "OTHER"
const PortingOrdersExceptionTypeCodeOther = shared.PortingOrdersExceptionTypeCodeOther

// Equals "PASSCODE_PIN_INVALID"
const PortingOrdersExceptionTypeCodePasscodePinInvalid = shared.PortingOrdersExceptionTypeCodePasscodePinInvalid

// Equals "PHONE_NUMBER_MISMATCH"
const PortingOrdersExceptionTypeCodePhoneNumberMismatch = shared.PortingOrdersExceptionTypeCodePhoneNumberMismatch

// Equals "PHONE_NUMBER_NOT_PORTABLE"
const PortingOrdersExceptionTypeCodePhoneNumberNotPortable = shared.PortingOrdersExceptionTypeCodePhoneNumberNotPortable

// Equals "POSTAL_CODE_MISMATCH"
const PortingOrdersExceptionTypeCodePostalCodeMismatch = shared.PortingOrdersExceptionTypeCodePostalCodeMismatch

// Equals "RATE_CENTER_NOT_PORTABLE"
const PortingOrdersExceptionTypeCodeRateCenterNotPortable = shared.PortingOrdersExceptionTypeCodeRateCenterNotPortable

// Equals "RESELLER_INVALID"
const PortingOrdersExceptionTypeCodeResellerInvalid = shared.PortingOrdersExceptionTypeCodeResellerInvalid

// Equals "STRANDED_SERVICES_NEED_NEW_BTN"
const PortingOrdersExceptionTypeCodeStrandedServicesNeedNewBtn = shared.PortingOrdersExceptionTypeCodeStrandedServicesNeedNewBtn

// Equals "SV_CONFLICT"
const PortingOrdersExceptionTypeCodeSvConflict = shared.PortingOrdersExceptionTypeCodeSvConflict

// Equals "SV_UNKNOWN_FAILURE"
const PortingOrdersExceptionTypeCodeSvUnknownFailure = shared.PortingOrdersExceptionTypeCodeSvUnknownFailure

// Equals "TNS_ON_MULTIPLE_ACCOUNTS"
const PortingOrdersExceptionTypeCodeTnsOnMultipleAccounts = shared.PortingOrdersExceptionTypeCodeTnsOnMultipleAccounts

// Equals "TN_BUILD_CONFLICT"
const PortingOrdersExceptionTypeCodeTnBuildConflict = shared.PortingOrdersExceptionTypeCodeTnBuildConflict

// Equals "TN_DISCONNECTED"
const PortingOrdersExceptionTypeCodeTnDisconnected = shared.PortingOrdersExceptionTypeCodeTnDisconnected

// Equals "UNAUTHORIZED_PERSON_SIGNATURE"
const PortingOrdersExceptionTypeCodeUnauthorizedPersonSignature = shared.PortingOrdersExceptionTypeCodeUnauthorizedPersonSignature

// Structured remediation steps so an agent can map the exception to a fix via the
// API alone
//
// This is an alias to an internal type.
type PortingOrdersExceptionTypeRemediation = shared.PortingOrdersExceptionTypeRemediation

// This is an alias to an internal type.
type RegionInformation = shared.RegionInformation

// This is an alias to an internal type.
type RegionInformationRegionType = shared.RegionInformationRegionType

// Equals "country_code"
const RegionInformationRegionTypeCountryCode = shared.RegionInformationRegionTypeCountryCode

// Equals "rate_center"
const RegionInformationRegionTypeRateCenter = shared.RegionInformationRegionTypeRateCenter

// Equals "state"
const RegionInformationRegionTypeState = shared.RegionInformationRegionTypeState

// Equals "location"
const RegionInformationRegionTypeLocation = shared.RegionInformationRegionTypeLocation

// Reputation snapshot for a phone number. Each metric is a 0–100 score;
// `spam_risk` is a coarse bucket. Field set may grow over time - read by key.
//
// This is an alias to an internal type.
type ReputationData = shared.ReputationData

// Overall spam-risk classification.
//
// This is an alias to an internal type.
type ReputationDataSpamRisk = shared.ReputationDataSpamRisk

// Equals "low"
const ReputationDataSpamRiskLow = shared.ReputationDataSpamRiskLow

// Equals "medium"
const ReputationDataSpamRiskMedium = shared.ReputationDataSpamRiskMedium

// Equals "high"
const ReputationDataSpamRiskHigh = shared.ReputationDataSpamRiskHigh

// This is an alias to an internal type.
type ResembleVoiceSettingsParam = shared.ResembleVoiceSettingsParam

// Voice settings provider type
//
// This is an alias to an internal type.
type ResembleVoiceSettingsType = shared.ResembleVoiceSettingsType

// Equals "resemble"
const ResembleVoiceSettingsTypeResemble = shared.ResembleVoiceSettingsTypeResemble

// Output audio format.
//
// This is an alias to an internal type.
type ResembleVoiceSettingsFormat = shared.ResembleVoiceSettingsFormat

// Equals "wav"
const ResembleVoiceSettingsFormatWav = shared.ResembleVoiceSettingsFormatWav

// Equals "mp3"
const ResembleVoiceSettingsFormatMP3 = shared.ResembleVoiceSettingsFormatMP3

// Audio precision format.
//
// This is an alias to an internal type.
type ResembleVoiceSettingsPrecision = shared.ResembleVoiceSettingsPrecision

// Equals "PCM_16"
const ResembleVoiceSettingsPrecisionPcm16 = shared.ResembleVoiceSettingsPrecisionPcm16

// Equals "PCM_24"
const ResembleVoiceSettingsPrecisionPcm24 = shared.ResembleVoiceSettingsPrecisionPcm24

// Equals "PCM_32"
const ResembleVoiceSettingsPrecisionPcm32 = shared.ResembleVoiceSettingsPrecisionPcm32

// Equals "MULAW"
const ResembleVoiceSettingsPrecisionMulaw = shared.ResembleVoiceSettingsPrecisionMulaw

// Audio sample rate in Hz.
//
// This is an alias to an internal type.
type ResembleVoiceSettingsSampleRate = shared.ResembleVoiceSettingsSampleRate

// Equals "8000"
const ResembleVoiceSettingsSampleRateSampleRate8000 = shared.ResembleVoiceSettingsSampleRateSampleRate8000

// Equals "16000"
const ResembleVoiceSettingsSampleRateSampleRate16000 = shared.ResembleVoiceSettingsSampleRateSampleRate16000

// Equals "22050"
const ResembleVoiceSettingsSampleRateSampleRate22050 = shared.ResembleVoiceSettingsSampleRateSampleRate22050

// Equals "32000"
const ResembleVoiceSettingsSampleRateSampleRate32000 = shared.ResembleVoiceSettingsSampleRateSampleRate32000

// Equals "44100"
const ResembleVoiceSettingsSampleRateSampleRate44100 = shared.ResembleVoiceSettingsSampleRateSampleRate44100

// Equals "48000"
const ResembleVoiceSettingsSampleRateSampleRate48000 = shared.ResembleVoiceSettingsSampleRateSampleRate48000

// This is an alias to an internal type.
type RoomParticipant = shared.RoomParticipant

// This is an alias to an internal type.
type ShortCode = shared.ShortCode

// Identifies the type of the resource.
//
// This is an alias to an internal type.
type ShortCodeRecordType = shared.ShortCodeRecordType

// Equals "short_code"
const ShortCodeRecordTypeShortCode = shared.ShortCodeRecordTypeShortCode

// This is an alias to an internal type.
type SimCardStatus = shared.SimCardStatus

// The current status of the SIM card. It will be one of the following: <br/>
//
// <ul>
//
//	<li><code>registering</code> - the card is being registered</li>
//	<li><code>enabling</code> - the card is being enabled</li>
//	<li><code>enabled</code> - the card is enabled and ready for use</li>
//	<li><code>disabling</code> - the card is being disabled</li>
//	<li><code>disabled</code> - the card has been disabled and cannot be used</li>
//	<li><code>data_limit_exceeded</code> - the card has exceeded its data consumption limit</li>
//	<li><code>setting_standby</code> - the process to set the card in stand by is in progress</li>
//	<li><code>standby</code> - the card is in stand by</li>
//
// </ul>
// Transitioning between the enabled and disabled states may take a period of time.
//
// This is an alias to an internal type.
type SimCardStatusValue = shared.SimCardStatusValue

// Equals "registering"
const SimCardStatusValueRegistering = shared.SimCardStatusValueRegistering

// Equals "enabling"
const SimCardStatusValueEnabling = shared.SimCardStatusValueEnabling

// Equals "enabled"
const SimCardStatusValueEnabled = shared.SimCardStatusValueEnabled

// Equals "disabling"
const SimCardStatusValueDisabling = shared.SimCardStatusValueDisabling

// Equals "disabled"
const SimCardStatusValueDisabled = shared.SimCardStatusValueDisabled

// Equals "data_limit_exceeded"
const SimCardStatusValueDataLimitExceeded = shared.SimCardStatusValueDataLimitExceeded

// Equals "setting_standby"
const SimCardStatusValueSettingStandby = shared.SimCardStatusValueSettingStandby

// Equals "standby"
const SimCardStatusValueStandby = shared.SimCardStatusValueStandby

// This is an alias to an internal type.
type SimCardStatusParam = shared.SimCardStatusParam

// This is an alias to an internal type.
type SimpleSimCard = shared.SimpleSimCard

// The SIM card consumption so far in the current billing cycle.
//
// This is an alias to an internal type.
type SimpleSimCardCurrentBillingPeriodConsumedData = shared.SimpleSimCardCurrentBillingPeriodConsumedData

// The SIM card individual data limit configuration.
//
// This is an alias to an internal type.
type SimpleSimCardDataLimit = shared.SimpleSimCardDataLimit

// The installation status of the eSIM. Only applicable for eSIM cards.
//
// This is an alias to an internal type.
type SimpleSimCardEsimInstallationStatus = shared.SimpleSimCardEsimInstallationStatus

// Equals "released"
const SimpleSimCardEsimInstallationStatusReleased = shared.SimpleSimCardEsimInstallationStatusReleased

// Equals "disabled"
const SimpleSimCardEsimInstallationStatusDisabled = shared.SimpleSimCardEsimInstallationStatusDisabled

// The type of SIM card
//
// This is an alias to an internal type.
type SimpleSimCardType = shared.SimpleSimCardType

// Equals "physical"
const SimpleSimCardTypePhysical = shared.SimpleSimCardTypePhysical

// Equals "esim"
const SimpleSimCardTypeEsim = shared.SimpleSimCardTypeEsim

// This is an alias to an internal type.
type SubNumberOrderRegulatoryRequirementWithValue = shared.SubNumberOrderRegulatoryRequirementWithValue

// This is an alias to an internal type.
type SubNumberOrderRegulatoryRequirementWithValueFieldType = shared.SubNumberOrderRegulatoryRequirementWithValueFieldType

// Equals "textual"
const SubNumberOrderRegulatoryRequirementWithValueFieldTypeTextual = shared.SubNumberOrderRegulatoryRequirementWithValueFieldTypeTextual

// Equals "datetime"
const SubNumberOrderRegulatoryRequirementWithValueFieldTypeDatetime = shared.SubNumberOrderRegulatoryRequirementWithValueFieldTypeDatetime

// Equals "address"
const SubNumberOrderRegulatoryRequirementWithValueFieldTypeAddress = shared.SubNumberOrderRegulatoryRequirementWithValueFieldTypeAddress

// Equals "document"
const SubNumberOrderRegulatoryRequirementWithValueFieldTypeDocument = shared.SubNumberOrderRegulatoryRequirementWithValueFieldTypeDocument

// The status of the regulatory requirement for this phone number.
//
// This is an alias to an internal type.
type SubNumberOrderRegulatoryRequirementWithValueStatus = shared.SubNumberOrderRegulatoryRequirementWithValueStatus

// Equals "approved"
const SubNumberOrderRegulatoryRequirementWithValueStatusApproved = shared.SubNumberOrderRegulatoryRequirementWithValueStatusApproved

// Equals "declined"
const SubNumberOrderRegulatoryRequirementWithValueStatusDeclined = shared.SubNumberOrderRegulatoryRequirementWithValueStatusDeclined

// Equals "awaiting-value"
const SubNumberOrderRegulatoryRequirementWithValueStatusAwaitingValue = shared.SubNumberOrderRegulatoryRequirementWithValueStatusAwaitingValue

// Equals "pending-approval"
const SubNumberOrderRegulatoryRequirementWithValueStatusPendingApproval = shared.SubNumberOrderRegulatoryRequirementWithValueStatusPendingApproval

// This is an alias to an internal type.
type WhatsappTemplateData = shared.WhatsappTemplateData

// This is an alias to an internal type.
type WhatsappTemplateDataCategory = shared.WhatsappTemplateDataCategory

// Equals "MARKETING"
const WhatsappTemplateDataCategoryMarketing = shared.WhatsappTemplateDataCategoryMarketing

// Equals "UTILITY"
const WhatsappTemplateDataCategoryUtility = shared.WhatsappTemplateDataCategoryUtility

// Equals "AUTHENTICATION"
const WhatsappTemplateDataCategoryAuthentication = shared.WhatsappTemplateDataCategoryAuthentication

// This is an alias to an internal type.
type WhatsappTemplateDataWhatsappBusinessAccount = shared.WhatsappTemplateDataWhatsappBusinessAccount

// This is an alias to an internal type.
type XaiVoiceSettingsParam = shared.XaiVoiceSettingsParam

// Voice settings provider type
//
// This is an alias to an internal type.
type XaiVoiceSettingsType = shared.XaiVoiceSettingsType

// Equals "xai"
const XaiVoiceSettingsTypeXai = shared.XaiVoiceSettingsTypeXai
