package gsmmap

import (
	"encoding/hex"
	"encoding/json"
	"errors"

	gsm_map "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
	"github.com/gomaja/go-asn1/telecom/ss7/gsm_map/runtime/ber"
	"github.com/gomaja/go-sms/encoding/tpdu"
)

// ParseOption configures ParseSriSm, ParseMoFsm and ParseMtFsm.
type ParseOption func(*parseConfig) error

// Violation describes a constraint or protocol-rule violation admitted by WithTolerance.
type Violation = ber.Violation

// ViolationKind identifies a constraint or protocol-rule violation.
type ViolationKind = ber.ViolationKind

const (
	ViolationKindASN1Constraint ViolationKind = ber.ASN1Constraint
	ViolationKindProtocolRule   ViolationKind = ber.ProtocolRule
)

// ErrParseOptionInvalid reports a nil option, a nil violation destination,
// or a repeated WithTolerance option.
var ErrParseOptionInvalid = errors.New("parse: invalid option")

// HexBytes is a []byte that marshals to/from hex strings in JSON
// instead of the default base64 encoding.
type HexBytes []byte

func (h HexBytes) MarshalJSON() ([]byte, error) {
	if h == nil {
		return []byte("null"), nil
	}
	return json.Marshal(hex.EncodeToString(h))
}

func (h *HexBytes) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*h = nil
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return err
	}
	*h = b
	return nil
}

// SmDeliveryNotIntended per 3GPP TS 29.002. Extensible: Marshal sends only
// the listed values (ErrSMDeliveryNotIntendedInvalid); Parse keeps any other
// (3GPP TS 29.002 V19.1.0 §17.1.4).
type SmDeliveryNotIntended = gsm_map.SMDeliveryNotIntended

const (
	SmDeliveryOnlyIMSIRequested   SmDeliveryNotIntended = gsm_map.SMDeliveryNotIntendedOnlyIMSIRequested
	SmDeliveryOnlyMCCMNCRequested SmDeliveryNotIntended = gsm_map.SMDeliveryNotIntendedOnlyMCCMNCRequested
)

// SriSmCorrelationID corresponds to CorrelationID. For sending, SRI-SM,
// ReportSM-DeliveryStatus and AlertServiceCentre use SipUriB alone
// with the dummy MSISDN (15 zeros, international ISDN).
// MO-ForwardSM requires all three fields and an unsuccessful outcome.
// MT-ForwardSM requires both SIP URIs and carries the HLR-ID in SmRpDa.IMSI.
// See TS 29.002 V19.1.0 §§12.1.3, 12.2.3, 12.3.3, 12.5.3 and 12.9.3.
type SriSmCorrelationID struct {
	HlrID   string   // HLR-Id digits as received, optional ("" = absent); HLR-Id ::= IMSI, see identityIMSI
	SipUriA HexBytes // SIP-URI, optional
	SipUriB HexBytes // SIP-URI, mandatory within CorrelationID
}

// AdditionalNumber is the Additional-Number CHOICE.
// Set exactly one of MscNumber or SgsnNumber.
type AdditionalNumber struct {
	MscNumber        string
	MscNumberNature  uint8
	MscNumberPlan    uint8
	SgsnNumber       string
	SgsnNumberNature uint8
	SgsnNumberPlan   uint8
}

// NetworkNodeDiameterAddress SEQUENCE. Marshal checks ASCII encoding;
// callers supply valid FQDNs/realms and node identities (RFC 6733 §4.3.1).
type NetworkNodeDiameterAddress struct {
	DiameterName  HexBytes // DiameterIdentity FQDN (RFC 6733 §4.3.1)
	DiameterRealm HexBytes // DiameterIdentity FQDN or realm (RFC 6733 §4.3.1)
}

// IpSmGwGuidance SEQUENCE (IP-SM-GW-Guidance).
type IpSmGwGuidance struct {
	MinimumDeliveryTimeValue     int // SM-DeliveryTimerValue (INTEGER 30..600)
	RecommendedDeliveryTimeValue int // SM-DeliveryTimerValue
}

// SriSm represents a Send Routing Info for Short Message request (opCode 45).
type SriSm struct {
	MSISDN                     string
	MSISDNNature               uint8 // address nature indicator
	MSISDNPlan                 uint8 // numbering plan indicator
	SmRpPri                    bool
	ServiceCentreAddress       string
	ServiceCentreAddressNature uint8 // address nature indicator
	ServiceCentreAddressPlan   uint8 // numbering plan indicator

	// Optional fields (post-extension marker).
	GprsSupportIndicator    bool                   // [7] NULL — SMS-GMSC supports receiving two numbers from HLR
	SmRpMti                 *int                   // [8] SM-RP-MTI: 0=SMS Deliver, 1=SMS Status Report; reserved 2..10 are discarded on decode
	SmRpSmea                HexBytes               // [9] SM-RP-SMEA: 1..12 octets (address per 3GPP TS 23.040)
	SmDeliveryNotIntended   *SmDeliveryNotIntended // [10] ENUMERATED
	IpSmGwGuidanceIndicator bool                   // [11] NULL
	IMSI                    string                 // [12] IMSI or HLR-ID, required with the dummy MSISDN (§12.1.3)
	SingleAttemptDelivery   bool                   // [13] NULL
	T4TriggerIndicator      bool                   // [14] NULL
	CorrelationID           *SriSmCorrelationID    // [15] SEQUENCE
	SmsfSupportIndicator    bool                   // [16] NULL
}

// SriSmRes represents a Send Routing Info for Short Message response.
type SriSmRes struct {
	// IMSI holds the digits as received. When the request set
	// SmDeliveryOnlyMCCMNCRequested, it may hold MCC+MNC+dummy MSIN (TS
	// 29.002 V19.1.0 §12.1.3), or only the five digits of an MCC and a
	// two-digit MNC from HLRs that omit the dummy MSIN. Between an SMS-GMSC
	// and an SMS Router it holds an MT Correlation ID (TS 23.040 V20.0.0
	// §3.2.7a). Marshal requires 6 to 15 digits (TS 23.003 V20.1.0 §§2.2,
	// 2.3).
	IMSI                 string
	LocationInfoWithLMSI LocationInfoWithLMSI
	IpSmGwGuidance       *IpSmGwGuidance // [5] optional
}

// LocationInfoWithLMSI contains location information with LMSI.
// The caller sends Smsf3gppNumber, Smsf3gppDiameterAddress,
// SmsfNon3gppNumber, SmsfNon3gppDiameterAddress and both SMSF address
// indicators only if the request included SmsfSupportIndicator. Without it,
// NetworkNodeNumber and NetworkNodeDiameterAddress may carry the 3GPP SMSF
// address, and AdditionalNumber and AdditionalNetworkNodeDiameterAddress the
// non-3GPP SMSF address (3GPP TS 29.002 V19.1.0 §17.7.6).
type LocationInfoWithLMSI struct {
	NetworkNodeNumber                    string
	NetworkNodeNumberNature              uint8                       // address nature indicator
	NetworkNodeNumberPlan                uint8                       // numbering plan indicator
	LMSI                                 HexBytes                    // 4 octets; nil if absent
	GprsNodeIndicator                    bool                        // [5] NULL
	AdditionalNumber                     *AdditionalNumber           // [6] CHOICE
	NetworkNodeDiameterAddress           *NetworkNodeDiameterAddress // [7]
	AdditionalNetworkNodeDiameterAddress *NetworkNodeDiameterAddress // [8]
	ThirdNumber                          *AdditionalNumber           // [9] CHOICE
	ThirdNetworkNodeDiameterAddress      *NetworkNodeDiameterAddress // [10]
	ImsNodeIndicator                     bool                        // [11] NULL
	Smsf3gppNumber                       string                      // [12]
	Smsf3gppNumberNature                 uint8
	Smsf3gppNumberPlan                   uint8
	Smsf3gppDiameterAddress              *NetworkNodeDiameterAddress // [13]
	SmsfNon3gppNumber                    string                      // [14]
	SmsfNon3gppNumberNature              uint8
	SmsfNon3gppNumberPlan                uint8
	SmsfNon3gppDiameterAddress           *NetworkNodeDiameterAddress // [15]
	Smsf3gppAddressIndicator             bool                        // [16] NULL
	SmsfNon3gppAddressIndicator          bool                        // [17] NULL
}

// MtFsm represents a Mobile Terminated Forward Short Message (opCode 44).
type MtFsm struct {
	// SmRpDa and SmRpOa are the mandatory SM-RP-DA and SM-RP-OA CHOICEs of
	// MT-ForwardSM-Arg (TS 29.002 §§12.9.3, 17.7.6). Use IMSI or LMSI
	// with ServiceCentreAddressOA, or both NoSmRp flags on subsequent transfers.
	SmRpDa SmRpDa
	SmRpOa SmRpOa

	TPDU               tpdu.TPDU
	MoreMessagesToSend bool

	// Optional fields (post-extension marker).
	SmDeliveryTimer           *int                // SM-DeliveryTimerValue: 30..600 seconds
	SmDeliveryStartTime       HexBytes            // Time: four octets of NTP seconds since 1900-01-01 UTC; 2036 era wrap (RFC 6733 §4.3.1; TS 29.002 §17.7.8); nil if absent
	SmsOverIPOnlyIndicator    bool                // [0] NULL
	CorrelationID             *SriSmCorrelationID // [1] reuse SRI-SM type
	MaximumRetransmissionTime HexBytes            // [2] Time: four octets of NTP seconds since 1900-01-01 UTC; 2036 era wrap (RFC 6733 §4.3.1; TS 29.002 §17.7.8); nil if absent
	SmsGmscAddress            string              // [3] ISDN-AddressString
	SmsGmscAddressNature      uint8
	SmsGmscAddressPlan        uint8
	SmsGmscDiameterAddress    *NetworkNodeDiameterAddress // [4]
}

// MtFsmRes represents a Mobile Terminated Forward Short Message response.
type MtFsmRes struct {
	SmRpUI HexBytes // optional SM-RP-UI (SignalInfo); nil if absent
}

// SmDeliveryOutcome per 3GPP TS 29.002.
type SmDeliveryOutcome = gsm_map.SMDeliveryOutcome

const (
	SmDeliveryMemoryCapacityExceeded SmDeliveryOutcome = gsm_map.SMDeliveryOutcomeMemoryCapacityExceeded
	SmDeliveryAbsentSubscriber       SmDeliveryOutcome = gsm_map.SMDeliveryOutcomeAbsentSubscriber
	SmDeliverySuccessfulTransfer     SmDeliveryOutcome = gsm_map.SMDeliveryOutcomeSuccessfulTransfer
)

// SmRpDa represents the SM-RP-DA CHOICE (destination address).
// Exactly one alternative must be set: Marshal rejects zero or several, and
// decoding sets exactly the alternative present on the wire.
type SmRpDa struct {
	IMSI                         string   // [0] IMSI (TBCD)
	LMSI                         HexBytes // [1] 4 octets
	ServiceCentreAddressDA       string   // [4] AddressString
	ServiceCentreAddressDANature uint8
	ServiceCentreAddressDAPlan   uint8
	NoSmRpDa                     bool // [5] NULL
}

// SmRpOa represents the SM-RP-OA CHOICE (originator address).
// Exactly one alternative must be set: Marshal rejects zero or several, and
// decoding sets exactly the alternative present on the wire.
type SmRpOa struct {
	MSISDN                       string // ISDNAddressString
	MSISDNNature                 uint8
	MSISDNPlan                   uint8
	ServiceCentreAddressOA       string // [4] AddressString
	ServiceCentreAddressOANature uint8
	ServiceCentreAddressOAPlan   uint8
	NoSmRpOa                     bool // [5] NULL
}

// MoFsm represents a Mobile Originated Forward Short Message (opCode 46).
type MoFsm struct {
	// SmRpDa and SmRpOa are the mandatory SM-RP-DA and SM-RP-OA CHOICEs of
	// MO-ForwardSM-Arg (TS 29.002 §§12.2.3, 17.7.6). Use
	// ServiceCentreAddressDA and MSISDN.
	SmRpDa SmRpDa
	SmRpOa SmRpOa

	TPDU tpdu.TPDU

	// Optional fields (post-extension marker).
	IMSI              string              // optional IMSI
	CorrelationID     *SriSmCorrelationID // [0] reuse SRI-SM type
	SmDeliveryOutcome *SmDeliveryOutcome  // [1] 0..2, not extensible (codec *ber.ValidationError)
}

// MoFsmRes represents a Mobile Originated Forward Short Message response.
type MoFsmRes struct {
	SmRpUI HexBytes // optional SM-RP-UI (SignalInfo); nil if absent
}

// AddInfo corresponds to ADD-Info SEQUENCE (opCode 2).
type AddInfo struct {
	IMEISV                   string // IMEISV digits (TBCD-decoded)
	SkipSubscriberDataUpdate bool
}

// SuperChargerInfo is the SuperChargerInfo CHOICE (opCode 2).
// Set exactly one: SendSubscriberData=true, or SubscriberDataStored (non-nil).
type SuperChargerInfo struct {
	SendSubscriberData   bool
	SubscriberDataStored HexBytes // AgeIndicator; nil if not this alternative
}

// SupportedRATTypes is SupportedRAT-Types (BIT STRING SIZE (2..8)) per
// 3GPP TS 29.002 V19.1.0 §17.7.1, in VLR-Capability (opCode 2) and
// SGSN-Capability (opCode 23). Parse ignores bits 6 and 7, as §17.7.1
// requires of a receiver that does not understand them.
type SupportedRATTypes struct {
	UTRAN          bool // bit 0
	GERAN          bool // bit 1
	GAN            bool // bit 2
	IHSPAEvolution bool // bit 3
	EUTRAN         bool // bit 4
	NBIoT          bool // bit 5
}

// UpdateLocation represents an UpdateLocation request (opCode 2).
type UpdateLocation struct {
	IMSI            string
	MscNumber       string
	MscNumberNature uint8 // address nature indicator
	MscNumberPlan   uint8 // numbering plan indicator
	VlrNumber       string
	VlrNumberNature uint8 // address nature indicator
	VlrNumberPlan   uint8 // numbering plan indicator

	VlrCapability *VlrCapability

	// Optional fields.
	LMSI                        HexBytes                    // [10] 4 octets; nil if absent
	InformPreviousNetworkEntity bool                        // [11] NULL
	CsLCSNotSupportedByUE       bool                        // [12] NULL
	VGmlcAddress                string                      // [2] GSN-Address; empty if absent
	AddInfo                     *AddInfo                    // [13]
	PagingArea                  []HexBytes                  // [14] opaque LocationArea entries: Parse returns bytes as received; Marshal requires BER per 3GPP TS 29.002 V19.1.0 §17.1.1 and freshly encodes
	SkipSubscriberDataUpdate    bool                        // [15] NULL
	RestorationIndicator        bool                        // [16] NULL
	EplmnList                   []HexBytes                  // [3] list of PLMNId (3 octets each)
	MmeDiameterAddress          *NetworkNodeDiameterAddress // [4]
}

// VlrCapability contains VLR capability information (opCode 2).
type VlrCapability struct {
	SupportedCamelPhases       *SupportedCamelPhases       // [0]
	SupportedLCSCapabilitySets *SupportedLCSCapabilitySets // [5]

	SolsaSupportIndicator                       bool                 // [2] NULL
	IstSupportIndicator                         *ISTSupportIndicator // [1] TS 29.002 V19.1.0 §17.7.1; Parse maps >1 to 1 and keeps negative values
	SuperChargerSupportedInServingNetworkEntity *SuperChargerInfo    // [3] CHOICE
	LongFTNSupported                            bool                 // [4] NULL
	OfferedCamel4CSIs                           *OfferedCamel4CSIs   // [6]
	SupportedRATTypesIndicator                  *SupportedRATTypes   // [7]
	LongGroupIDSupported                        bool                 // [8] NULL
	MtRoamingForwardingSupported                bool                 // [9] NULL
	MsisdnLessOperationSupported                bool                 // [10] NULL
	ResetIdsSupported                           bool                 // [11] NULL
}

// SupportedCamelPhases indicates which CAMEL phases are supported.
type SupportedCamelPhases struct {
	Phase1 bool
	Phase2 bool
	Phase3 bool
	Phase4 bool
}

// SupportedLCSCapabilitySets indicates which LCS capability sets are supported.
type SupportedLCSCapabilitySets struct {
	LcsCapabilitySet1 bool
	LcsCapabilitySet2 bool
	LcsCapabilitySet3 bool
	LcsCapabilitySet4 bool
	LcsCapabilitySet5 bool
}

// ISTSupportIndicator is IST-SupportIndicator (TS 29.002 V19.1.0 §17.7.1).
type ISTSupportIndicator = gsm_map.ISTSupportIndicator

const (
	ISTSupportIndicatorBasicISTSupported   ISTSupportIndicator = gsm_map.ISTSupportIndicatorBasicISTSupported
	ISTSupportIndicatorIstCommandSupported ISTSupportIndicator = gsm_map.ISTSupportIndicatorIstCommandSupported
)

// UpdateLocationRes represents an UpdateLocation response (opCode 2).
type UpdateLocationRes struct {
	HlrNumber            string
	HlrNumberNature      uint8 // address nature indicator
	HlrNumberPlan        uint8 // numbering plan indicator
	AddCapability        bool  // NULL
	PagingAreaCapability bool  // [0] NULL
}

// UsedRatType aliases the go-asn1 type for 3GPP TS 29.002 (opCode 23).
// Extensible: Marshal sends only the listed values (ErrUsedRATTypeInvalid);
// Parse keeps any other (3GPP TS 29.002 V19.1.0 §17.1.4). The same holds for
// UeSrvccCapability and SmsRegisterRequest.
type UsedRatType = gsm_map.UsedRATType

const (
	UsedRatUTRAN          UsedRatType = gsm_map.UsedRATTypeUtran
	UsedRatGERAN          UsedRatType = gsm_map.UsedRATTypeGeran
	UsedRatGAN            UsedRatType = gsm_map.UsedRATTypeGan
	UsedRatIHSPAEvolution UsedRatType = gsm_map.UsedRATTypeIHspaEvolution
	UsedRatEUTRAN         UsedRatType = gsm_map.UsedRATTypeEUtran
	UsedRatNBIOT          UsedRatType = gsm_map.UsedRATTypeNbIot
)

// UeSrvccCapability per 3GPP TS 29.002 (opCode 23). Aliased from go-asn1.
type UeSrvccCapability = gsm_map.UESRVCCCapability

const (
	UeSrvccNotSupported UeSrvccCapability = gsm_map.UESRVCCCapabilityUeSrvccNotSupported
	UeSrvccSupported    UeSrvccCapability = gsm_map.UESRVCCCapabilityUeSrvccSupported
)

// SmsRegisterRequest per 3GPP TS 29.002 (opCode 23). Aliased from go-asn1.
type SmsRegisterRequest = gsm_map.SMSRegisterRequest

const (
	SmsRegistrationRequired     SmsRegisterRequest = gsm_map.SMSRegisterRequestSmsRegistrationRequired
	SmsRegistrationNotPreferred SmsRegisterRequest = gsm_map.SMSRegisterRequestSmsRegistrationNotPreferred
	SmsRegistrationNoPreference SmsRegisterRequest = gsm_map.SMSRegisterRequestNoPreference
)

// EpsInfo is the EPS-Info CHOICE (opCode 23). Set exactly one of PdnGwUpdate
// and IsrInformation.
// Parse ignores a PdnGwUpdate without PdnGwIdentity and discards unknown
// ISR bit assignments (3GPP TS 29.002 V19.1.0 §17.7.1).
type EpsInfo struct {
	PdnGwUpdate    *PdnGwUpdate
	IsrInformation *IsrInformation
}

// IsrInformation carries the named ISR-Information bits (3GPP TS 29.002
// V19.1.0 §17.7.1). go-asn1 chooses the shortest length SIZE permits
// (ITU-T X.680 (02/2021) §22.7).
type IsrInformation struct {
	UpdateLocation         bool
	CancelSGSN             bool
	InitialAttachIndicator bool
}

// PdnGwUpdate SEQUENCE (opCode 23).
// Marshal requires PdnGwIdentity and APN or ContextID (TS 29.002 V19.1.0 §17.7.1).
type PdnGwUpdate struct {
	APN           HexBytes       // [0] optional
	PdnGwIdentity *PdnGwIdentity // [1] optional
	ContextID     *int           // [2] optional
}

// PdnGwIdentity SEQUENCE (opCode 23).
// Per spec at least one of the address variants (or PdnGwName) should be set.
type PdnGwIdentity struct {
	IPv4Address HexBytes // [0] 4 octets
	IPv6Address HexBytes // [1] 16 octets
	Name        HexBytes // [2] FQDN
}

// UpdateGprsLocation represents an UpdateGprsLocation request (opCode 23).
type UpdateGprsLocation struct {
	IMSI             string
	SgsnNumber       string
	SgsnNumberNature uint8 // address nature indicator
	SgsnNumberPlan   uint8 // numbering plan indicator
	SGSNAddress      string

	SGSNCapability *SGSNCapability

	// Optional fields (post-extension marker).
	InformPreviousNetworkEntity    bool               // [1] NULL
	PsLCSNotSupportedByUE          bool               // [2] NULL
	VGmlcAddress                   string             // [3] GSN-Address (IP string)
	AddInfo                        *AddInfo           // [4]
	EpsInfo                        *EpsInfo           // [5] CHOICE
	ServingNodeTypeIndicator       bool               // [6] NULL
	SkipSubscriberDataUpdate       bool               // [7] NULL
	UsedRatType                    *UsedRatType       // [8]
	GprsSubscriptionDataNotNeeded  bool               // [9] NULL
	NodeTypeIndicator              bool               // [10] NULL
	AreaRestricted                 bool               // [11] NULL
	UeReachableIndicator           bool               // [12] NULL
	EpsSubscriptionDataNotNeeded   bool               // [13] NULL
	UeSrvccCapability              *UeSrvccCapability // [14]
	EplmnList                      []HexBytes         // [15] list of 3-octet PLMNIds
	MmeNumberForMTSMS              string             // [16] ISDN-AddressString
	MmeNumberForMTSMSNature        uint8
	MmeNumberForMTSMSPlan          uint8
	SmsRegisterRequest             *SmsRegisterRequest // [17]
	SmsOnly                        bool                // [18] NULL
	SgsnName                       HexBytes            // [19] DiameterIdentity FQDN (RFC 6733 §4.3.1)
	SgsnRealm                      HexBytes            // [20] DiameterIdentity FQDN or realm (RFC 6733 §4.3.1)
	LgdSupportIndicator            bool                // [21] NULL
	RemovalofMMERegistrationforSMS bool                // [22] NULL
	AdjacentPLMNList               []HexBytes          // [23] list of 3-octet PLMNIds
}

// SGSNCapability indicates SGSN capabilities per 3GPP TS 29.002 (opCode 23).
type SGSNCapability struct {
	SolsaSupportIndicator                              bool              // untagged (first field) NULL
	SuperChargerSupportedInServingNetworkEntity        *SuperChargerInfo // [2] CHOICE
	GprsEnhancementsSupportIndicator                   bool              // [3] NULL
	SupportedCamelPhases                               *SupportedCamelPhases
	SupportedLCSCapabilitySets                         *SupportedLCSCapabilitySets
	OfferedCamel4CSIs                                  *OfferedCamel4CSIs
	SmsCallBarringSupportIndicator                     bool // [7] NULL
	SupportedRATTypesIndicator                         *SupportedRATTypes
	SupportedFeatures                                  *SupportedFeatures    // [9] named BIT STRING bits
	TAdsDataRetrieval                                  bool                  // [10] NULL
	HomogeneousSupportOfIMSVoiceOverPSSessions         *bool                 // [11] 3-state
	CancellationTypeInitialAttach                      bool                  // [12] NULL
	MsisdnLessOperationSupported                       bool                  // [14] NULL
	UpdateofHomogeneousSupportOfIMSVoiceOverPSSessions bool                  // [15] NULL
	ResetIdsSupported                                  bool                  // [16] NULL
	ExtSupportedFeatures                               *ExtSupportedFeatures // [17] named BIT STRING bits
}

// UpdateGprsLocationRes represents an UpdateGprsLocation response (opCode 23).
type UpdateGprsLocationRes struct {
	HlrNumber       string
	HlrNumberNature uint8 // address nature indicator
	HlrNumberPlan   uint8 // numbering plan indicator

	AddCapability              bool // untagged NULL
	SgsnMmeSeparationSupported bool // [0] NULL
	MmeRegisteredforSMS        bool // [1] NULL
}

// DomainType represents the requested domain. The encoder accepts only
// CsDomain and PsDomain; the decoder maps values above PsDomain to CsDomain
// (3GPP TS 29.002 V19.1.0 §17.7.1).
type DomainType = gsm_map.DomainType

const (
	CsDomain DomainType = gsm_map.DomainTypeCsDomain
	PsDomain DomainType = gsm_map.DomainTypePsDomain
)

// RequestedNodes indicates which network nodes are requested.
type RequestedNodes struct {
	MME  bool
	SGSN bool
}

// SubscriberIdentity represents the subscriber identity CHOICE.
// Set exactly one of IMSI or MSISDN.
//
// MSISDNNature/MSISDNPlan carry the AddressString nature and plan for the
// MSISDN alternative. Zero means unknown on both decode and encode.
// Encoding canonicalizes the extension bit and trailing TBCD filler octets.
type SubscriberIdentity struct {
	IMSI         string
	MSISDN       string
	MSISDNNature uint8 // address nature indicator; 0 means unknown
	MSISDNPlan   uint8 // numbering plan indicator; 0 means unknown
}

// RequestedInfo represents the requested information flags for ATI.
// The caller omits TAdsData in messages sent to a VLR
// (3GPP TS 29.002 V19.1.0 §17.7.1).
type RequestedInfo struct {
	LocationInformation             bool
	SubscriberState                 bool
	CurrentLocation                 bool
	RequestedDomain                 *DomainType
	IMEI                            bool
	MsClassmark                     bool
	MnpRequestedInfo                bool
	LocationInformationEPSSupported bool
	TAdsData                        bool
	RequestedNodes                  *RequestedNodes
	ServingNodeIndication           bool
	LocalTimeZoneRequest            bool
}

// AnyTimeInterrogation represents an ATI request (opCode 71).
type AnyTimeInterrogation struct {
	SubscriberIdentity  SubscriberIdentity
	RequestedInfo       RequestedInfo
	GsmSCFAddress       string
	GsmSCFAddressNature uint8 // address nature indicator
	GsmSCFAddressPlan   uint8 // numbering plan indicator
}

// AnyTimeInterrogationRes represents an ATI response (opCode 71).
type AnyTimeInterrogationRes struct {
	SubscriberInfo SubscriberInfo
}

// ProvideSubscriberInfo represents a ProvideSubscriberInfo request (opCode 70).
// PSI queries subscriber info (location, state, etc.) given an IMSI — similar
// to ATI but keyed by IMSI+LMSI rather than by MSISDN/IMSI identity.
type ProvideSubscriberInfo struct {
	IMSI          string        // mandatory (TBCD)
	LMSI          HexBytes      // [1] 4 octets; nil if absent
	RequestedInfo RequestedInfo // mandatory (reuses ATI RequestedInfo)
	CallPriority  *int          // [4] EMLPP-Priority; Parse maps 7..15 to 4 (§17.7.8); nil if absent
}

// ProvideSubscriberInfoRes represents a ProvideSubscriberInfo response (opCode 70).
type ProvideSubscriberInfoRes struct {
	SubscriberInfo SubscriberInfo // mandatory (reuses ATI SubscriberInfo)
}

// SubscriberInfo contains subscriber information returned by ATI (opCode 71).
// An HLR caller discards LocationInformation, SubscriberState and
// MsClassmark2 received from an SGSN or MME (via an IWF), and
// LocationInformationGPRS, PsSubscriberState, GprsMSClass and
// LocationInformationEPS outside LocationInformation received from a VLR
// (CSLocationInformation.LocationInformationEPS is not discarded). It also
// discards parameters it did not request (3GPP TS 29.002 V19.1.0 §17.7.1).
type SubscriberInfo struct {
	LocationInformation              *CSLocationInformation            // [0]
	SubscriberState                  *SubscriberStateInfo              // [1]
	LocationInformationGPRS          *GPRSLocationInformation          // [3]
	PsSubscriberState                *PsSubscriberState                // [4] CHOICE
	IMEI                             string                            // [5] digits; empty if absent (15 digits, or 16 with the SVN; Parse keeps a non-zero spare digit; Marshal rejects a non-zero spare digit, see identity.ErrIMEISpareDigitNotZero)
	MsClassmark2                     HexBytes                          // [6] raw octets; nil if absent
	GprsMSClass                      *GprsMSClass                      // [7]
	MnpInfoRes                       *MnpInfoRes                       // [8]
	ImsVoiceOverPSSessionsIndication *ImsVoiceOverPSSessionsIndication // [9]
	LastUEActivityTime               HexBytes                          // [10] Time: four octets of NTP seconds since 1900-01-01 UTC; 2036 era wrap (RFC 6733 §4.3.1; TS 29.002 §17.7.8); nil if absent
	LastRATType                      *UsedRatType                      // [11]
	EpsSubscriberState               *PsSubscriberState                // [12] CHOICE
	LocationInformationEPS           *EPSLocationInformation           // [13]
	TimeZone                         HexBytes                          // [14] raw octet; nil if absent
	DaylightSavingTime               *DaylightSavingTime               // [15] TS 29.002 V19.1.0 §17.7.1; nil if absent
	LocationInformation5GS           *LocationInformation5GS           // [16]
}

// PsSubscriberState is the PS-SubscriberState CHOICE (opCode 71).
// Set exactly one alternative. The PDP-ContextInfoList alternatives carry
// opaque gsm_map.PDPContextInfo bytes, exactly as received from Parse
// (3GPP TS 29.002 V19.1.0 §17.1.4; ITU-T X.690 (02/2021) §8.12). Marshal
// freshly encodes them and refuses content needing schema-dependent repair
// (X.690 §§10.3, 11.6), so a parsed value carrying such content does not
// marshal. Every extension is kept: TS 29.002 §17.7.11 has the receiver
// discard the private extensions it does not support, and only the caller
// knows which it supports.
type PsSubscriberState struct {
	NotProvidedFromSGSNorMME         bool                // [0] NULL
	PsDetached                       bool                // [1] NULL
	PsAttachedNotReachableForPaging  bool                // [2] NULL
	PsAttachedReachableForPaging     bool                // [3] NULL
	PsPDPActiveNotReachableForPaging []HexBytes          // [4] opaque PDP-ContextInfo entries: Parse returns bytes as received; Marshal requires BER per 3GPP TS 29.002 V19.1.0 §17.1.1 and freshly encodes
	PsPDPActiveReachableForPaging    []HexBytes          // [5] opaque PDP-ContextInfo entries, as for [4]
	NetDetNotReachable               *NotReachableReason // untagged, TS 29.002 V19.1.0 §17.7.1
}

// MnpInfoRes is the MNPInfoRes SEQUENCE (opCode 71, number portability result).
type MnpInfoRes struct {
	RouteingNumber          HexBytes                 // [0] raw bytes
	IMSI                    string                   // [1] TBCD-decoded
	MSISDN                  string                   // [2] ISDN
	MSISDNNature            uint8                    // address nature indicator
	MSISDNPlan              uint8                    // numbering plan indicator
	NumberPortabilityStatus *NumberPortabilityStatus // [3] enum
}

// ImsVoiceOverPSSessionsIndication per 3GPP TS 29.002 (opCode 71).
// PSI result Marshal rejects unknown; Parse retains it (§17.7.1).
type ImsVoiceOverPSSessionsIndication = gsm_map.IMSVoiceOverPSSessionsInd

const (
	IMSVoiceOverPSNotSupported ImsVoiceOverPSSessionsIndication = gsm_map.IMSVoiceOverPSSessionsIndImsVoiceOverPSSessionsNotSupported
	IMSVoiceOverPSSupported    ImsVoiceOverPSSessionsIndication = gsm_map.IMSVoiceOverPSSessionsIndImsVoiceOverPSSessionsSupported
	IMSVoiceOverPSUnknown      ImsVoiceOverPSSessionsIndication = gsm_map.IMSVoiceOverPSSessionsIndUnknown
)

// DaylightSavingTime is non-extensible (TS 29.002 V19.1.0 §17.7.1).
type DaylightSavingTime = gsm_map.DaylightSavingTime

const (
	DaylightSavingTimeNoAdjustment           DaylightSavingTime = gsm_map.DaylightSavingTimeNoAdjustment
	DaylightSavingTimePlusOneHourAdjustment  DaylightSavingTime = gsm_map.DaylightSavingTimePlusOneHourAdjustment
	DaylightSavingTimePlusTwoHoursAdjustment DaylightSavingTime = gsm_map.DaylightSavingTimePlusTwoHoursAdjustment
)

// GprsMSClass is the GPRSMSClass SEQUENCE (opCode 71).
type GprsMSClass struct {
	MSNetworkCapability     HexBytes // [0] mandatory
	MSRadioAccessCapability HexBytes // [1] optional
}

// UserCSGInformation is the UserCSGInformation SEQUENCE (opCode 71).
type UserCSGInformation struct {
	CsgID      HexBytes // [0] CSG-Id BIT STRING (raw bytes)
	CsgIDBits  int      // BitLength; CsgID holds exactly (CsgIDBits+7)/8 octets
	AccessMode HexBytes // [2]
	CMI        HexBytes // [3]
}

// LocationInformation5GS is the LocationInformation5GS SEQUENCE (opCode 71).
// The caller sets CurrentLocationRetrieved when location information was
// retrieved after successful paging (3GPP TS 29.002 V19.1.0 §17.7.1).
type LocationInformation5GS struct {
	NrCellGlobalIdentity     HexBytes     // [0]
	EUtranCellGlobalIdentity HexBytes     // [1]
	GeographicalInformation  HexBytes     // [2] 8 octets, TS 23.032 ellipsoid point with uncertainty circle
	GeodeticInformation      HexBytes     // [3]
	AmfAddress               HexBytes     // [4] FQDN
	TrackingAreaIdentity     HexBytes     // [5]
	CurrentLocationRetrieved bool         // [6] NULL
	AgeOfLocationInformation *int         // [7] minutes
	VplmnID                  HexBytes     // [8] 3 octets
	LocalTimeZone            HexBytes     // [9]
	RatType                  *UsedRatType // [10]
	NrTrackingAreaIdentity   HexBytes     // [12]
}

// SubscriberStateInfo represents the subscriber state CHOICE.
type SubscriberStateInfo struct {
	State              SubscriberState
	NotReachableReason *NotReachableReason // TS 29.002 V19.1.0 §17.7.1; set only for StateNetDetNotReachable
}

// SubscriberState selects a SubscriberState CHOICE alternative
// (TS 29.002 V19.1.0 §17.7.1); its values are local selectors.
type SubscriberState int

const (
	StateAssumedIdle        SubscriberState = 0
	StateCamelBusy          SubscriberState = 1
	StateNetDetNotReachable SubscriberState = 2
	StateNotProvidedFromVLR SubscriberState = 3
)

// NotReachableReason is non-extensible (TS 29.002 V19.1.0 §17.7.1).
type NotReachableReason = gsm_map.NotReachableReason

const (
	NotReachableReasonMsPurged       NotReachableReason = gsm_map.NotReachableReasonMsPurged
	NotReachableReasonImsiDetached   NotReachableReason = gsm_map.NotReachableReasonImsiDetached
	NotReachableReasonRestrictedArea NotReachableReason = gsm_map.NotReachableReasonRestrictedArea
	NotReachableReasonNotRegistered  NotReachableReason = gsm_map.NotReachableReasonNotRegistered
)

// CSLocationInformation is the LocationInformation SEQUENCE of 3GPP TS 29.002
// V19.1.0 §17.7.1: the CS domain location in SubscriberInfo (ATI, PSI and
// SRI results) and in PurgeMS. LocationInformationEPS [10] carries the
// E-UTRAN cell, tracking area and MME name beside the CS fields. §17.7.1
// requires CellGlobalId, LAI, AgeOfLocationInformation,
// GeographicalInformation, GeodeticInformation and CurrentLocationRetrieved
// to be absent beside it, so Marshal returns
// ErrCSLocationInformationEPSConflictingFields otherwise; the clause's
// exception, an LAI in a MAP-NOTE-MM-EVENT, is not an operation this package
// implements. Parse keeps what it receives. The caller omits
// LocationInformationEPS when locationInformationEPS-Supported was not
// requested.
type CSLocationInformation struct {
	AgeOfLocationInformation *int   // minutes; nil if absent
	VlrNumber                string // decoded; empty if absent
	VlrNumberNature          uint8
	VlrNumberPlan            uint8
	MscNumber                string // decoded; empty if absent
	MscNumberNature          uint8
	MscNumberPlan            uint8
	GeographicalInformation  HexBytes                // raw 8 octets, TS 23.032 ellipsoid point with uncertainty circle; nil if absent
	GeodeticInformation      HexBytes                // raw 10 octets; nil if absent
	CellGlobalId             HexBytes                // raw fixed-length cell ID or SAI; empty if absent
	LAI                      HexBytes                // raw 5-octet LAI; empty if absent
	LocationNumber           HexBytes                // raw octets; nil if absent
	SelectedLSAId            HexBytes                // [5] LSAIdentity; nil if absent
	LocationInformationEPS   *EPSLocationInformation // [10]; nil if absent
	UserCSGInformation       *UserCSGInformation     // [11]
	// The caller sets CurrentLocationRetrieved when location information was
	// retrieved after successful paging (3GPP TS 29.002 V19.1.0 §17.7.1).
	CurrentLocationRetrieved bool
	SAIPresent               bool
}

// EPSLocationInformation contains EPS/LTE location data.
type EPSLocationInformation struct {
	AgeOfLocationInformation *int     // minutes; nil if absent
	EUtranCellGlobalIdentity HexBytes // raw 7 octets; nil if absent
	TrackingAreaIdentity     HexBytes // raw 5 octets; nil if absent
	GeographicalInformation  HexBytes // raw 8 octets, TS 23.032 ellipsoid point with uncertainty circle; nil if absent
	GeodeticInformation      HexBytes // raw 10 octets; nil if absent
	// The caller sets CurrentLocationRetrieved when location information was
	// retrieved after successful paging (3GPP TS 29.002 V19.1.0 §17.7.1).
	CurrentLocationRetrieved bool
	MmeName                  HexBytes // raw DiameterIdentity FQDN (RFC 6733 §4.3.1); nil if absent
}

// GPRSLocationInformation contains GPRS domain location data (opCode 71).
type GPRSLocationInformation struct {
	AgeOfLocationInformation *int     // minutes; nil if absent
	CellGlobalId             HexBytes // raw fixed-length cell ID or SAI; empty if absent
	LAI                      HexBytes // raw 5-octet LAI; empty if absent
	RouteingAreaIdentity     HexBytes // raw octets; nil if absent
	GeographicalInformation  HexBytes // raw 8 octets, TS 23.032 ellipsoid point with uncertainty circle; nil if absent
	GeodeticInformation      HexBytes // raw 10 octets; nil if absent
	SgsnNumber               string   // decoded; empty if absent
	SgsnNumberNature         uint8
	SgsnNumberPlan           uint8
	SelectedLSAIdentity      HexBytes            // [4] LSAIdentity; nil if absent
	UserCSGInformation       *UserCSGInformation // [10]
	// The caller sets CurrentLocationRetrieved when location information was
	// retrieved after successful paging (3GPP TS 29.002 V19.1.0 §17.7.1).
	CurrentLocationRetrieved bool
	SAIPresent               bool
}

// --- SendRoutingInfo (opCode 22) supporting types ---

// InterrogationType per 3GPP TS 29.002 V19.1.0 §17.7.3. It is not
// extensible: Marshal and Parse reject any other value with the codec's
// *ber.ValidationError.
type InterrogationType = gsm_map.InterrogationType

const (
	InterrogationBasicCall  InterrogationType = gsm_map.InterrogationTypeBasicCall
	InterrogationForwarding InterrogationType = gsm_map.InterrogationTypeForwarding
)

// ForwardingReason per 3GPP TS 29.002 V19.1.0 §17.7.3. It is not
// extensible: Marshal and Parse reject any other value with the codec's
// *ber.ValidationError.
type ForwardingReason = gsm_map.ForwardingReason

const (
	ForwardingNotReachable ForwardingReason = gsm_map.ForwardingReasonNotReachable
	ForwardingBusy         ForwardingReason = gsm_map.ForwardingReasonBusy
	ForwardingNoReply      ForwardingReason = gsm_map.ForwardingReasonNoReply
)

// NumberPortabilityStatus per 3GPP TS 29.002.
type NumberPortabilityStatus = gsm_map.NumberPortabilityStatus

const (
	MnpNotKnownToBePorted                  NumberPortabilityStatus = gsm_map.NumberPortabilityStatusNotKnownToBePorted
	MnpOwnNumberPortedOut                  NumberPortabilityStatus = gsm_map.NumberPortabilityStatusOwnNumberPortedOut
	MnpForeignNumberPortedToForeignNetwork NumberPortabilityStatus = gsm_map.NumberPortabilityStatusForeignNumberPortedToForeignNetwork
	MnpOwnNumberNotPortedOut               NumberPortabilityStatus = gsm_map.NumberPortabilityStatusOwnNumberNotPortedOut
	MnpForeignNumberPortedIn               NumberPortabilityStatus = gsm_map.NumberPortabilityStatusForeignNumberPortedIn
)

// UnavailabilityCause per 3GPP TS 29.002.
type UnavailabilityCause = gsm_map.UnavailabilityCause

const (
	UnavailBearerServiceNotProvisioned UnavailabilityCause = gsm_map.UnavailabilityCauseBearerServiceNotProvisioned
	UnavailTeleserviceNotProvisioned   UnavailabilityCause = gsm_map.UnavailabilityCauseTeleserviceNotProvisioned
	UnavailAbsentSubscriber            UnavailabilityCause = gsm_map.UnavailabilityCauseAbsentSubscriber
	UnavailBusySubscriber              UnavailabilityCause = gsm_map.UnavailabilityCauseBusySubscriber
	UnavailCallBarred                  UnavailabilityCause = gsm_map.UnavailabilityCauseCallBarred
	UnavailCugReject                   UnavailabilityCause = gsm_map.UnavailabilityCauseCugReject
)

// SuppressMTSSFlags is the SuppressMTSS BIT STRING (bits 0..1 defined).
type SuppressMTSSFlags struct {
	SuppressCUG  bool
	SuppressCCBS bool
}

// AllowedServicesFlags is the AllowedServices BIT STRING.
type AllowedServicesFlags struct {
	FirstServiceAllowed  bool
	SecondServiceAllowed bool
}

// CugCheckInfo corresponds to CUG-CheckInfo SEQUENCE.
type CugCheckInfo struct {
	CugInterlock      HexBytes // CUG-Interlock, 4 octets
	CugOutgoingAccess bool
}

// ExtBasicServiceCode is the Ext-BasicServiceCode CHOICE.
// Set exactly one of ExtBearerService or ExtTeleservice.
type ExtBasicServiceCode struct {
	ExtBearerService HexBytes // Ext-BearerServiceCode, 1..5 octets
	ExtTeleservice   HexBytes // Ext-TeleserviceCode,   1..5 octets
}

// ExternalSignalInfo per ASN.1 SEQUENCE. ProtocolId is not extensible:
// Marshal and Parse reject a ProtocolID outside 1..4 with the codec's
// *ber.ValidationError.
// 3GPP TS 29.002 V19.1.0 §17.7.8: "Value 3 is reserved and must not be
// used", so Marshal also rejects gsm-BSSMAP (ErrProtocolIDReserved), while
// Parse keeps a received 3, a listed value.
type ExternalSignalInfo struct {
	ProtocolID ProtocolID // ProtocolId, TS 29.002 V19.1.0 §17.7.8
	SignalInfo HexBytes   // octet string
}

// ExtExternalSignalInfo per ASN.1 SEQUENCE.
type ExtExternalSignalInfo struct {
	ExtProtocolID ExtProtocolID // Ext-ProtocolId, TS 29.002 V19.1.0 §17.7.8
	SignalInfo    HexBytes
}

// ProtocolID is non-extensible (TS 29.002 V19.1.0 §17.7.8 ProtocolId).
type ProtocolID = gsm_map.ProtocolId

const (
	ProtocolIDGsm0408    ProtocolID = gsm_map.ProtocolIdGsm0408
	ProtocolIDGsm0806    ProtocolID = gsm_map.ProtocolIdGsm0806
	ProtocolIDGsmBSSMAP  ProtocolID = gsm_map.ProtocolIdGsmBSSMAP
	ProtocolIDEts3001021 ProtocolID = gsm_map.ProtocolIdEts3001021
)

// ExtProtocolID is Ext-ProtocolId (TS 29.002 V19.1.0 §17.7.8).
type ExtProtocolID = gsm_map.ExtProtocolId

const ExtProtocolIDEts300356 ExtProtocolID = gsm_map.ExtProtocolIdEts300356

// SriCamelInfo mirrors the CamelInfo SEQUENCE used in SRI.
type SriCamelInfo struct {
	SupportedCamelPhases SupportedCamelPhases // reuses existing type
	SuppressTCSI         bool
	OfferedCamel4CSIs    *OfferedCamel4CSIs
}

// ExtendedRoutingInfo is the CHOICE ExtendedRoutingInfo.
// Set exactly one of RoutingInfo or CamelRoutingInfo.
type ExtendedRoutingInfo struct {
	RoutingInfo      *RoutingInfo
	CamelRoutingInfo *CamelRoutingInfo
}

// RoutingInfo is the CHOICE RoutingInfo.
// Set exactly one of RoamingNumber (non-empty) or ForwardingData (non-nil).
type RoutingInfo struct {
	RoamingNumber       string
	RoamingNumberNature uint8
	RoamingNumberPlan   uint8
	ForwardingData      *ForwardingData
}

// ForwardingData SEQUENCE.
type ForwardingData struct {
	// A GMSC supporting CAMEL Phase 2 does not check the format of the number
	// from an HLR that supports it too (3GPP TS 29.002 V19.1.0 §17.7.3), but
	// Parse rejects a number with no digits or a filler before its last digit.
	ForwardedToNumber           string
	ForwardedToNumberNature     uint8
	ForwardedToNumberPlan       uint8
	ForwardedToSubaddress       HexBytes
	ForwardingOptions           HexBytes // 1 octet
	LongForwardedToNumber       string   // FTN-AddressString digits; TS 29.002 V19.1.0 §17.7.8
	LongForwardedToNumberNature uint8
	LongForwardedToNumberPlan   uint8
}

// CamelRoutingInfo SEQUENCE.
type CamelRoutingInfo struct {
	ForwardingData            *ForwardingData
	GmscCamelSubscriptionInfo GmscCamelSubscriptionInfo
}

// OBcsmTriggerDetectionPoint per 3GPP TS 29.002. Subset of values used in
// the MAP CAMEL subscription info; additional TDPs exist in CAP itself.
// The encoder accepts only the listed values; the decoder ignores an
// O-BcsmCamelTDPData or O-BcsmCamelTDP-Criteria carrying any other value
// (3GPP TS 29.002 V19.1.0 §17.7.1).
type OBcsmTriggerDetectionPoint = gsm_map.OBcsmTriggerDetectionPoint

const (
	OBcsmTriggerCollectedInfo      OBcsmTriggerDetectionPoint = gsm_map.OBcsmTriggerDetectionPointCollectedInfo
	OBcsmTriggerRouteSelectFailure OBcsmTriggerDetectionPoint = gsm_map.OBcsmTriggerDetectionPointRouteSelectFailure
)

// TBcsmTriggerDetectionPoint per 3GPP TS 29.002. The encoder accepts only
// the listed values; the decoder ignores a T-BcsmCamelTDPData carrying any
// other value (3GPP TS 29.002 V19.1.0 §17.7.1).
type TBcsmTriggerDetectionPoint = gsm_map.TBcsmTriggerDetectionPoint

const (
	TBcsmTriggerTermAttemptAuthorized TBcsmTriggerDetectionPoint = gsm_map.TBcsmTriggerDetectionPointTermAttemptAuthorized
	TBcsmTriggerTBusy                 TBcsmTriggerDetectionPoint = gsm_map.TBcsmTriggerDetectionPointTBusy
	TBcsmTriggerTNoAnswer             TBcsmTriggerDetectionPoint = gsm_map.TBcsmTriggerDetectionPointTNoAnswer
)

// DefaultCallHandling per 3GPP TS 29.002.
// ENUMERATED { continueCall(0), releaseCall(1), ... }. Per 3GPP TS 29.002
// V19.1.0 §17.7.1 exception handling, values 2..31 are treated as
// continueCall and values > 31 as releaseCall on decode — the decoder maps
// them accordingly, keeps a negative value (the type is extensible, §17.1.4)
// and the encoder rejects anything outside 0..1.
type DefaultCallHandling = gsm_map.DefaultCallHandling

const (
	DefaultCallHandlingContinueCall DefaultCallHandling = gsm_map.DefaultCallHandlingContinueCall
	DefaultCallHandlingReleaseCall  DefaultCallHandling = gsm_map.DefaultCallHandlingReleaseCall
)

// CallTypeCriteria per 3GPP TS 29.002 (O-BcsmCamelTDP-Criteria).
type CallTypeCriteria = gsm_map.CallTypeCriteria

const (
	CallTypeCriteriaForwarded    CallTypeCriteria = gsm_map.CallTypeCriteriaForwarded
	CallTypeCriteriaNotForwarded CallTypeCriteria = gsm_map.CallTypeCriteriaNotForwarded
)

// MatchType per 3GPP TS 29.002 (DestinationNumberCriteria).
type MatchType = gsm_map.MatchType

const (
	MatchTypeInhibiting MatchType = gsm_map.MatchTypeInhibiting
	MatchTypeEnabling   MatchType = gsm_map.MatchTypeEnabling
)

// DestinationNumberCriteria per 3GPP TS 29.002.
// At least one of DestinationNumberList or DestinationNumberLengthList must
// be present when sending this criteria SEQUENCE. Parse preserves list absence
// (3GPP TS 29.002 V19.1.0 §17.7.1). Each DestinationNumberList
// entry is an ISDN-AddressString of 1..9 octets, at most 16 digits; Marshal
// and Parse reject a longer one with the codec's *ber.ValidationError.
type DestinationNumberCriteria struct {
	MatchType                   MatchType    // mandatory
	DestinationNumberList       []ISDNNumber // [1] list of destination numbers
	DestinationNumberLengthList []int        // [2] list of number lengths (1..15)
}

// ISDNNumber is an ISDN-AddressString entry of a list: the
// DestinationNumberList of CAMEL criteria and the GMLC-List.
type ISDNNumber struct {
	Digits string
	Nature uint8
	Plan   uint8
}

// OBcsmCamelTDPData per 3GPP TS 29.002. Originating BCSM CAMEL Trigger
// Detection Point descriptor — each entry pairs a trigger with the gsmSCF
// address to notify and a default call-handling action.
type OBcsmCamelTDPData struct {
	OBcsmTriggerDetectionPoint OBcsmTriggerDetectionPoint // mandatory
	ServiceKey                 int64                      // mandatory (0..2147483647)
	GsmSCFAddress              string                     // mandatory ISDN-AddressString
	GsmSCFAddressNature        uint8
	GsmSCFAddressPlan          uint8
	DefaultCallHandling        DefaultCallHandling // mandatory
}

// OCSI (O-CSI) per 3GPP TS 29.002. Originating CAMEL Subscription Info.
// A received O-CSI whose every OBcsmCamelTDPData is ignored decodes as
// absent. A received CamelCapabilityHandling above 4 decodes as 4
// (3GPP TS 29.002 V19.1.0 §17.7.1); the same holds for every CSI below.
//
// 3GPP TS 29.002 V19.1.0 §17.7.1: "notificationtoCSE and csiActive shall not
// be present when O-CSI is sent to VLR/GMSC.
// They may only be included in ATSI/ATM ack/NSDC message." No implemented
// message is an AnyTimeSubscriptionInterrogation, AnyTimeModification ack or
// NoteSubscriberDataModified, so the type has no field for the two flags.
// Parse drops them: the clause gives the receiver no rule, and they mean
// nothing to the node the CSI is sent to.
type OCSI struct {
	OBcsmCamelTDPDataList   []OBcsmCamelTDPData // mandatory, 1..10 entries
	CamelCapabilityHandling *int                // [0] phase (1..4); nil if absent
}

// OBcsmCamelTDPCriteria per 3GPP TS 29.002. Selection criteria for an
// O-BcsmCamelTDP invocation. Empty optional fields are omitted on the wire.
type OBcsmCamelTDPCriteria struct {
	OBcsmTriggerDetectionPoint OBcsmTriggerDetectionPoint // mandatory
	DestinationNumberCriteria  *DestinationNumberCriteria // [0]
	BasicServiceCriteria       []ExtBasicServiceCode      // [1]
	CallTypeCriteria           *CallTypeCriteria          // [2]
	OCauseValueCriteria        []int                      // [3] list of CauseValue bytes (0..127)
}

// TBcsmCamelTDPData per 3GPP TS 29.002. Terminating BCSM CAMEL TDP descriptor.
type TBcsmCamelTDPData struct {
	TBcsmTriggerDetectionPoint TBcsmTriggerDetectionPoint // mandatory
	ServiceKey                 int64                      // mandatory
	GsmSCFAddress              string                     // mandatory ISDN-AddressString
	GsmSCFAddressNature        uint8
	GsmSCFAddressPlan          uint8
	DefaultCallHandling        DefaultCallHandling // mandatory
}

// TCSI (T-CSI) per 3GPP TS 29.002. Terminating CAMEL Subscription Info.
// A received T-CSI whose every TBcsmCamelTDPData is ignored decodes as
// absent.
//
// 3GPP TS 29.002 V19.1.0 §17.7.1: "notificationToCSE and csi-Active shall
// not be present when VT-CSI/T-CSI is sent to VLR/GMSC.
// They may only be included in ATSI/ATM ack/NSDC message." No implemented
// message is an AnyTimeSubscriptionInterrogation, AnyTimeModification ack or
// NoteSubscriberDataModified, so the type has no field for the two flags.
// Parse drops them: the clause gives the receiver no rule, and they mean
// nothing to the node the CSI is sent to.
type TCSI struct {
	TBcsmCamelTDPDataList   []TBcsmCamelTDPData // mandatory, 1..10 entries
	CamelCapabilityHandling *int                // [0] phase (1..4); nil if absent
}

// TBcsmCamelTDPCriteria per 3GPP TS 29.002. Selection criteria for a
// T-BCSM CAMEL TDP invocation.
type TBcsmCamelTDPCriteria struct {
	TBcsmTriggerDetectionPoint TBcsmTriggerDetectionPoint // mandatory
	BasicServiceCriteria       []ExtBasicServiceCode      // [0]
	TCauseValueCriteria        []int                      // [1] list of CauseValue bytes (0..127)
}

// DPAnalysedInfoCriterium per 3GPP TS 29.002. Entry in DCSI's
// DPAnalysedInfoCriteriaList — fires when a dialled number matches.
type DPAnalysedInfoCriterium struct {
	DialledNumber       string // mandatory ISDN-AddressString
	DialledNumberNature uint8
	DialledNumberPlan   uint8
	ServiceKey          int64  // mandatory
	GsmSCFAddress       string // mandatory
	GsmSCFAddressNature uint8
	GsmSCFAddressPlan   uint8
	DefaultCallHandling DefaultCallHandling // mandatory
}

// DCSI (D-CSI) per 3GPP TS 29.002. Dialled-number CAMEL Subscription Info.
//
// 3GPP TS 29.002 V19.1.0 §17.7.1: "DP-AnalysedInfoCriteria and
// camelCapabilityHandling shall be present in the D-CSI sequence. If D-CSI is
// segmented, then the first segment shall contain dp-AnalysedInfoCriteriaList
// and camelCapabilityHandling. Subsequent segments shall not contain
// camelCapabilityHandling, but may contain dp-AnalysedInfoCriteriaList." A
// message may hold any segment, so a nil list and a nil
// CamelCapabilityHandling are absent on the wire and back, and the presence
// rules of the reassembled D-CSI are the caller's to check. Only an
// unsegmented D-CSI or its first segment carries CamelCapabilityHandling, and
// both carry the list, so Marshal rejects capability without a list
// (ErrCamelDCSICapabilityHandlingWithoutList). Parse preserves list absence.
//
// 3GPP TS 29.002 V19.1.0 §17.7.1: "notificationToCSE and csi-Active shall
// not be present when D-CSI is sent to VLR/GMSC.
// They may only be included in ATSI/ATM ack/NSDC message." No implemented
// message is an AnyTimeSubscriptionInterrogation, AnyTimeModification ack or
// NoteSubscriberDataModified, so the type has no field for the two flags.
// Parse drops them: the clause gives the receiver no rule, and they mean
// nothing to the node the CSI is sent to.
type DCSI struct {
	DPAnalysedInfoCriteriaList []DPAnalysedInfoCriterium // [0] 1..10 entries; nil = absent
	CamelCapabilityHandling    *int                      // [1] phase (1..4); nil = absent
}

// GmscCamelSubscriptionInfo per 3GPP TS 29.002. Carries the CAMEL
// subscription information reported to the GMSC for call routing.
// Fields are typed SEQUENCEs with full field coverage; the lossy opaque
// The field uses typed CAMEL subscription data.
type GmscCamelSubscriptionInfo struct {
	TCSI                      *TCSI                   // [0]
	OCSI                      *OCSI                   // [1]
	OBcsmCamelTDPCriteriaList []OBcsmCamelTDPCriteria // [3]
	TBcsmCamelTDPCriteriaList []TBcsmCamelTDPCriteria // [4]
	DCSI                      *DCSI                   // [5]
}

// SSCSI (SS-CSI) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Supplementary Service CAMEL Subscription Info.
//
// 3GPP TS 29.002 V19.1.0 §17.7.1 SS-EventList defines actions for
// ectSS-Code, multiPTYSS-Code, cdSS-Code and ccbsSS-Code: "all other SS
// codes shall be ignored". "When SS-CSI is sent to the VLR, it shall not
// contain a marking for ccbs. If the VLR receives SS-CSI containing a
// marking for ccbs, the VLR shall discard the ccbs marking in SS-CSI." The
// package carries SS-CSI only in the VlrCamelSubscriptionInfo of
// InsertSubscriberData, sent to the VLR: Marshal sends SsCodeECT,
// SsCodeMultiPTY and SsCodeCD only (ErrSSCSICCBSToVLR, ErrSSEventUnlisted),
// and Parse drops every other code. An SS-CSI arms its events only through
// SsEventList, so one left with no code decodes as absent.
//
// 3GPP TS 29.002 V19.1.0 §17.7.1: "notificationToCSE and csi-Active shall
// not be present when SS-CSI is sent to VLR.
// They may only be included in ATSI/ATM ack/NSDC message." No implemented
// message is an AnyTimeSubscriptionInterrogation, AnyTimeModification ack or
// NoteSubscriberDataModified, so the type has no field for the two flags.
// Parse drops them: the clause gives the receiver no rule, and they mean
// nothing to the node the CSI is sent to.
type SSCSI struct {
	SsEventList         []SsCode // mandatory, 1..10 entries
	GsmSCFAddress       string   // mandatory ISDN-AddressString
	GsmSCFAddressNature uint8
	GsmSCFAddressPlan   uint8
}

// MMCode is an MM-Code, OCTET STRING (SIZE (1)), naming a Mobility
// Management event (3GPP TS 29.002 V19.1.0 §17.7.1). "If the MSC receives
// any other MM-code than the ones listed above for the CS domain, then the
// MSC shall ignore that MM-code. If the SGSN receives any other MM-code than
// the ones listed above for the PS domain, then the SGSN shall ignore that
// MM-code." An M-CSI goes to the VLR and carries the CS domain codes; an
// MG-CSI goes to the SGSN and carries the PS domain codes. Marshal sends
// only those (ErrMCSIMMCodeInvalid, ErrMGCSIMMCodeInvalid) and Parse drops
// any other. The CSI arms its events only through MobilityTriggers, so one
// left with no MM-Code decodes as absent.
type MMCode byte

// CS domain MM-Codes, for an M-CSI (TS 29.002 V19.1.0 §17.7.1).
const (
	MMCodeLocationUpdateInSameVLR    MMCode = 0x00
	MMCodeLocationUpdateToOtherVLR   MMCode = 0x01
	MMCodeIMSIAttach                 MMCode = 0x02
	MMCodeMSInitiatedIMSIDetach      MMCode = 0x03
	MMCodeNetworkInitiatedIMSIDetach MMCode = 0x04
)

// PS domain MM-Codes, for an MG-CSI (TS 29.002 V19.1.0 §17.7.1).
const (
	MMCodeRouteingAreaUpdateInSameSGSN                      MMCode = 0x80
	MMCodeRouteingAreaUpdateToOtherSGSNUpdateFromNewSGSN    MMCode = 0x81
	MMCodeRouteingAreaUpdateToOtherSGSNDisconnectByDetach   MMCode = 0x82
	MMCodeGPRSAttach                                        MMCode = 0x83
	MMCodeMSInitiatedGPRSDetach                             MMCode = 0x84
	MMCodeNetworkInitiatedGPRSDetach                        MMCode = 0x85
	MMCodeNetworkInitiatedTransferToMSNotReachableForPaging MMCode = 0x86
)

// MCSI (M-CSI) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Mobility-events CAMEL Subscription Info. MobilityTriggers carries CS domain
// MM-Codes only (see MMCode).
//
// 3GPP TS 29.002 V19.1.0 §17.7.1: "notificationToCSE and csi-Active shall
// not be present when M-CSI is sent to VLR.
// They may only be included in ATSI/ATM ack/NSDC message." No implemented
// message is an AnyTimeSubscriptionInterrogation, AnyTimeModification ack or
// NoteSubscriberDataModified, so the type has no field for the two flags.
// Parse drops them: the clause gives the receiver no rule, and they mean
// nothing to the node the CSI is sent to.
type MCSI struct {
	MobilityTriggers    []MMCode // mandatory 1..10 CS domain MM-Codes
	ServiceKey          int64    // mandatory 0..2147483647
	GsmSCFAddress       string   // [0] mandatory ISDN-AddressString
	GsmSCFAddressNature uint8
	GsmSCFAddressPlan   uint8
}

// DefaultSMSHandling per 3GPP TS 29.002 V19.1.0 §17.7.1.
// ENUMERATED { continueTransaction(0), releaseTransaction(1), ... }.
// Per spec exception handling, values 2..31 are treated as
// continueTransaction and values > 31 as releaseTransaction on decode —
// the decoder maps them accordingly, keeps a negative value (the type is
// extensible, 3GPP TS 29.002 V19.1.0 §17.1.4) and the encoder rejects
// anything outside 0..1.
type DefaultSMSHandling = gsm_map.DefaultSMSHandling

const (
	DefaultSMSHandlingContinueTransaction DefaultSMSHandling = gsm_map.DefaultSMSHandlingContinueTransaction
	DefaultSMSHandlingReleaseTransaction  DefaultSMSHandling = gsm_map.DefaultSMSHandlingReleaseTransaction
)

// SMSTriggerDetectionPoint per 3GPP TS 29.002 V19.1.0 §17.7.1.
// ENUMERATED { sms-CollectedInfo(1), sms-DeliveryRequest(2), ... }.
// MO-SMS-CSI entries carry sms-CollectedInfo; MT-SMS-CSI entries and
// MT-smsCAMELTDP-Criteria carry sms-DeliveryRequest. The encoder rejects any
// other value, and the decoder ignores the entry carrying it (3GPP TS
// 29.002 V19.1.0 §17.7.1).
type SMSTriggerDetectionPoint = gsm_map.SMSTriggerDetectionPoint

const (
	SMSTriggerDetectionPointSmsCollectedInfo   SMSTriggerDetectionPoint = gsm_map.SMSTriggerDetectionPointSmsCollectedInfo
	SMSTriggerDetectionPointSmsDeliveryRequest SMSTriggerDetectionPoint = gsm_map.SMSTriggerDetectionPointSmsDeliveryRequest
)

// SMSCAMELTDPData per 3GPP TS 29.002 V19.1.0 §17.7.1.
// One SMS CAMEL trigger detection point entry.
type SMSCAMELTDPData struct {
	SmsTriggerDetectionPoint SMSTriggerDetectionPoint // [0] mandatory
	ServiceKey               int64                    // [1] mandatory 0..2147483647
	GsmSCFAddress            string                   // [2] mandatory ISDN-AddressString
	GsmSCFAddressNature      uint8
	GsmSCFAddressPlan        uint8
	DefaultSMSHandling       DefaultSMSHandling // [3] mandatory
}

// SMSCSI (SMS-CSI) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Used for both mo-sms-CSI and mt-sms-CSI fields on the VLR.
//
// 3GPP TS 29.002 V19.1.0 §17.7.1: "SMS-CAMEL-TDP-Data and
// camelCapabilityHandling shall be present in the SMS-CSI sequence. If
// SMS-CSI is segmented, sms-CAMEL-TDP-DataList and camelCapabilityHandling
// shall be present in the first segment". A message may hold any segment,
// so Marshal and Parse enforce neither: a nil list and a nil
// CamelCapabilityHandling are absent on the wire and back. The presence
// rules apply to the reassembled SMS-CSI and are the caller's to check. A
// received entry the receiver ignores (see SMSTriggerDetectionPoint) is
// dropped from the list.
//
// 3GPP TS 29.002 V19.1.0 §17.7.1: "notificationToCSE and csi-Active shall
// not be present when MO-SMS-CSI or MT-SMS-CSI is sent to VLR or SGSN.
// They may only be included in ATSI/ATM ack/NSDC message." No implemented
// message is an AnyTimeSubscriptionInterrogation, AnyTimeModification ack or
// NoteSubscriberDataModified, so the type has no field for the two flags.
// Parse drops them: the clause gives the receiver no rule, and they mean
// nothing to the node the CSI is sent to.
type SMSCSI struct {
	SmsCAMELTDPDataList     []SMSCAMELTDPData // [0] 1..10 entries; nil = absent
	CamelCapabilityHandling *int              // [1] phase (1..4); nil = absent
}

// MTSMSTPDUType per 3GPP TS 29.002 V19.1.0 §17.7.1.
// ENUMERATED { sms-DELIVER(0), sms-SUBMIT-REPORT(1), sms-STATUS-REPORT(2), ... }.
// TPDU-TypeCriterion exists only from CAMEL phase 4 on, where
// "sms-SUBMIT-REPORT shall not be used" (3GPP TS 29.002 V19.1.0 §17.7.1), so
// the encoder accepts only sms-DELIVER and sms-STATUS-REPORT; the decoder
// ignores a TpduTypeCriterion holding any other value, leaving it absent.
type MTSMSTPDUType = gsm_map.MTSMSTPDUType

const (
	MTSMSTPDUTypeSmsDELIVER      MTSMSTPDUType = gsm_map.MTSMSTPDUTypeSmsDELIVER
	MTSMSTPDUTypeSmsSTATUSREPORT MTSMSTPDUType = gsm_map.MTSMSTPDUTypeSmsSTATUSREPORT
)

// MTSmsCAMELTDPCriteria per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Selection criteria for an MT-SMS CAMEL invocation.
type MTSmsCAMELTDPCriteria struct {
	SmsTriggerDetectionPoint SMSTriggerDetectionPoint // mandatory
	TpduTypeCriterion        []MTSMSTPDUType          // [0] optional, 1..5 entries when present
}

// VlrCamelSubscriptionInfo per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Full typed coverage; all 11 fields are exposed. Fields with dedicated
// ASN.1 CHOICE/SEQUENCE types delegate to their own domain structs.
//
// TifCSI is a NULL marker (spec-level "tif supported"); all other
// fields are optional by spec and nil-checked by the encoder.
type VlrCamelSubscriptionInfo struct {
	OCSI                      *OCSI                   // [0]
	SsCSI                     *SSCSI                  // [2]
	OBcsmCamelTDPCriteriaList []OBcsmCamelTDPCriteria // [4]
	TifCSI                    bool                    // [3] NULL
	MCSI                      *MCSI                   // [5]
	MoSmsCSI                  *SMSCSI                 // [6]
	VtCSI                     *TCSI                   // [7]
	TBcsmCamelTDPCriteriaList []TBcsmCamelTDPCriteria // [8]
	DCSI                      *DCSI                   // [9]
	MtSmsCSI                  *SMSCSI                 // [10]
	MtSmsCAMELTDPCriteriaList []MTSmsCAMELTDPCriteria // [11] 1..10 entries, TS 29.002 §17.7.1
}

// --- Ext-SS-Info (3GPP TS 29.002 V19.1.0 §17.7.1) — 5-alternative CHOICE ---

// CliRestrictionOption per 3GPP TS 29.002 V19.1.0 §17.7.4.
// ENUMERATED { permanent(0), temporaryDefaultRestricted(1),
// temporaryDefaultAllowed(2) }.
type CliRestrictionOption = gsm_map.CliRestrictionOption

const (
	CliRestrictionPermanent                  CliRestrictionOption = gsm_map.CliRestrictionOptionPermanent
	CliRestrictionTemporaryDefaultRestricted CliRestrictionOption = gsm_map.CliRestrictionOptionTemporaryDefaultRestricted
	CliRestrictionTemporaryDefaultAllowed    CliRestrictionOption = gsm_map.CliRestrictionOptionTemporaryDefaultAllowed
)

// OverrideCategory per 3GPP TS 29.002 V19.1.0 §17.7.4.
// ENUMERATED { overrideEnabled(0), overrideDisabled(1) }.
type OverrideCategory = gsm_map.OverrideCategory

const (
	OverrideEnabled  OverrideCategory = gsm_map.OverrideCategoryOverrideEnabled
	OverrideDisabled OverrideCategory = gsm_map.OverrideCategoryOverrideDisabled
)

// SSSubscriptionOption is the SS-SubscriptionOption CHOICE
// (3GPP TS 29.002 V19.1.0 §17.7.4). Set exactly one alternative.
type SSSubscriptionOption struct {
	CliRestriction *CliRestrictionOption // [2] cliRestrictionOption
	Override       *OverrideCategory     // [1] overrideCategory
}

// IntraCUGOptions per 3GPP TS 29.002 V19.1.0 §17.7.1.
// ENUMERATED { noCUG-Restrictions(0), cugIC-CallBarred(1),
// cugOG-CallBarred(2) }.
type IntraCUGOptions = gsm_map.IntraCUGOptions

const (
	IntraCUGNoRestrictions IntraCUGOptions = gsm_map.IntraCUGOptionsNoCUGRestrictions
	IntraCUGICCallBarred   IntraCUGOptions = gsm_map.IntraCUGOptionsCugICCallBarred
	IntraCUGOGCallBarred   IntraCUGOptions = gsm_map.IntraCUGOptionsCugOGCallBarred
)

// CUGSubscription per 3GPP TS 29.002 V19.1.0 §17.7.1.
type CUGSubscription struct {
	CugIndex              int                   // mandatory 0..32767
	CugInterlock          HexBytes              // mandatory, exactly 4 octets
	IntraCUGOptions       IntraCUGOptions       // mandatory
	BasicServiceGroupList []ExtBasicServiceCode // optional, 1..32 entries when present
}

// CUGFeature per 3GPP TS 29.002 V19.1.0 §17.7.1.
type CUGFeature struct {
	BasicService         *ExtBasicServiceCode // optional
	PreferentialCUGIndex *int                 // optional 0..32767
	InterCUGRestrictions uint8                // mandatory; Parse retains bits 2..1 (§17.7.1)
}

// CUGInfo per 3GPP TS 29.002 V19.1.0 §17.7.1.
type CUGInfo struct {
	CugSubscriptionList []CUGSubscription // mandatory, 0..10 entries; nil is the empty list
	CugFeatureList      []CUGFeature      // optional, 1..32 entries when present
}

// ExtCallBarringFeature per 3GPP TS 29.002 V19.1.0 §17.7.1.
type ExtCallBarringFeature struct {
	BasicService *ExtBasicServiceCode // optional
	SsStatus     HexBytes             // [4] mandatory, 1..5 octets per Ext-SS-Status; Parse keeps octet 1 (§17.7.8)
}

// ExtCallBarInfo per 3GPP TS 29.002 V19.1.0 §17.7.1.
type ExtCallBarInfo struct {
	SsCode                 SsCode                  // mandatory
	CallBarringFeatureList []ExtCallBarringFeature // mandatory, 1..32 entries
}

// ExtForwFeature per 3GPP TS 29.002 V19.1.0 §17.7.1.
//
// ForwardedToNumber + ForwardingOptions + NoReplyConditionTime are all
// optional on the wire; the encoder writes whatever subset the caller
// populated. ForwardingOptions is 1..5 octets per spec; Parse retains
// only its first octet (§17.7.1).
// NoReplyConditionTime is 5..30 on encode
// (ErrNoReplyConditionTimeOutOfRange); the decoder maps the reserved
// 1..4 → 5 and 31..100 → 30 (3GPP TS 29.002 V19.1.0 §17.7.1).
// A VLR supporting CAMEL Phase 2 does not check the format of
// ForwardedToNumber from an HLR that supports it too (3GPP TS 29.002 V19.1.0
// §17.7.1), but Parse rejects a number with no digits or a filler before its
// last digit.
type ExtForwFeature struct {
	BasicService                *ExtBasicServiceCode // optional
	SsStatus                    HexBytes             // [4] mandatory, 1..5 octets per Ext-SS-Status; Parse keeps octet 1 (§17.7.8)
	ForwardedToNumber           string               // [5] optional ISDN-AddressString
	ForwardedToNumberNature     uint8
	ForwardedToNumberPlan       uint8
	ForwardedToSubaddress       HexBytes // [8] optional ISDN-SubaddressString
	ForwardingOptions           HexBytes // [6] optional 1..5 octets
	NoReplyConditionTime        *int     // [7] optional 5..30 (reserved wire values are mapped to 5 or 30)
	LongForwardedToNumber       string   // [10] optional FTN-AddressString
	LongForwardedToNumberNature uint8    // [10] nature of address; TS 29.002 V19.1.0 §17.7.8
	LongForwardedToNumberPlan   uint8    // [10] numbering plan
}

// ExtForwInfo per 3GPP TS 29.002 V19.1.0 §17.7.1.
type ExtForwInfo struct {
	SsCode                SsCode           // mandatory
	ForwardingFeatureList []ExtForwFeature // mandatory, 1..32 entries
}

// ExtSSData per 3GPP TS 29.002 V19.1.0 §17.7.1.
type ExtSSData struct {
	SsCode                SsCode                // mandatory
	SsStatus              HexBytes              // [4] mandatory, 1..5 octets per Ext-SS-Status; Parse keeps octet 1 (§17.7.8)
	SsSubscriptionOption  *SSSubscriptionOption // optional CHOICE
	BasicServiceGroupList []ExtBasicServiceCode // optional, 1..32 entries when present
}

// EMLPPInfo per 3GPP TS 29.002 V19.1.0 §17.7.8.
//
// Both priorities are EMLPP-Priority INTEGER (0..15); per spec exception
// handling, values 7..15 are spare and shall be mapped to 4 on decode.
// The encoder accepts anything 0..6 directly (the spec's mapped/named
// range — A=6, B=5, 0..4=0..4) and rejects 7..15 to avoid silently
// emitting a value the receiver will rewrite.
type EMLPPInfo struct {
	MaximumEntitledPriority int // mandatory 0..6 (post-mapping)
	DefaultPriority         int // mandatory 0..6 (post-mapping)
}

// ExtSSInfo is the Ext-SS-InfoList element CHOICE per 3GPP TS 29.002 V19.1.0 §17.7.1. Exactly one alternative must be set.
type ExtSSInfo struct {
	ForwardingInfo  *ExtForwInfo    // [0] forwardingInfo
	CallBarringInfo *ExtCallBarInfo // [1] callBarringInfo
	CugInfo         *CUGInfo        // [2] cug-Info
	SsData          *ExtSSData      // [3] ss-Data
	EmlppInfo       *EMLPPInfo      // [4] emlpp-Info
}

// CcbsIndicators SEQUENCE.
type CcbsIndicators struct {
	CcbsPossible          bool
	KeepCCBSCallIndicator bool
}

// NaeaPreferredCI SEQUENCE (simplified: opaque CIC).
type NaeaPreferredCI struct {
	NaeaPreferredCIC HexBytes
}

// OfferedCamel4CSIs BIT STRING (7 bits defined).
type OfferedCamel4CSIs struct {
	OCSI            bool
	DCSI            bool
	VTCSI           bool
	TCSI            bool
	MTSMSCSI        bool
	MGCSI           bool
	PsiEnhancements bool
}

// SsCode is SS-Code, OCTET STRING (SIZE (1)) (TS 29.002 V19.1.0 §17.7.5).
type SsCode uint8

// SS-Codes with actions defined in CAMEL Phase 3 for the SS-EventList of an
// SS-CSI (3GPP TS 29.002 V19.1.0 §17.7.1 SS-EventList).
const (
	SsCodeECT      SsCode = 0x31 // ectSS-Code '00110001'B
	SsCodeMultiPTY SsCode = 0x51 // multiPTYSS-Code '01010001'B
	SsCodeCD       SsCode = 0x24 // cdSS-Code '00100100'B
	SsCodeCCBS     SsCode = 0x44 // ccbsSS-Code '01000100'B
)

// Sri represents a SendRoutingInfo (opCode 22) request.
type Sri struct {
	MSISDN       string
	MSISDNNature uint8
	MSISDNPlan   uint8

	InterrogationType         InterrogationType
	GmscOrGsmSCFAddress       string
	GmscOrGsmSCFAddressNature uint8
	GmscOrGsmSCFAddressPlan   uint8

	CugCheckInfo                    *CugCheckInfo
	NumberOfForwarding              *int
	OrInterrogation                 bool
	OrCapability                    *int
	CallReferenceNumber             HexBytes
	ForwardingReason                *ForwardingReason
	BasicServiceGroup               *ExtBasicServiceCode
	BasicServiceGroup2              *ExtBasicServiceCode
	NetworkSignalInfo               *ExternalSignalInfo
	NetworkSignalInfo2              *ExternalSignalInfo
	CamelInfo                       *SriCamelInfo
	SuppressionOfAnnouncement       bool
	AlertingPattern                 HexBytes
	CcbsCall                        bool
	SupportedCCBSPhase              *int // only 1 is used; reserved 2..127 decode as 1
	AdditionalSignalInfo            *ExtExternalSignalInfo
	IstSupportIndicator             *ISTSupportIndicator // TS 29.002 V19.1.0 §17.7.1; Parse maps >1 to 1 and keeps negative values
	PrePagingSupported              bool
	CallDiversionTreatmentIndicator HexBytes
	LongFTNSupported                bool
	SuppressVTCSI                   bool
	SuppressIncomingCallBarring     bool
	GsmSCFInitiatedCall             bool
	SuppressMTSS                    *SuppressMTSSFlags
	MtRoamingRetrySupported         bool
	CallPriority                    *int // Parse maps 7..15 to 4 (3GPP TS 29.002 V19.1.0 §17.7.8)
}

// SriRes represents a SendRoutingInfo response.
//
// The caller includes IMSI in an unsegmented result, and in one segment of a
// result segmented with TC-Result-NL (3GPP TS 29.002 V19.1.0 §17.7.3);
// Marshal and Parse treat "" as absent.
type SriRes struct {
	IMSI                            string
	ExtendedRoutingInfo             *ExtendedRoutingInfo
	CugCheckInfo                    *CugCheckInfo
	CugSubscriptionFlag             bool
	SubscriberInfo                  *SubscriberInfo // reuses existing ATI type
	SsList                          []SsCode
	BasicService                    *ExtBasicServiceCode
	BasicService2                   *ExtBasicServiceCode
	ForwardingInterrogationRequired bool
	VmscAddress                     string
	VmscAddressNature               uint8
	VmscAddressPlan                 uint8
	NaeaPreferredCI                 *NaeaPreferredCI
	CcbsIndicators                  *CcbsIndicators
	MSISDN                          string
	MSISDNNature                    uint8
	MSISDNPlan                      uint8
	NumberPortabilityStatus         *NumberPortabilityStatus
	IstAlertTimer                   *int
	SupportedCamelPhasesInVMSC      *SupportedCamelPhases // reuses existing type
	OfferedCamel4CSIsInVMSC         *OfferedCamel4CSIs
	RoutingInfo2                    *RoutingInfo
	SsList2                         []SsCode
	AllowedServices                 *AllowedServicesFlags
	// UnavailabilityCause is kept as received, listed or not; Marshal sends
	// only 1..6 (ErrUnavailabilityCauseInvalid). 3GPP TS 29.002 V19.1.0
	// §17.7.3: "Reception of other values than the ones listed shall result
	// in the service being unavailable for that call." Applying that is the
	// caller's.
	UnavailabilityCause       *UnavailabilityCause
	ReleaseResourcesSupported bool
	GsmBearerCapability       *ExternalSignalInfo
}

// MwStatusFlags is the MW-Status BIT STRING (6 bits defined).
// Bit 0=scAddressNotIncluded, 1=mnrfSet, 2=mcefSet, 3=mnrgSet, 4=mnr5gSet, 5=mnr5gn3gSet.
// Per 3GPP TS 29.002, BIT STRING size is 6..16; bits 6-15 are reserved.
type MwStatusFlags struct {
	SCAddressNotIncluded bool
	MnrfSet              bool
	McefSet              bool
	MnrgSet              bool
	Mnr5gSet             bool
	Mnr5gn3gSet          bool
}

// SmsGmscAlertEvent per 3GPP TS 29.002 (opCode 64).
type SmsGmscAlertEvent = gsm_map.SmsGmscAlertEvent

const (
	SmsGmscAlertMsAvailableForMtSms   SmsGmscAlertEvent = gsm_map.SmsGmscAlertEventMsAvailableForMtSms
	SmsGmscAlertMsUnderNewServingNode SmsGmscAlertEvent = gsm_map.SmsGmscAlertEventMsUnderNewServingNode
)

// AlertServiceCentre represents an AlertServiceCentre request (opCode 64)
// per 3GPP TS 29.002. The response is an empty acknowledgement with no
// parameters (RETURN RESULT TRUE), so no response type is defined here.
type AlertServiceCentre struct {
	MSISDN                     string // mandatory
	MSISDNNature               uint8
	MSISDNPlan                 uint8
	ServiceCentreAddress       string // mandatory
	ServiceCentreAddressNature uint8
	ServiceCentreAddressPlan   uint8
	// Optional fields (post-extension marker).
	IMSI                      string                      // optional IMSI (TBCD)
	CorrelationID             *SriSmCorrelationID         // SEQUENCE (reuses SRI-SM type)
	MaximumUeAvailabilityTime HexBytes                    // [0] Time: four octets of NTP seconds since 1900-01-01 UTC; 2036 era wrap (RFC 6733 §4.3.1; TS 29.002 §17.7.8); nil if absent
	SmsGmscAlertEvent         *SmsGmscAlertEvent          // [1] ENUMERATED
	SmsGmscDiameterAddress    *NetworkNodeDiameterAddress // [2]
	NewSGSNNumber             string                      // [3] ISDN-AddressString
	NewSGSNNumberNature       uint8
	NewSGSNNumberPlan         uint8
	NewSGSNDiameterAddress    *NetworkNodeDiameterAddress // [4]
	NewMMENumber              string                      // [5] ISDN-AddressString
	NewMMENumberNature        uint8
	NewMMENumberPlan          uint8
	NewMMEDiameterAddress     *NetworkNodeDiameterAddress // [6]
	NewMSCNumber              string                      // [7] ISDN-AddressString
	NewMSCNumberNature        uint8
	NewMSCNumberPlan          uint8
}

// SMServingNodeAddress is the SMServingNodeAddress CHOICE (3GPP TS 29.002
// V19.1.0 §17.7.6): networkNode-Number [0] ISDN-AddressString or
// diameterAddress [1] NetworkNodeDiameterAddress. It is the entry of the
// SMServingNodeAddressList in ReportSMDeliveryStatus.FailedSMServingNodes
// and ReportSMDeliveryStatusRes.RegisteredSMServingNodes.
//
// Following the existing CHOICE pattern (AdditionalNumber,
// ServingNodeAddress), the selected alternative is inferred from which
// field is set: empty NetworkNodeNumber digits and a nil DiameterAddress
// mean "not selected". Set exactly one; Marshal returns
// ErrSMServingNodeAddressNoAlternative or
// ErrSMServingNodeAddressMultipleAlternatives otherwise, and applies the
// address nature/plan and Diameter ASCII sender rules. Parse keeps the
// received values (3GPP TS 29.002 V19.1.0 §17.1.4) and rejects a
// networkNode-Number without digits, which would select nothing, with
// ErrSMServingNodeAddressNetworkNodeNumberDecodedEmpty.
type SMServingNodeAddress struct {
	NetworkNodeNumber       string                      // [0] ISDN-AddressString digits; "" = alternative not selected
	NetworkNodeNumberNature uint8                       // address nature indicator
	NetworkNodeNumberPlan   uint8                       // numbering plan indicator
	DiameterAddress         *NetworkNodeDiameterAddress // [1]; nil = alternative not selected
}

// ReportSMDeliveryStatus represents a ReportSM-DeliveryStatus request
// (opCode 47) per 3GPP TS 29.002, sent from the SMS-GMSC to the HLR to
// report the outcome of an MT-SMS delivery attempt. When SmDeliveryOutcome
// is SmDeliveryAbsentSubscriber, this arms the Mobile-station-Not-Reachable
// flag (MNRF) and adds ServiceCentreAddress to the Message-Waiting-Data
// list, so the HLR later sends AlertServiceCentre (opCode 64) once the
// subscriber becomes reachable again. ACN mwdMngtContext (24).
//
// Mandatory: MSISDN, ServiceCentreAddress, SmDeliveryOutcome.
//
// SmDeliveryOutcome is chosen by the caller from the delivery result:
// SmDeliveryAbsentSubscriber (unreachable — arms the alert),
// SmDeliveryMemoryCapacityExceeded, or SmDeliverySuccessfulTransfer
// (clears the waiting state). AbsentSubscriberDiagnosticSM (0..255)
// carries the absence reason, typically copied from the SRI-SM
// AbsentSubscriberSM error.
//
// Field conventions: string addresses "" = absent (Nature/Plan default to
// International/ISDN); *int diagnostics nil = absent; bool NULL flags
// false = absent; the FailedSMServingNodes slice nil = absent.
// ExtensionContainer (tag [1]) is opaque and not surfaced.
type ReportSMDeliveryStatus struct {
	// Mandatory.
	MSISDN                     string // ISDN-AddressString digits
	MSISDNNature               uint8
	MSISDNPlan                 uint8
	ServiceCentreAddress       string // AddressString digits (SC to alert later)
	ServiceCentreAddressNature uint8
	ServiceCentreAddressPlan   uint8
	SmDeliveryOutcome          SmDeliveryOutcome // 0..2

	// Optional (classic SMS).
	AbsentSubscriberDiagnosticSM           *int                // [0] 0..255
	GprsSupportIndicator                   bool                // [2] NULL — SC supports GPRS-specific outcome
	DeliveryOutcomeIndicator               bool                // [3] NULL — AdditionalSMDeliveryOutcome is for GPRS
	AdditionalSMDeliveryOutcome            *SmDeliveryOutcome  // [4]
	AdditionalAbsentSubscriberDiagnosticSM *int                // [5] 0..255
	IMSI                                   string              // [9] IMSI or HLR-ID, required with the dummy MSISDN (§12.3.3)
	SingleAttemptDelivery                  bool                // [10] NULL
	CorrelationID                          *SriSmCorrelationID // [11] (reuses SRI-SM type)

	// Optional (IP-SM-GW variant).
	IpSmGwIndicator                    bool               // [6] NULL
	IpSmGwSmDeliveryOutcome            *SmDeliveryOutcome // [7]
	IpSmGwAbsentSubscriberDiagnosticSM *int               // [8] 0..255

	// Optional (5G SMSF 3GPP-access variant).
	Smsf3gppDeliveryOutcomeIndicator     bool               // [12] NULL
	Smsf3gppDeliveryOutcome              *SmDeliveryOutcome // [13]
	Smsf3gppAbsentSubscriberDiagnosticSM *int               // [14] 0..255

	// Optional (5G SMSF non-3GPP-access variant).
	SmsfNon3gppDeliveryOutcomeIndicator     bool               // [15] NULL
	SmsfNon3gppDeliveryOutcome              *SmDeliveryOutcome // [16]
	SmsfNon3gppAbsentSubscriberDiagnosticSM *int               // [17] 0..255

	// Optional (serving nodes). FailedSMServingNodes is the
	// failedSMServingNodes [18] SMServingNodeAddressList of 3GPP TS 29.002
	// V19.1.0 §17.7.6: SEQUENCE SIZE (1..5) OF SMServingNodeAddress, so
	// Marshal and Parse reject an empty or longer list with the codec's
	// *ber.ValidationError. It lists the serving nodes where delivery was
	// attempted but failed; the caller sets it only if delivery of the SM
	// was unsuccessful (§12.3.3).
	FailedSMServingNodes []SMServingNodeAddress // [18]; nil = absent
}

// ReportSMDeliveryStatusRes represents a ReportSM-DeliveryStatus response
// (opCode 47). StoredMSISDN, if present, is the MSISDN the HLR has on
// record. RegisteredSMServingNodes is the registeredSMServingNodes [0]
// SMServingNodeAddressList of 3GPP TS 29.002 V19.1.0 §17.7.6: SEQUENCE SIZE
// (1..5) OF SMServingNodeAddress, so Marshal and Parse reject an empty or
// longer list with the codec's *ber.ValidationError. It lists the registered
// serving nodes where delivery has not been attempted. The caller sets it
// only if the request carried FailedSMServingNodes and, where an SMS-Router
// is deployed, restricts it to HPLMN serving nodes for a node outside the
// HPLMN (§12.3.3). ExtensionContainer is opaque and not surfaced.
type ReportSMDeliveryStatusRes struct {
	StoredMSISDN             string                 // ISDN-AddressString digits; "" = absent
	StoredMSISDNNature       uint8                  // address nature indicator
	StoredMSISDNPlan         uint8                  // numbering plan indicator
	RegisteredSMServingNodes []SMServingNodeAddress // [0]; nil = absent
}

// InformServiceCentre represents an InformServiceCentre request (opCode 63).
// This is a one-way MAP operation; no response is defined in 3GPP TS 29.002.
type InformServiceCentre struct {
	StoredMSISDN       string
	StoredMSISDNNature uint8 // address nature indicator
	StoredMSISDNPlan   uint8 // numbering plan indicator

	MwStatus *MwStatusFlags // MW-Status BIT STRING (6 bits defined)

	AbsentSubscriberDiagnosticSM            *int // 0..255
	AdditionalAbsentSubscriberDiagnosticSM  *int // [0] 0..255
	Smsf3gppAbsentSubscriberDiagnosticSM    *int // [1] 0..255
	SmsfNon3gppAbsentSubscriberDiagnosticSM *int // [2] 0..255
}

// PurgeMS represents a PurgeMS request (opCode 67) per 3GPP TS 29.002.
// The VLR or SGSN sends it to the HLR when it deletes the subscriber
// record, so that the HLR treats the MS as not reachable (3GPP TS 29.002
// V19.1.0 §8.1.6.1).
type PurgeMS struct {
	IMSI string // mandatory (TBCD)

	// Optional fields.
	VlrNumber        string // [0] ISDN-AddressString
	VlrNumberNature  uint8  // address nature indicator
	VlrNumberPlan    uint8  // numbering plan indicator
	SgsnNumber       string // [1] ISDN-AddressString
	SgsnNumberNature uint8  // address nature indicator
	SgsnNumberPlan   uint8  // numbering plan indicator

	// Optional fields (post-extension marker).
	LocationInformation     *CSLocationInformation   // [2]
	LocationInformationGPRS *GPRSLocationInformation // [3]
	LocationInformationEPS  *EPSLocationInformation  // [4]
}

// PurgeMSRes represents a PurgeMS response (opCode 67) per 3GPP TS 29.002.
// The HLR may reply with flags telling the VLR, SGSN or MME to freeze the
// TMSI, P-TMSI or M-TMSI (3GPP TS 29.002 V19.1.0 §8.1.6.3).
type PurgeMSRes struct {
	FreezeTMSI  bool // [0] NULL
	FreezePTMSI bool // [1] NULL
	FreezeMTMSI bool // [2] NULL (post-extension marker)
}

// RequestingNodeType per 3GPP TS 29.002 (opCode 56).
type RequestingNodeType = gsm_map.RequestingNodeType

const (
	RequestingNodeVlr           RequestingNodeType = gsm_map.RequestingNodeTypeVlr
	RequestingNodeSgsn          RequestingNodeType = gsm_map.RequestingNodeTypeSgsn
	RequestingNodeSCscf         RequestingNodeType = gsm_map.RequestingNodeTypeSCscf
	RequestingNodeBsf           RequestingNodeType = gsm_map.RequestingNodeTypeBsf
	RequestingNodeGanAAAServer  RequestingNodeType = gsm_map.RequestingNodeTypeGanAaaServer
	RequestingNodeWlanAAAServer RequestingNodeType = gsm_map.RequestingNodeTypeWlanAaaServer
	RequestingNodeMme           RequestingNodeType = gsm_map.RequestingNodeTypeMme
	RequestingNodeMmeSgsn       RequestingNodeType = gsm_map.RequestingNodeTypeMmeSgsn
)

// ReSynchronisationInfo per 3GPP TS 29.002 (opCode 56).
// Carries re-synchronisation parameters produced by the USIM when a
// previously issued authentication vector is out of sequence.
type ReSynchronisationInfo struct {
	RAND HexBytes // 16 octets
	AUTS HexBytes // 14 octets
}

// AuthenticationTriplet is a 2G (GSM) authentication triplet (opCode 56).
type AuthenticationTriplet struct {
	RAND HexBytes // 16 octets
	SRES HexBytes // 4 octets
	Kc   HexBytes // 8 octets
}

// AuthenticationQuintuplet is a UMTS/3G authentication quintuplet (opCode 56).
type AuthenticationQuintuplet struct {
	RAND HexBytes // 16 octets
	XRES HexBytes // 4..16 octets
	CK   HexBytes // 16 octets
	IK   HexBytes // 16 octets
	AUTN HexBytes // 16 octets
}

// EpcAV is an LTE/EPS authentication vector (opCode 56).
type EpcAV struct {
	RAND  HexBytes // 16 octets
	XRES  HexBytes // 4..16 octets
	AUTN  HexBytes // 16 octets
	KASME HexBytes // 32 octets
}

// AuthenticationSetList is a CHOICE between 2G triplets and 3G quintuplets
// (opCode 56). Exactly one of Triplets or Quintuplets must be non-empty when
// the list is set; both empty/nil is treated as "no alternative" and both
// non-empty as "multiple alternatives" during encode. An explicitly-set
// empty slice counts as absent.
type AuthenticationSetList struct {
	Triplets    []AuthenticationTriplet
	Quintuplets []AuthenticationQuintuplet
}

// SendAuthenticationInfo represents a SendAuthenticationInfo request
// (opCode 56) per 3GPP TS 29.002. Sent by the VLR/SGSN/MME to the HLR/HSS
// to retrieve authentication vectors for subscriber authentication.
// This is the v3 form for infoRetrievalContext-v3; infoRetrievalContext-v2 uses
// SendAuthenticationInfoV2 (3GPP TS 29.002 V19.1.0 §17.3.2.15).
// The caller omits the argument in subsequent invokes within a dialogue
// and discards any argument received in those invokes before decoding
// (3GPP TS 29.002 V19.1.0 §17.6.1).
type SendAuthenticationInfo struct {
	IMSI                     string // mandatory (TBCD)
	NumberOfRequestedVectors int    // mandatory 1..5

	// Optional fields.
	SegmentationProhibited     bool                   // NULL
	ImmediateResponsePreferred bool                   // [1] NULL
	ReSynchronisationInfo      *ReSynchronisationInfo // SEQUENCE

	// Optional fields (post-extension marker).
	// The caller excludes RequestingNodeType values 2..5 on the MAP-D and Gr
	// interfaces (3GPP TS 29.002 V19.1.0 §17.7.1).
	RequestingNodeType                 *RequestingNodeType // [3]
	RequestingPLMNId                   HexBytes            // [4] 3 octets
	NumberOfRequestedAdditionalVectors *int                // [5] 1..5
	AdditionalVectorsAreForEPS         bool                // [6] NULL
	UeUsageTypeRequestIndication       bool                // [7] NULL
}

// SendAuthenticationInfoRes represents a SendAuthenticationInfo response
// (opCode 56) per 3GPP TS 29.002.
// This is the v3 form for infoRetrievalContext-v3; infoRetrievalContext-v2 uses
// SendAuthenticationInfoV2Res (3GPP TS 29.002 V19.1.0 §17.3.2.15).
type SendAuthenticationInfoRes struct {
	AuthenticationSetList    *AuthenticationSetList // CHOICE: Triplets | Quintuplets
	EpsAuthenticationSetList []EpcAV                // [2] EPS-AuthenticationSetList
	UeUsageType              HexBytes               // [3] UE-UsageType, exactly 4 octets
}

// SendAuthenticationInfoV2 is the MAP v2 request (opCode 56), sent by the VLR
// or SGSN to the HLR: a mandatory bare IMSI (GSM 09.02 V4.19.1 §§6.5.2.2,
// 14.6.1, 14.7.1), for infoRetrievalContext-v2 (3GPP TS 29.002 V19.1.0
// §17.3.2.15).
type SendAuthenticationInfoV2 struct {
	IMSI string // TBCD
}

// SendAuthenticationInfoV2Res is the MAP v2 result (opCode 56). It carries only
// triplets: GSM 09.02 V4.19.1 §14.7.1 names each element AuthenticationSet,
// with RAND, SRES and Kc components. Its SIZE (1..5) errors name
// AuthenticationSetList; errors in a set give its path, such as element[0].sres.
// Unknown extension additions are discarded by this typed API.
// An HLR without triplets returns an empty response (§6.5.2.1), a return result
// with no parameter to parse.
type SendAuthenticationInfoV2Res struct {
	Triplets []AuthenticationTriplet // 1..5
}

// CancellationType per 3GPP TS 29.002 (opCode 3). Indicates why the HLR
// is asking the VLR/SGSN to cancel the subscriber's location record.
type CancellationType = gsm_map.CancellationType

const (
	CancellationTypeUpdateProcedure        CancellationType = gsm_map.CancellationTypeUpdateProcedure
	CancellationTypeSubscriptionWithdraw   CancellationType = gsm_map.CancellationTypeSubscriptionWithdraw
	CancellationTypeInitialAttachProcedure CancellationType = gsm_map.CancellationTypeInitialAttachProcedure
)

// TypeOfUpdate per 3GPP TS 29.002 V19.1.0 §17.7.1 (opCode 3). Marshal
// requires CancellationType updateProcedure or initialAttachProcedure
// (ErrCancelLocTypeOfUpdateNotApplicable); Parse preserves the received value.
type TypeOfUpdate = gsm_map.TypeOfUpdate

const (
	TypeOfUpdateSgsnChange TypeOfUpdate = gsm_map.TypeOfUpdateSgsnChange
	TypeOfUpdateMmeChange  TypeOfUpdate = gsm_map.TypeOfUpdateMmeChange
)

// CancelLocationIdentity is the CHOICE between IMSI alone and IMSI+LMSI.
// Exactly one of IMSI or IMSIWithLMSI must be set when encoding.
type CancelLocationIdentity struct {
	IMSI         string                      // alternative: imsi (TBCD)
	IMSIWithLMSI *CancelLocationIMSIWithLMSI // alternative: imsi-WithLMSI
}

// CancelLocationIMSIWithLMSI carries both an IMSI and the LMSI assigned
// by the VLR for that subscriber.
type CancelLocationIMSIWithLMSI struct {
	IMSI string   // mandatory (TBCD)
	LMSI HexBytes // mandatory, 4 octets
}

// CancelLocation represents a CancelLocation request (opCode 3) per
// 3GPP TS 29.002. It is sent by the HLR to the VLR/SGSN to remove the
// subscriber's location record — e.g. after a successful location update
// in another VLR, on subscription withdrawal, or on initial EPS attach.
// Marshal forbids both MTRF flags together; Parse preserves both received
// flags (3GPP TS 29.002 V19.1.0 §17.7.1).
type CancelLocation struct {
	Identity         CancelLocationIdentity // mandatory CHOICE
	CancellationType *CancellationType      // optional ENUMERATED

	// Optional fields (post-extension marker).
	TypeOfUpdate                  *TypeOfUpdate // [0] ENUMERATED
	MtrfSupportedAndAuthorized    bool          // [1] NULL
	MtrfSupportedAndNotAuthorized bool          // [2] NULL (Marshal: mutually exclusive with the above)
	NewMSCNumber                  string        // [3] ISDN-AddressString
	NewMSCNumberNature            uint8         // address nature indicator
	NewMSCNumberPlan              uint8         // numbering plan indicator
	NewVLRNumber                  string        // [4] ISDN-AddressString
	NewVLRNumberNature            uint8         // address nature indicator
	NewVLRNumberPlan              uint8         // numbering plan indicator
	NewLMSI                       HexBytes      // [5] LMSI, 4 octets when present
	ReattachRequired              bool          // [6] NULL
}

// --- InsertSubscriberData (opCode 7) — foundation types ---

// SubscriberStatus per 3GPP TS 29.002 (3GPP TS 29.002 V19.1.0 §17.7.1).
// ENUMERATED { serviceGranted(0), operatorDeterminedBarring(1) }, not
// extensible: Marshal and Parse reject any other value with the codec's
// *ber.ValidationError.
type SubscriberStatus = gsm_map.SubscriberStatus

const (
	SubscriberStatusServiceGranted            SubscriberStatus = gsm_map.SubscriberStatusServiceGranted
	SubscriberStatusOperatorDeterminedBarring SubscriberStatus = gsm_map.SubscriberStatusOperatorDeterminedBarring
)

// NetworkAccessMode per 3GPP TS 29.002 (3GPP TS 29.002 V19.1.0 §17.7.1).
// ENUMERATED { packetAndCircuit(0), onlyCircuit(1), onlyPacket(2) }.
type NetworkAccessMode = gsm_map.NetworkAccessMode

const (
	NetworkAccessModePacketAndCircuit NetworkAccessMode = gsm_map.NetworkAccessModePacketAndCircuit
	NetworkAccessModeOnlyCircuit      NetworkAccessMode = gsm_map.NetworkAccessModeOnlyCircuit
	NetworkAccessModeOnlyPacket       NetworkAccessMode = gsm_map.NetworkAccessModeOnlyPacket
)

// RegionalSubscriptionResponse per 3GPP TS 29.002 (3GPP TS 29.002 V19.1.0 §17.7.1).
// ENUMERATED { networkNode-AreaRestricted(0), tooManyZoneCodes(1),
// zoneCodesConflict(2), regionalSubscNotSupported(3) }, not extensible:
// Marshal and Parse reject any other value with the codec's
// *ber.ValidationError.
type RegionalSubscriptionResponse = gsm_map.RegionalSubscriptionResponse

const (
	RegionalSubscriptionResponseNetworkNodeAreaRestricted RegionalSubscriptionResponse = gsm_map.RegionalSubscriptionResponseNetworkNodeAreaRestricted
	RegionalSubscriptionResponseTooManyZoneCodes          RegionalSubscriptionResponse = gsm_map.RegionalSubscriptionResponseTooManyZoneCodes
	RegionalSubscriptionResponseZoneCodesConflict         RegionalSubscriptionResponse = gsm_map.RegionalSubscriptionResponseZoneCodesConflict
	RegionalSubscriptionResponseRegionalSubscNotSupported RegionalSubscriptionResponse = gsm_map.RegionalSubscriptionResponseRegionalSubscNotSupported
)

// ODBGeneralData (BIT STRING SIZE 15..32) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// 29 named bits covering operator-determined barring of outgoing calls,
// explicit call transfer, packet-oriented services, and roaming.
// UnknownBits retains unnamed set bits: "reception of unknown bit assignments
// in the ODB-GeneralData type shall be treated like unsupported
// ODB-GeneralData". A VLR, SGSN or IWF returns General Data showing the
// categories it does not support in InsertSubscriberDataRes (§8.8.1.3); the
// caller decides what to return. go-asn1 chooses the shortest encoded length
// SIZE permits (ITU-T X.680 (02/2021) §22.7). Marshal rejects a set bit beyond
// 31 with the codec's *ber.ValidationError.
type ODBGeneralData struct {
	AllOGCallsBarred                                                bool     // bit 0
	InternationalOGCallsBarred                                      bool     // bit 1
	InternationalOGCallsNotToHPLMNCountryBarred                     bool     // bit 2
	PremiumRateInformationOGCallsBarred                             bool     // bit 3
	PremiumRateEntertainmentOGCallsBarred                           bool     // bit 4
	SSAccessBarred                                                  bool     // bit 5
	InterzonalOGCallsBarred                                         bool     // bit 6
	InterzonalOGCallsNotToHPLMNCountryBarred                        bool     // bit 7
	InterzonalOGCallsAndInternationalOGCallsNotToHPLMNCountryBarred bool     // bit 8
	AllECTBarred                                                    bool     // bit 9
	ChargeableECTBarred                                             bool     // bit 10
	InternationalECTBarred                                          bool     // bit 11
	InterzonalECTBarred                                             bool     // bit 12
	DoublyChargeableECTBarred                                       bool     // bit 13
	MultipleECTBarred                                               bool     // bit 14
	AllPacketOrientedServicesBarred                                 bool     // bit 15
	RoamerAccessToHPLMNAPBarred                                     bool     // bit 16
	RoamerAccessToVPLMNAPBarred                                     bool     // bit 17
	RoamingOutsidePLMNOGCallsBarred                                 bool     // bit 18
	AllICCallsBarred                                                bool     // bit 19
	RoamingOutsidePLMNICCallsBarred                                 bool     // bit 20
	RoamingOutsidePLMNICountryICCallsBarred                         bool     // bit 21
	RoamingOutsidePLMNBarred                                        bool     // bit 22
	RoamingOutsidePLMNCountryBarred                                 bool     // bit 23
	RegistrationAllCFBarred                                         bool     // bit 24
	RegistrationCFNotToHPLMNBarred                                  bool     // bit 25
	RegistrationInterzonalCFBarred                                  bool     // bit 26
	RegistrationInterzonalCFNotToHPLMNBarred                        bool     // bit 27
	RegistrationInternationalCFBarred                               bool     // bit 28
	UnknownBits                                                     HexBytes // positions 29..31, MSB first, without trailing zero octets; bits 0..28 are ignored
}

// ODBHPLMNData (BIT STRING SIZE 4..32) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Carries HPLMN-specific ODB barring types. UnknownBits retains unnamed set
// bits: "reception of unknown bit assignments in the ODB-HPLMN-Data type shall
// be treated like unsupported ODB-HPLMN-Data". InsertSubscriberDataRes has no
// parameter to return this type (§17.7.1). go-asn1 chooses the shortest encoded
// length SIZE permits (ITU-T X.680 (02/2021) §22.7). Marshal rejects a set bit
// beyond 31 with the codec's *ber.ValidationError.
type ODBHPLMNData struct {
	PLMNSpecificBarringType1 bool     // bit 0
	PLMNSpecificBarringType2 bool     // bit 1
	PLMNSpecificBarringType3 bool     // bit 2
	PLMNSpecificBarringType4 bool     // bit 3
	UnknownBits              HexBytes // positions 4..31, MSB first, without trailing zero octets; bits 0..3 are ignored
}

// AccessRestrictionData (BIT STRING SIZE 2..8) per 3GPP TS 29.002 V19.1.0
// §17.7.1. A VLR caller ignores the restrictions of access types it does not
// support; §17.7.1 refers the SGSN handling to TS 23.060, TS 29.060 and
// TS 29.274.
type AccessRestrictionData struct {
	UtranNotAllowed             bool // bit 0
	GeranNotAllowed             bool // bit 1
	GanNotAllowed               bool // bit 2
	IHSPAEvolutionNotAllowed    bool // bit 3
	WBEUtranNotAllowed          bool // bit 4
	HoToNon3GPPAccessNotAllowed bool // bit 5
	NBIoTNotAllowed             bool // bit 6
	EnhancedCoverageNotAllowed  bool // bit 7
}

// ExtAccessRestrictionData (BIT STRING SIZE 1..32) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// UnknownBits retains unnamed set bits. go-asn1 chooses the shortest encoded
// length SIZE permits (ITU-T X.680 (02/2021) §22.7). Marshal rejects a set
// bit beyond 31 with the codec's *ber.ValidationError.
type ExtAccessRestrictionData struct {
	NrAsSecondaryRATNotAllowed                 bool     // bit 0
	UnlicensedSpectrumAsSecondaryRATNotAllowed bool     // bit 1
	UnknownBits                                HexBytes // positions 2..31, MSB first, without trailing zero octets; bits 0..1 are ignored
}

// SupportedFeatures (BIT STRING SIZE 26..40) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// The 40 named bits cover every allowed position. go-asn1 chooses the shortest
// encoded length SIZE permits (ITU-T X.680 (02/2021) §22.7).
// See 3GPP TS 29.272 for each bit's meaning.
type SupportedFeatures struct {
	OdbAllApn                                        bool // bit 0
	OdbHPLMNApn                                      bool // bit 1
	OdbVPLMNApn                                      bool // bit 2
	OdbAllOg                                         bool // bit 3
	OdbAllInternationalOg                            bool // bit 4
	OdbAllIntOgNotToHPLMNCountry                     bool // bit 5
	OdbAllInterzonalOg                               bool // bit 6
	OdbAllInterzonalOgNotToHPLMNCountry              bool // bit 7
	OdbAllInterzonalOgAndInternatOgNotToHPLMNCountry bool // bit 8
	RegSub                                           bool // bit 9
	Trace                                            bool // bit 10
	LcsAllPrivExcep                                  bool // bit 11
	LcsUniversal                                     bool // bit 12
	LcsCallSessionRelated                            bool // bit 13
	LcsCallSessionUnrelated                          bool // bit 14
	LcsPLMNOperator                                  bool // bit 15
	LcsServiceType                                   bool // bit 16
	LcsAllMOLRSS                                     bool // bit 17
	LcsBasicSelfLocation                             bool // bit 18
	LcsAutonomousSelfLocation                        bool // bit 19
	LcsTransferToThirdParty                          bool // bit 20
	SmMoPp                                           bool // bit 21
	BarringOutgoingCalls                             bool // bit 22
	Baoc                                             bool // bit 23
	Boic                                             bool // bit 24
	BoicExHC                                         bool // bit 25
	LocalTimeZoneRetrieval                           bool // bit 26
	AdditionalMsisdn                                 bool // bit 27
	SmsInMME                                         bool // bit 28
	SmsInSGSN                                        bool // bit 29
	UeReachabilityNotification                       bool // bit 30
	StateLocationInformationRetrieval                bool // bit 31
	PartialPurge                                     bool // bit 32
	GddInSGSN                                        bool // bit 33
	SgsnCAMELCapability                              bool // bit 34
	PcscfRestoration                                 bool // bit 35
	DedicatedCoreNetworks                            bool // bit 36
	NonIPPDNTypeAPNs                                 bool // bit 37
	NonIPPDPTypeAPNs                                 bool // bit 38
	NrAsSecondaryRAT                                 bool // bit 39
}

// ExtSupportedFeatures (BIT STRING SIZE 1..40) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Only bit 0 is named. UnknownBits retains unnamed set bits 1..39.
// go-asn1 chooses the shortest encoded length SIZE permits
// (ITU-T X.680 (02/2021) §22.7). Marshal rejects a set bit beyond 39 with
// the codec's *ber.ValidationError.
type ExtSupportedFeatures struct {
	UnlicensedSpectrumAsSecondaryRAT bool     // bit 0
	UnknownBits                      HexBytes // positions 1..39, MSB first, without trailing zero octets; bit 0 is ignored
}

// ODBData per 3GPP TS 29.002 V19.1.0 §17.7.1. Wraps the general
// ODB bit-string with an optional HPLMN-specific overlay.
type ODBData struct {
	OdbGeneralData *ODBGeneralData // mandatory
	OdbHPLMNData   *ODBHPLMNData   // optional
}

// ZoneCode (OCTET STRING SIZE 2) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Internal structure defined in 3GPP TS 23.003. An alias of HexBytes, so
// JSON carries it as hex like every other byte field.
type ZoneCode = HexBytes

// ZoneCodeList (SEQUENCE SIZE 1..10 OF ZoneCode) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type ZoneCodeList []ZoneCode

// AdditionalSubscriptions (BIT STRING SIZE 3..8) per 3GPP TS 29.002 V19.1.0 §17.7.1. Carries VGCS uplink-request privileges.
// Bits other than the three listed below shall be discarded by the
// receiver per spec.
type AdditionalSubscriptions struct {
	PrivilegedUplinkRequest bool // bit 0
	EmergencyUplinkRequest  bool // bit 1
	EmergencyReset          bool // bit 2
}

// VoiceBroadcastData per 3GPP TS 29.002 V19.1.0 §17.7.1.
// The caller sends LongGroupId only to a VLR that indicated long Group ID
// support in UpdateLocation or RestoreData (3GPP TS 29.002 V19.1.0 §17.7.1).
// GroupId and LongGroupId are TBCD digit strings (alphabet
// "0123456789*#abc") of at most 6 and 8 characters; shorter values are
// padded with the TBCD filler on the wire (GroupId ::= TBCD-STRING
// (SIZE (3)), Long-GroupId ::= TBCD-STRING (SIZE (4))). When LongGroupId
// is present GroupId must be empty and is sent as six TBCD fillers, per
// TS 29.002 V19.1.0 §17.7.1. Marshal enforces this filler rule; Parse
// preserves both received IDs when both contain valid TBCD digits.
type VoiceBroadcastData struct {
	GroupId                  string // mandatory TBCD digits, at most 6; Marshal permits empty only with LongGroupId
	BroadcastInitEntitlement bool   // NULL marker
	LongGroupId              string // optional TBCD digits, at most 8
}

// VoiceGroupCallData per 3GPP TS 29.002 V19.1.0 §17.7.1.
// The caller sends LongGroupId only to a VLR that indicated long Group ID
// support in UpdateLocation or RestoreData (3GPP TS 29.002 V19.1.0 §17.7.1).
// GroupId and LongGroupId are TBCD digit strings (alphabet
// "0123456789*#abc") of at most 6 and 8 characters; shorter values are
// padded with the TBCD filler on the wire (GroupId ::= TBCD-STRING
// (SIZE (3)), Long-GroupId ::= TBCD-STRING (SIZE (4))). When LongGroupId
// is present GroupId must be empty and is sent as six TBCD fillers, per
// TS 29.002 V19.1.0 §17.7.1. Marshal enforces this filler rule; Parse
// preserves both received IDs when both contain valid TBCD digits.
//
// AdditionalInfo is a BIT STRING (SIZE (1..136)) (3GPP TS 29.002 V19.1.0
// §17.7.1) of AdditionalInfoBits bits in (AdditionalInfoBits+7)/8 octets,
// like CsgID.
type VoiceGroupCallData struct {
	GroupId                 string                   // mandatory TBCD digits, at most 6; Marshal permits empty only with LongGroupId
	AdditionalSubscriptions *AdditionalSubscriptions // optional
	AdditionalInfo          HexBytes                 // optional BIT STRING content
	AdditionalInfoBits      int                      // its bit length, 1..136
	LongGroupId             string                   // optional TBCD digits, at most 8
}

// VBSDataList per 3GPP TS 29.002 V19.1.0 §17.7.1 (SIZE 1..50).
type VBSDataList []VoiceBroadcastData

// VGCSDataList per 3GPP TS 29.002 V19.1.0 §17.7.1 (SIZE 1..50).
type VGCSDataList []VoiceGroupCallData

// CancelLocationRes represents a CancelLocation response (opCode 3) per
// 3GPP TS 29.002. The response body carries only an optional
// ExtensionContainer; the wire response is effectively empty in practice.
type CancelLocationRes struct{}

// MCSSInfo (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.8.
// Carries multicall supplementary-service status and bearer counts.
type MCSSInfo struct {
	SsCode   SsCode   // [0] mandatory
	SsStatus HexBytes // [1] mandatory: Ext-SS-Status (1..5 octets); Parse keeps octet 1 (§17.7.8)
	NbrSB    int      // [2] mandatory: MaxMC-Bearers (2..7)
	NbrUser  int      // [3] mandatory: MC-Bearers (1..7)
}

// CSGSubscriptionData (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// CsgID is a 27-bit Closed Subscriber Group identifier (3GPP TS 29.002
// V19.1.0 §17.7.1); its bit length is explicit as in UserCSGInformation.
type CSGSubscriptionData struct {
	CsgID              HexBytes   // mandatory: CSG-Id BIT STRING (4 octets carrying 27 bits)
	CsgIDBits          int        // mandatory: SIZE (27), checked by the BER codec
	ExpirationDate     HexBytes   // optional: Time: four octets of NTP seconds since 1900-01-01 UTC; 2036 era wrap (RFC 6733 §4.3.1; TS 29.002 §17.7.8)
	LipaAllowedAPNList []HexBytes // [0] optional: list of APN OCTET STRINGs (SIZE 2..63), 1..50 entries when present
	PlmnId             HexBytes   // [1] optional: PLMN-Id (3 octets)
}

// CSGSubscriptionDataList (SEQUENCE SIZE 1..50 OF CSG-SubscriptionData) per
// 3GPP TS 29.002 V19.1.0 §17.7.1.
type CSGSubscriptionDataList []CSGSubscriptionData

// VPLMNCSGSubscriptionDataList (SEQUENCE SIZE 1..50 OF CSG-SubscriptionData)
// per 3GPP TS 29.002 V19.1.0 §17.7.1. Same shape as CSGSubscriptionDataList.
type VPLMNCSGSubscriptionDataList []CSGSubscriptionData

// AdjacentAccessRestrictionData (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type AdjacentAccessRestrictionData struct {
	PlmnId                   HexBytes                  // [0] mandatory: 3-octet PLMN-Id
	AccessRestrictionData    AccessRestrictionData     // [1] mandatory
	ExtAccessRestrictionData *ExtAccessRestrictionData // [2] optional
}

// AdjacentAccessRestrictionDataList (SEQUENCE SIZE 1..50 OF
// AdjacentAccessRestrictionData) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type AdjacentAccessRestrictionDataList []AdjacentAccessRestrictionData

// IMSIGroupId (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type IMSIGroupId struct {
	GroupServiceID uint32   // [0] mandatory: 0..4294967295
	PlmnId         HexBytes // [1] mandatory: 3-octet PLMN-Id
	LocalGroupID   HexBytes // [2] mandatory: 1..10 octets
}

// IMSIGroupIdList (SEQUENCE SIZE 1..50 OF IMSI-GroupId) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type IMSIGroupIdList []IMSIGroupId

// EDRXCycleLength (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// EDRXCycleLengthValue is a single-octet code per 3GPP TS 29.272 clause 7.3.216.
type EDRXCycleLength struct {
	// RatType: defined values are 0..5 (UsedRatUTRAN..UsedRatNBIOT);
	// the spec marks the enum as extensible, so Parse keeps an unknown
	// value, which Marshal refuses (ErrUsedRATTypeInvalid).
	RatType              UsedRatType // [0] mandatory
	EDRXCycleLengthValue HexBytes    // [1] mandatory: exactly 1 octet
}

// EDRXCycleLengthList (SEQUENCE SIZE 1..8 OF EDRX-Cycle-Length) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type EDRXCycleLengthList []EDRXCycleLength

// ResetIdList (SEQUENCE SIZE 1..50 OF Reset-Id) per 3GPP TS 29.002 V19.1.0
// §17.7.1. Each Reset-Id is an OCTET STRING (SIZE 1..4); the caller keeps
// Reset-Ids unique within the HPLMN.
type ResetIdList []HexBytes

// AMBR (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1. The two
// mandatory bandwidth fields are Bandwidth INTEGER (bits per second);
// the extended pair carries kbps values for >4 Gbps profiles.
type AMBR struct {
	MaxRequestedBandwidthUL         int64  // [0] mandatory, bits per second
	MaxRequestedBandwidthDL         int64  // [1] mandatory, bits per second
	ExtendedMaxRequestedBandwidthUL *int64 // [3] optional, kilobits per second
	ExtendedMaxRequestedBandwidthDL *int64 // [4] optional, kilobits per second
}

// SIPTOPermission (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Constants alias the go-asn1 spec exports.
type SIPTOPermission = gsm_map.SIPTOPermission

const (
	SIPTOAboveRanAllowed    SIPTOPermission = gsm_map.SIPTOPermissionSiptoAboveRanAllowed
	SIPTOAboveRanNotAllowed SIPTOPermission = gsm_map.SIPTOPermissionSiptoAboveRanNotAllowed
)

// SIPTOLocalNetworkPermission (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.1. Aliased from go-asn1.
type SIPTOLocalNetworkPermission = gsm_map.SIPTOLocalNetworkPermission

const (
	SIPTOAtLocalNetworkAllowed    SIPTOLocalNetworkPermission = gsm_map.SIPTOLocalNetworkPermissionSiptoAtLocalNetworkAllowed
	SIPTOAtLocalNetworkNotAllowed SIPTOLocalNetworkPermission = gsm_map.SIPTOLocalNetworkPermissionSiptoAtLocalNetworkNotAllowed
)

// LIPAPermission (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Aliased from go-asn1.
type LIPAPermission = gsm_map.LIPAPermission

const (
	LIPAProhibited  LIPAPermission = gsm_map.LIPAPermissionLipaProhibited
	LIPAOnly        LIPAPermission = gsm_map.LIPAPermissionLipaOnly
	LIPAConditional LIPAPermission = gsm_map.LIPAPermissionLipaConditional
)

// NIDDMechanism (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Default (when absent) is sGi-based-data-delivery (0) per spec.
// Aliased from go-asn1.
type NIDDMechanism = gsm_map.NIDDMechanism

const (
	NIDDSGiBasedDataDelivery  NIDDMechanism = gsm_map.NIDDMechanismSGiBasedDataDelivery
	NIDDSCEFBasedDataDelivery NIDDMechanism = gsm_map.NIDDMechanismSCEFBasedDataDelivery
)

// PDPContext (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Mandatory fields: PdpContextId, PdpType, QosSubscribed, Apn.
// VplmnAddressAllowed is an OPTIONAL ASN.1 NULL — true means present.
// All other fields are optional pointers / slices; the zero-value
// (nil pointer, nil slice, false bool) means the field is omitted from
// the wire encoding.
//
// Field ordering follows the ASN.1 tag order from the spec
// (mandatory base fields first, then extensions [0]..[14]).
//
// The Ext-QoS-Subscribed extension chain is hierarchical per
// 3GPP TS 29.002 V19.1.0 §17.7.1: Marshal requires Ext2 after Ext,
// Ext3 after Ext2, Ext4 after Ext3, and ExtPdpAddress with PdpAddress.
// Parse preserves each received extension independently.
type PDPContext struct {
	PdpContextId        int      // mandatory, ContextId 1..50
	PdpType             HexBytes // [16] mandatory, OCTET STRING SIZE 2
	PdpAddress          HexBytes // [17] optional, OCTET STRING SIZE 1..16 (nil = absent)
	QosSubscribed       HexBytes // [18] mandatory, OCTET STRING SIZE 3
	VplmnAddressAllowed bool     // [19] optional NULL — true when present
	Apn                 HexBytes // [20] mandatory, OCTET STRING SIZE 2..63

	ExtQoSSubscribed            HexBytes                     // [0] optional, SIZE 1..9
	PdpChargingCharacteristics  HexBytes                     // [1] optional, SIZE 2
	Ext2QoSSubscribed           HexBytes                     // [2] optional, SIZE 1..3 (Marshal requires ExtQoSSubscribed)
	Ext3QoSSubscribed           HexBytes                     // [3] optional, SIZE 1..2 (Marshal requires Ext2QoSSubscribed)
	Ext4QoSSubscribed           HexBytes                     // [4] optional, SIZE 1 (Marshal requires Ext3QoSSubscribed)
	ApnOiReplacement            HexBytes                     // [5] optional, SIZE 9..100
	ExtPdpType                  HexBytes                     // [6] optional, SIZE 2
	ExtPdpAddress               HexBytes                     // [7] optional, SIZE 1..16
	SiptoPermission             *SIPTOPermission             // [8] optional
	LipaPermission              *LIPAPermission              // [9] optional
	Ambr                        *AMBR                        // [10] optional
	RestorationPriority         HexBytes                     // [11] optional, SIZE 1
	SiptoLocalNetworkPermission *SIPTOLocalNetworkPermission // [12] optional
	NIDDMechanism               *NIDDMechanism               // [13] optional
	SCEFID                      HexBytes                     // [14] optional, FQDN SIZE 9..255
}

// GPRSDataList (SEQUENCE SIZE 1..50 OF PDP-Context) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type GPRSDataList []PDPContext

// GPRSSubscriptionData (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type GPRSSubscriptionData struct {
	// The caller includes CompleteDataListIncluded only in the first segment
	// of GPRSSubscriptionData when segmented (3GPP TS 29.002 V19.1.0 §17.7.1).
	CompleteDataListIncluded bool         // optional NULL — true when present
	GprsDataList             GPRSDataList // [1] mandatory, 1..50 entries
	ApnOiReplacement         HexBytes     // [3] optional, OCTET STRING SIZE 9..100
}

// LSAOnlyAccessIndicator (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Aliased from go-asn1.
type LSAOnlyAccessIndicator = gsm_map.LSAOnlyAccessIndicator

const (
	LSAAccessOutsideAllowed    LSAOnlyAccessIndicator = gsm_map.LSAOnlyAccessIndicatorAccessOutsideLSAsAllowed
	LSAAccessOutsideRestricted LSAOnlyAccessIndicator = gsm_map.LSAOnlyAccessIndicatorAccessOutsideLSAsRestricted
)

// LSAData (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type LSAData struct {
	LsaIdentity            HexBytes // [0] mandatory, OCTET STRING SIZE 3
	LsaAttributes          HexBytes // [1] mandatory, OCTET STRING SIZE 1
	LsaActiveModeIndicator bool     // [2] optional NULL — true when present
}

// LSADataList (SEQUENCE SIZE 1..20 OF LSAData) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type LSADataList []LSAData

// LSAInformation (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type LSAInformation struct {
	// The caller includes CompleteDataListIncluded only in the first segment
	// of LSAInformation when segmented (3GPP TS 29.002 V19.1.0 §17.7.1).
	CompleteDataListIncluded bool                    // optional NULL — true when present
	LsaOnlyAccessIndicator   *LSAOnlyAccessIndicator // [1] optional
	LsaDataList              LSADataList             // [2] optional, 1..20 entries when present
}

// PDNConnectionContinuity (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.1. Aliased from go-asn1.
type PDNConnectionContinuity = gsm_map.PDNConnectionContinuity

const (
	PDNConnectionMaintain                             PDNConnectionContinuity = gsm_map.PDNConnectionContinuityMaintainPDNConnection
	PDNConnectionDisconnectWithReactivationRequest    PDNConnectionContinuity = gsm_map.PDNConnectionContinuityDisconnectPDNConnectionWithReactivationRequest
	PDNConnectionDisconnectWithoutReactivationRequest PDNConnectionContinuity = gsm_map.PDNConnectionContinuityDisconnectPDNConnectionWithoutReactivationRequest
)

// PDNGWAllocationType (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Aliased from go-asn1.
type PDNGWAllocationType = gsm_map.PDNGWAllocationType

const (
	PDNGWAllocationStatic  PDNGWAllocationType = gsm_map.PDNGWAllocationTypeStatic
	PDNGWAllocationDynamic PDNGWAllocationType = gsm_map.PDNGWAllocationTypeDynamic
)

// WLANOffloadabilityIndication (ENUMERATED) per TS 29.002.
// Aliased from go-asn1.
type WLANOffloadabilityIndication = gsm_map.WLANOffloadabilityIndication

const (
	WLANOffloadabilityNotAllowed WLANOffloadabilityIndication = gsm_map.WLANOffloadabilityIndicationNotAllowed
	WLANOffloadabilityAllowed    WLANOffloadabilityIndication = gsm_map.WLANOffloadabilityIndicationAllowed
)

// AllocationRetentionPriority (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1. PriorityLevel is an opaque INTEGER per spec
// (3GPP TS 29.212 defines actual semantics). Pre-emption flags are
// optional BOOLEANs.
type AllocationRetentionPriority struct {
	PriorityLevel           int64 // [0] mandatory
	PreEmptionCapability    *bool // [1] optional
	PreEmptionVulnerability *bool // [2] optional
}

// EPSQoSSubscribed (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// QoS-Class-Identifier is INTEGER (1..9) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type EPSQoSSubscribed struct {
	QosClassIdentifier          int                         // [0] mandatory, 1..9
	AllocationRetentionPriority AllocationRetentionPriority // [1] mandatory
}

// SpecificAPNInfo (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// PdnGwIdentity is the shared public type,
// which enforces strict spec sizes (IPv4=4, IPv6=16) and the
// "at least one identity present" rule.
type SpecificAPNInfo struct {
	Apn           HexBytes      // [0] mandatory, APN SIZE 2..63
	PdnGwIdentity PdnGwIdentity // [1] mandatory
}

// SpecificAPNInfoList (SEQUENCE SIZE 1..50 OF SpecificAPNInfo) per
// 3GPP TS 29.002 V19.1.0 §17.7.1. The field is OPTIONAL on the
// wire; in this public API absence is represented by a nil slice.
// A non-nil empty slice (len == 0) is rejected as a size violation —
// callers must use nil rather than `SpecificAPNInfoList{}` to mean
// "absent". This matches the package convention for OPTIONAL
// SEQUENCE OF lists with SIZE (1..N) constraints (e.g.
// CSGSubscriptionDataList, EPSDataList, GPRSDataList).
type SpecificAPNInfoList []SpecificAPNInfo

// WLANOffloadability (SEQUENCE) per TS 29.002. Both fields optional.
type WLANOffloadability struct {
	WlanOffloadabilityEUTRAN *WLANOffloadabilityIndication // [0] optional
	WlanOffloadabilityUTRAN  *WLANOffloadabilityIndication // [1] optional
}

// APNConfiguration (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Mandatory fields: ContextId, PdnType, Apn, EpsQosSubscribed.
// VplmnAddressAllowed and NonIPPDNTypeIndicator are OPTIONAL ASN.1 NULL
// fields modeled as bool (true means present).
//
// Field ordering follows the ASN.1 tag order. Tag [11]
// (extensionContainer) is intentionally omitted from the public type
// per the package-wide convention that ExtensionContainer is opaque
// metadata not surfaced to callers. It is dropped on decode and
// emitted as absent on encode — callers requiring opaque pass-through
// must add it at a higher layer.
type APNConfiguration struct {
	ContextId                   int                          // [0] mandatory, ContextId 1..50
	PdnType                     HexBytes                     // [1] mandatory, OCTET STRING SIZE 1
	ServedPartyIPIPv4Address    HexBytes                     // [2] optional, PDP-Address SIZE 1..16
	Apn                         HexBytes                     // [3] mandatory, APN SIZE 2..63
	EpsQosSubscribed            EPSQoSSubscribed             // [4] mandatory
	PdnGwIdentity               *PdnGwIdentity               // [5] optional
	PdnGwAllocationType         *PDNGWAllocationType         // [6] optional
	VplmnAddressAllowed         bool                         // [7] optional NULL — true when present
	ChargingCharacteristics     HexBytes                     // [8] optional, OCTET STRING SIZE 2
	Ambr                        *AMBR                        // [9] optional
	SpecificAPNInfoList         SpecificAPNInfoList          // [10] optional, 1..50 entries when present
	ServedPartyIPIPv6Address    HexBytes                     // [12] optional, PDP-Address SIZE 1..16
	ApnOiReplacement            HexBytes                     // [13] optional, SIZE 9..100
	SiptoPermission             *SIPTOPermission             // [14] optional
	LipaPermission              *LIPAPermission              // [15] optional
	RestorationPriority         HexBytes                     // [16] optional, SIZE 1
	SiptoLocalNetworkPermission *SIPTOLocalNetworkPermission // [17] optional
	WlanOffloadability          *WLANOffloadability          // [18] optional
	NonIPPDNTypeIndicator       bool                         // [19] optional NULL — true when present
	NIDDMechanism               *NIDDMechanism               // [20] optional
	SCEFID                      HexBytes                     // [21] optional, FQDN SIZE 9..255
	PdnConnectionContinuity     *PDNConnectionContinuity     // [22] optional
}

// EPSDataList (SEQUENCE SIZE 1..50 OF APN-Configuration) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type EPSDataList []APNConfiguration

// APNConfigurationProfile (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// The caller includes CompleteDataListIncluded only in the first segment
// of APNConfigurationProfile when segmented (3GPP TS 29.002 V19.1.0 §17.7.1).
type APNConfigurationProfile struct {
	DefaultContext           int         // mandatory, ContextId 1..50
	CompleteDataListIncluded bool        // optional NULL — true when present
	EpsDataList              EPSDataList // [1] mandatory, 1..50 entries
	AdditionalDefaultContext *int        // [3] optional, ContextId 1..50
}

// EPSSubscriptionData (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// All fields are OPTIONAL per spec. ApnConfigurationProfile typically
// carries the substantive payload, but the spec does not mandate it;
// callers requiring its presence should validate at their layer.
// The MpsCSPriority, MpsEPSPriority, and SubscribedVsrvcc fields are
// OPTIONAL ASN.1 NULL flags modeled as bool.
type EPSSubscriptionData struct {
	ApnOiReplacement        HexBytes                 // [0] optional, SIZE 9..100
	RfspId                  *int                     // [2] optional, INTEGER 1..256
	Ambr                    *AMBR                    // [3] optional
	ApnConfigurationProfile *APNConfigurationProfile // [4] optional
	// StnSr [6] OPTIONAL ISDN-AddressString. Empty digits string means
	// absent; a present wire frame that decodes to empty digits is
	// rejected on the decode path to keep round-trip semantics stable.
	StnSr            string // [6] optional, ISDN-AddressString digits
	StnSrNature      uint8  // ISDN-AddressString nature-of-address octet
	StnSrPlan        uint8  // ISDN-AddressString numbering-plan octet
	MpsCSPriority    bool   // [7] optional NULL — true when present
	MpsEPSPriority   bool   // [8] optional NULL — true when present
	SubscribedVsrvcc bool   // [9] optional NULL — true when present
}

// ============================================================================
// LCS-Information (3GPP TS 29.002 V19.1.0 §17.7.1)
// ============================================================================

// GMLCRestriction (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Aliased from go-asn1. The encoder accepts only the listed values; the
// decoder ignores any other value, leaving the parameter absent (3GPP TS
// 29.002 V19.1.0 §17.7.1).
type GMLCRestriction = gsm_map.GMLCRestriction

const (
	GMLCRestrictionGmlcList    GMLCRestriction = gsm_map.GMLCRestrictionGmlcList
	GMLCRestrictionHomeCountry GMLCRestriction = gsm_map.GMLCRestrictionHomeCountry
)

// NotificationToMSUser (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// Aliased from go-asn1. The encoder accepts only the listed values; the
// decoder ignores any other value, leaving the parameter absent (3GPP TS
// 29.002 V19.1.0 §17.7.1).
type NotificationToMSUser = gsm_map.NotificationToMSUser

const (
	NotifyLocationAllowed                         NotificationToMSUser = gsm_map.NotificationToMSUserNotifyLocationAllowed
	NotifyAndVerifyLocationAllowedIfNoResponse    NotificationToMSUser = gsm_map.NotificationToMSUserNotifyAndVerifyLocationAllowedIfNoResponse
	NotifyAndVerifyLocationNotAllowedIfNoResponse NotificationToMSUser = gsm_map.NotificationToMSUserNotifyAndVerifyLocationNotAllowedIfNoResponse
	NotificationLocationNotAllowed                NotificationToMSUser = gsm_map.NotificationToMSUserLocationNotAllowed
)

// LCSClientInternalID (ENUMERATED) per TS 29.002
// §17.7.8 (gsm_map.LCSClientInternalID).
// Aliased from go-asn1.
// For a CAMEL phase 3 PLMN operator client the caller uses
// LCSClientTargetMSsubscribedService (3GPP TS 29.002 V19.1.0 §17.7.8).
type LCSClientInternalID = gsm_map.LCSClientInternalID

const (
	LCSClientBroadcastService          LCSClientInternalID = gsm_map.LCSClientInternalIDBroadcastService
	LCSClientOAndMHPLMN                LCSClientInternalID = gsm_map.LCSClientInternalIDOAndMHPLMN
	LCSClientOAndMVPLMN                LCSClientInternalID = gsm_map.LCSClientInternalIDOAndMVPLMN
	LCSClientAnonymousLocation         LCSClientInternalID = gsm_map.LCSClientInternalIDAnonymousLocation
	LCSClientTargetMSsubscribedService LCSClientInternalID = gsm_map.LCSClientInternalIDTargetMSsubscribedService
)

// LCSClientExternalID (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.8
// in the go-asn1 library. Surfaces the optional ISDN-AddressString as a
// digits string + nature/plan triple consistent with the rest of the
// public API.
type LCSClientExternalID struct {
	ExternalAddress       string // optional ISDN-AddressString digits (empty = absent)
	ExternalAddressNature uint8
	ExternalAddressPlan   uint8
}

// ExternalClient (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type ExternalClient struct {
	ClientIdentity       LCSClientExternalID   // mandatory
	GmlcRestriction      *GMLCRestriction      // [0] optional
	NotificationToMSUser *NotificationToMSUser // [1] optional
}

// ExternalClientList (SEQUENCE SIZE 0..5 OF ExternalClient) per
// 3GPP TS 29.002 V19.1.0 §17.7.1.
//
// An empty slice is valid; CUG-SubscriptionList also allows zero entries
// (3GPP TS 29.002 V19.1.0 §17.7.1).
type ExternalClientList []ExternalClient

// ExtExternalClientList (SEQUENCE SIZE 1..35 OF ExternalClient) per
// 3GPP TS 29.002 V19.1.0 §17.7.1.
type ExtExternalClientList []ExternalClient

// PLMNClientList (SEQUENCE SIZE 1..5 OF LCSClientInternalID) per
// 3GPP TS 29.002 V19.1.0 §17.7.1.
// For a CAMEL phase 3 PLMN operator client the caller uses
// LCSClientTargetMSsubscribedService (3GPP TS 29.002 V19.1.0 §17.7.8).
type PLMNClientList []LCSClientInternalID

// ServiceType (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type ServiceType struct {
	ServiceTypeIdentity  int64                 // mandatory, LCSServiceTypeID INTEGER
	GmlcRestriction      *GMLCRestriction      // [0] optional
	NotificationToMSUser *NotificationToMSUser // [1] optional
}

// ServiceTypeList (SEQUENCE SIZE 1..32 OF ServiceType) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type ServiceTypeList []ServiceType

// LCSPrivacyClass (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// SsCode is a single-octet SS-Code; SsStatus is the Ext-SS-Status
// OCTET STRING (SIZE 1..5) shared with Ext-SS-Info.
type LCSPrivacyClass struct {
	SsCode               SsCode                // mandatory
	SsStatus             HexBytes              // mandatory, Ext-SS-Status 1..5 octets; Parse keeps octet 1 (§17.7.8)
	NotificationToMSUser *NotificationToMSUser // [0] optional
	// SS-Code callSessionRelated additionally requires visited-node LCS Release 4+ (§17.7.1).
	ExternalClientList ExternalClientList // [1] optional, 0..5 entries
	PlmnClientList     PLMNClientList     // [2] optional, 1..5 entries when present
	// The caller must ensure visited-node LCS Release 4+ and White Book SCCP (§17.7.1).
	ExtExternalClientList ExtExternalClientList // [4] optional, 1..35 entries when present
	// The caller must ensure visited-node LCS Release 5+ (§17.7.1).
	ServiceTypeList ServiceTypeList // [5] optional, 1..32 entries when present
}

// LCSPrivacyExceptionList (SEQUENCE SIZE 1..4 OF LCS-PrivacyClass) per
// 3GPP TS 29.002 V19.1.0 §17.7.1.
type LCSPrivacyExceptionList []LCSPrivacyClass

// MOLRClass (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type MOLRClass struct {
	SsCode   SsCode   // mandatory
	SsStatus HexBytes // mandatory, Ext-SS-Status 1..5 octets; Parse keeps octet 1 (§17.7.8)
}

// MOLRList (SEQUENCE SIZE 1..3 OF MOLR-Class) per 3GPP TS 29.002 V19.1.0 §17.7.1.
type MOLRList []MOLRClass

// GMLCList (SEQUENCE SIZE 1..5 OF ISDN-AddressString) per 3GPP TS 29.002
// V19.1.0 §17.7.1. Each entry is an ISDN-AddressString of 1..9 octets, at
// most 16 digits; Marshal and Parse reject a longer one with the codec's
// *ber.ValidationError and one without digits with ErrGMLCListEntryEmpty.
// The caller sends the complete GMLCList in one segment when segmentation
// is used (3GPP TS 29.002 V19.1.0 §17.7.1).
type GMLCList []ISDNNumber

// LCSInformation (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// All four lists are OPTIONAL. AddLcsPrivacyExceptionList requires an
// LcsPrivacyExceptionList of four classes and no SS-Code in both lists
// (ErrLCSAddPrivacyExceptionListNotAllowed,
// ErrLCSPrivacyClassDuplicateSSCode); Parse discards an
// AddLcsPrivacyExceptionList received without four classes.
type LCSInformation struct {
	GmlcList                   GMLCList                // [0] optional, 1..5 entries when present
	LcsPrivacyExceptionList    LCSPrivacyExceptionList // [1] optional, 1..4 entries when present
	MolrList                   MOLRList                // [2] optional, 1..3 entries when present
	AddLcsPrivacyExceptionList LCSPrivacyExceptionList // [3] optional, 1..4 entries when present
}

// ============================================================================
// ProvideSubscriberLocation foundation types (TS 29.002 §17.7.13)
// ============================================================================
//
// The LCS types shared by ProvideSubscriberLocation (opCode 83) and
// SubscriberLocationReport (opCode 86).

// LocationEstimateType (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// Extensible enum. Aliased from go-asn1. Marshal sends only the listed
// values. 3GPP TS 29.002 V19.1.0 §17.7.13: "a ProvideSubscriberLocation-Arg
// containing an unrecognized LocationEstimateType shall be rejected by the
// receiver with a return error cause of unexpected data value", so Parse
// rejects it with ErrLocationEstimateTypeUnrecognized.
type LocationEstimateType = gsm_map.LocationEstimateType

const (
	LocationEstimateCurrentLocation              LocationEstimateType = gsm_map.LocationEstimateTypeCurrentLocation
	LocationEstimateCurrentOrLastKnownLocation   LocationEstimateType = gsm_map.LocationEstimateTypeCurrentOrLastKnownLocation
	LocationEstimateInitialLocation              LocationEstimateType = gsm_map.LocationEstimateTypeInitialLocation
	LocationEstimateActivateDeferredLocation     LocationEstimateType = gsm_map.LocationEstimateTypeActivateDeferredLocation
	LocationEstimateCancelDeferredLocation       LocationEstimateType = gsm_map.LocationEstimateTypeCancelDeferredLocation
	LocationEstimateNotificationVerificationOnly LocationEstimateType = gsm_map.LocationEstimateTypeNotificationVerificationOnly
)

// DeferredLocationEventType (BIT STRING SIZE 1..16) per 3GPP TS 29.002 V19.1.0 §17.7.13. 5 named bits (msAvailable through periodicLDR).
// Surfaced as a bools-only struct to match the package's BIT STRING surrogate
// pattern (e.g., SupportedCamelPhases). Codec lives with PSL converters.
//
// 3GPP TS 29.002 V19.1.0 §17.7.13: "a ProvideSubscriberLocation-Arg
// containing other values than listed above in DeferredLocationEventType
// shall be rejected by the receiver with a return error cause of unexpected
// data value", so ParseProvideSubscriberLocationArg rejects any other set bit
// with ErrDeferredLocationEventTypeUnrecognized. The clause names that
// argument only: the deferredmt-lrData of a SubscriberLocationReport-Arg
// ignores the other bits.
type DeferredLocationEventType struct {
	MsAvailable      bool // bit 0
	EnteringIntoArea bool // bit 1
	LeavingFromArea  bool // bit 2
	BeingInsideArea  bool // bit 3
	PeriodicLDR      bool // bit 4
}

// LocationType (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// Mandatory in PSL-Arg.
type LocationType struct {
	LocationEstimateType      LocationEstimateType       // [0] mandatory
	DeferredLocationEventType *DeferredLocationEventType // [1] optional, present only past the extensibility marker
}

// LCSClientType (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// Extensible enum. Aliased from go-asn1. Marshal sends only the listed
// values. 3GPP TS 29.002 V19.1.0 §17.7.13: "unrecognized values may be
// ignored if the LCS client uses the privacy override
// otherwise, an unrecognized value shall be treated as unexpected data by a receiver
// a return error shall then be returned if received in a MAP invoke". Parse
// keeps an unrecognized value in a ProvideSubscriberLocation-Arg with
// privacyOverride and otherwise rejects it with ErrLCSClientTypeUnrecognized.
type LCSClientType = gsm_map.LCSClientType

const (
	LCSClientTypeEmergencyServices       LCSClientType = gsm_map.LCSClientTypeEmergencyServices
	LCSClientTypeValueAddedServices      LCSClientType = gsm_map.LCSClientTypeValueAddedServices
	LCSClientTypePlmnOperatorServices    LCSClientType = gsm_map.LCSClientTypePlmnOperatorServices
	LCSClientTypeLawfulInterceptServices LCSClientType = gsm_map.LCSClientTypeLawfulInterceptServices
)

// LCSFormatIndicator (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// Extensible enum. Aliased from go-asn1.
type LCSFormatIndicator = gsm_map.LCSFormatIndicator

const (
	LCSFormatLogicalName  LCSFormatIndicator = gsm_map.LCSFormatIndicatorLogicalName
	LCSFormatEMailAddress LCSFormatIndicator = gsm_map.LCSFormatIndicatorEMailAddress
	LCSFormatMsisdn       LCSFormatIndicator = gsm_map.LCSFormatIndicatorMsisdn
	LCSFormatUrl          LCSFormatIndicator = gsm_map.LCSFormatIndicatorUrl
	LCSFormatSipUrl       LCSFormatIndicator = gsm_map.LCSFormatIndicatorSipUrl
)

// LCSClientName (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// NameString is a USSD-String of 1..63 octets per maxNameStringLength.
// Surfaced as an opaque byte slice coded per DataCodingScheme; decode it
// with DataCodingScheme.Decode.
//
// Note: the spec assigns tags [0]/[2]/[3] (skipping [1]) for these fields;
// the gap is intentional in the ASN.1 module and is not an off-by-one in
// this Go surface.
type LCSClientName struct {
	DataCodingScheme   USSDDataCodingScheme // [0] mandatory
	NameString         HexBytes             // [2] mandatory, NameString 1..63 octets
	LcsFormatIndicator *LCSFormatIndicator  // [3] optional, present only past the extensibility marker
}

// LCSRequestorID (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// RequestorIDString is a USSD-String of 1..63 octets per
// maxRequestorIDStringLength.
type LCSRequestorID struct {
	DataCodingScheme   USSDDataCodingScheme // [0] mandatory
	RequestorIDString  HexBytes             // [1] mandatory, RequestorIDString 1..63 octets
	LcsFormatIndicator *LCSFormatIndicator  // [2] optional, present only past the extensibility marker
}

// LCSClientID (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// LcsClientDialedByMS is an AddressString surfaced as digits + nature/plan
// triple consistent with the rest of the public API.
type LCSClientID struct {
	LcsClientType       LCSClientType        // [0] mandatory
	LcsClientExternalID *LCSClientExternalID // [1] optional
	// LcsClientDialedByMS, if present, is conveyed as an AddressString.
	// Empty digits = absent.
	LcsClientDialedByMS       string // [2] optional, AddressString digits
	LcsClientDialedByMSNature uint8
	LcsClientDialedByMSPlan   uint8
	LcsClientInternalID       *LCSClientInternalID // [3] optional
	LcsClientName             *LCSClientName       // [4] optional
	LcsAPN                    HexBytes             // [5] optional, APN OCTET STRING (past extensibility marker)
	LcsRequestorID            *LCSRequestorID      // [6] optional (past extensibility marker)
}

// ResponseTimeCategory (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// Extensible enum; spec exception: unknown values shall be treated as
// delaytolerant(1) on decode. Aliased from go-asn1; the lenient remap
// happens in the decoder.
type ResponseTimeCategory = gsm_map.ResponseTimeCategory

const (
	ResponseTimeLowdelay      ResponseTimeCategory = gsm_map.ResponseTimeCategoryLowdelay
	ResponseTimeDelaytolerant ResponseTimeCategory = gsm_map.ResponseTimeCategoryDelaytolerant
)

// ResponseTime (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// An expandable SEQUENCE per spec, carrying the category.
type ResponseTime struct {
	ResponseTimeCategory ResponseTimeCategory // mandatory
}

// LCSQoSClass (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.13
// LCS-QoS-Class: bestEffort(0), assured(1), extensible. "an unrecognized
// value shall be treated the same as value 0 (bestEffort)", so Parse decodes
// any other value as LCSQoSClassBestEffort, and Marshal sends only the two
// listed values (ErrLCSQoSClassInvalid). Aliased from go-asn1.
type LCSQoSClass = gsm_map.LCSQoSClass

const (
	LCSQoSClassBestEffort LCSQoSClass = gsm_map.LCSQoSClassBestEffort
	LCSQoSClassAssured    LCSQoSClass = gsm_map.LCSQoSClassAssured
)

// LCSQoS (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// All fields optional. Horizontal/Vertical-Accuracy are raw single-octet
// HexBytes. Marshal requires bit 8 zero; Parse preserves the complete octet
// (3GPP TS 29.002 V19.1.0 §17.7.13).
//
// LcsQosClass carries lcs-qos-class. 3GPP TS 29.002 V19.1.0 §13A.2.3 says
// the LCS QoS of a ProvideSubscriberLocation "indicates the required quality
// of service in terms of response time, accuracy and lcs qos class", while
// the §17.7.13 ASN.1 comment says "lcs-qos-class may only be included in
// MO-LR request sent by the UE to the network". The package follows
// §13A.2.3 and §7.6.11.8, which list the LCS QoS Class.
//
// Note: the ASN.1 definition includes an optional ExtensionContainer at
// tag [4]; consistent with the package-wide convention (see
// APNConfiguration), it is opaque metadata not surfaced to callers.
// It is dropped on decode and emitted as absent on encode — callers
// requiring opaque pass-through must add it at a higher layer.
type LCSQoS struct {
	HorizontalAccuracy        HexBytes      // [0] optional, 1 octet per TS 23.032
	VerticalCoordinateRequest bool          // [1] optional NULL; true when present, false when absent
	VerticalAccuracy          HexBytes      // [2] optional, 1 octet per TS 23.032
	ResponseTime              *ResponseTime // [3] optional
	VelocityRequest           bool          // [5] optional NULL; true when present, false when absent; present only past the extensibility marker
	LcsQosClass               *LCSQoSClass  // [6] optional, past the extensibility marker; nil = absent
}

// PrivacyCheckRelatedAction (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.13. Aliased from go-asn1. Extensible: the encoder
// accepts only the listed values. 3GPP TS 29.002 V19.1.0 §17.7.13: "a
// ProvideSubscriberLocation-Arg containing an unrecognized
// PrivacyCheckRelatedAction shall be rejected by the receiver with a return
// error cause of unexpected data value", so Parse rejects it with
// ErrPrivacyCheckRelatedActionUnrecognized.
type PrivacyCheckRelatedAction = gsm_map.PrivacyCheckRelatedAction

const (
	PrivacyCheckAllowedWithoutNotification PrivacyCheckRelatedAction = gsm_map.PrivacyCheckRelatedActionAllowedWithoutNotification
	PrivacyCheckAllowedWithNotification    PrivacyCheckRelatedAction = gsm_map.PrivacyCheckRelatedActionAllowedWithNotification
	PrivacyCheckAllowedIfNoResponse        PrivacyCheckRelatedAction = gsm_map.PrivacyCheckRelatedActionAllowedIfNoResponse
	PrivacyCheckRestrictedIfNoResponse     PrivacyCheckRelatedAction = gsm_map.PrivacyCheckRelatedActionRestrictedIfNoResponse
	PrivacyCheckNotAllowed                 PrivacyCheckRelatedAction = gsm_map.PrivacyCheckRelatedActionNotAllowed
)

// LCSPrivacyCheck (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
type LCSPrivacyCheck struct {
	CallSessionUnrelated PrivacyCheckRelatedAction  // [0] mandatory
	CallSessionRelated   *PrivacyCheckRelatedAction // [1] optional
}

// LCSCodeword (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// LcsCodewordString is a USSD-String of 1..20 octets per
// maxLCSCodewordStringLength.
type LCSCodeword struct {
	DataCodingScheme  USSDDataCodingScheme // [0] mandatory
	LcsCodewordString HexBytes             // [1] mandatory, LCSCodewordString 1..20 octets
}

// AccuracyFulfilmentIndicator (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.13. Extensible enum. Aliased from go-asn1.
type AccuracyFulfilmentIndicator = gsm_map.AccuracyFulfilmentIndicator

const (
	AccuracyFulfilmentRequestedAccuracyFulfilled    AccuracyFulfilmentIndicator = gsm_map.AccuracyFulfilmentIndicatorRequestedAccuracyFulfilled
	AccuracyFulfilmentRequestedAccuracyNotFulfilled AccuracyFulfilmentIndicator = gsm_map.AccuracyFulfilmentIndicatorRequestedAccuracyNotFulfilled
)

// SupportedGADShapes (BIT STRING SIZE 7..16) per 3GPP TS 29.002 V19.1.0 §17.7.13. 7 named bits per 3GPP TS 23.032.
// Surfaced as a bools-only struct following the package BIT STRING pattern.
type SupportedGADShapes struct {
	EllipsoidPoint                                    bool // bit 0
	EllipsoidPointWithUncertaintyCircle               bool // bit 1
	EllipsoidPointWithUncertaintyEllipse              bool // bit 2
	Polygon                                           bool // bit 3
	EllipsoidPointWithAltitude                        bool // bit 4
	EllipsoidPointWithAltitudeAndUncertaintyEllipsoid bool // bit 5
	EllipsoidArc                                      bool // bit 6
}

// LCSPriority (OCTET STRING SIZE 1) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// Per spec: 0 = highest, 1 = normal, all other values treated as 1
// (3GPP TS 29.002 V19.1.0 §17.7.13). Marshal sends only {0x00} or {0x01}
// (ErrLCSPriorityInvalid); Parse decodes any other value as {0x01}.
type LCSPriority = HexBytes

// LCSReferenceNumber (OCTET STRING SIZE 1) per TS 29.002
// §17.7.13 — single-octet PSL/SLR correlation reference.
type LCSReferenceNumber = HexBytes

// ============================================================================
// PSL geographical / positioning data types (TS 29.002 §17.7.13)
// ============================================================================
//
// OCTET STRING and INTEGER types referenced by ProvideSubscriberLocation-Res
// (opCode 83) and deferred-MT-LR responses. Contents are opaque
// per the cited 3GPP specs (TS 23.032 for geographical/velocity data,
// TS 49.031 for GERAN/GANSS positioning data, TS 25.413 for UTRAN
// positioning data) — this package preserves them verbatim and leaves
// interpretation to callers.
//
// All types are byte aliases (= HexBytes) or int64 wire surrogates so
// they compose cleanly with the existing public-API patterns
// (extensionContainer-style opaque pass-through).

// ExtGeographicalInformation (OCTET STRING SIZE 1..20) per 3GPP TS 29.002 V19.1.0 §17.7.13. Carries a 3GPP TS 23.032 geographical
// information element; only a subset of TS 23.032 shapes is allowed
// in this field (see 3GPP TS 29.002 V19.1.0 §17.7.13).
type ExtGeographicalInformation = HexBytes

// AddGeographicalInformation (OCTET STRING SIZE 1..91) per 3GPP TS 29.002 V19.1.0 §17.7.13. Carries a 3GPP TS 23.032 geographical
// information element; all TS 23.032 shapes are allowed in this field
// (the wider size bound vs Ext-GeographicalInformation reflects that).
type AddGeographicalInformation = HexBytes

// VelocityEstimate (OCTET STRING SIZE 4..7) per 3GPP TS 29.002 V19.1.0 §17.7.13. Carries a 3GPP TS 23.032 velocity
// description element.
type VelocityEstimate = HexBytes

// PositioningDataInformation (OCTET STRING SIZE 2..10) per 3GPP TS 29.002 V19.1.0 §17.7.13. GERAN positioning data per 3GPP TS 49.031.
type PositioningDataInformation = HexBytes

// UtranPositioningDataInfo (OCTET STRING SIZE 3..11) per 3GPP TS 29.002 V19.1.0 §17.7.13. UTRAN positioning data
// (positioningDataDiscriminator + positioningDataSet) per 3GPP TS 25.413.
type UtranPositioningDataInfo = HexBytes

// GeranGANSSpositioningData (OCTET STRING SIZE 2..10) per 3GPP TS 29.002 V19.1.0 §17.7.13. GERAN GANSS positioning data per
// 3GPP TS 49.031.
type GeranGANSSpositioningData = HexBytes

// UtranGANSSpositioningData (OCTET STRING SIZE 1..9) per 3GPP TS 29.002 V19.1.0 §17.7.13. UTRAN GANSS positioning data
// (GANSS-PositioningDataSet only) per 3GPP TS 25.413.
type UtranGANSSpositioningData = HexBytes

// UtranAdditionalPositioningData (OCTET STRING SIZE 1..8) per 3GPP TS 29.002 V19.1.0 §17.7.13. UTRAN Additional-PositioningDataSet only,
// per 3GPP TS 25.413.
type UtranAdditionalPositioningData = HexBytes

// UtranCivicAddress (OCTET STRING) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// CivicAddress only, per 3GPP TS 25.413. The spec puts no explicit size
// bound on the wire; size validation is left to the caller.
type UtranCivicAddress = HexBytes

// UtranBaroPressureMeas (INTEGER 30000..115000) per 3GPP TS 29.002 V19.1.0 §17.7.13. UTRAN BarometricPressureMeasurement per
// 3GPP TS 25.413. Raw value per the cited spec; no scaling is applied
// here. Aliased from go-asn1's gsm_map.UtranBaroPressureMeas, which is
// int64-backed.
type UtranBaroPressureMeas = gsm_map.UtranBaroPressureMeas

// ============================================================================
// PSL area-event / periodic / reporting-PLMN / serving-node types
// (TS 29.002 §17.7.13)
// ============================================================================
//
// The SEQUENCE/CHOICE/ENUMERATED types referenced by the
// ProvideSubscriberLocation (opCode 83) PSL-Arg areaEventInfo,
// periodicLDRInfo and reportingPLMNList fields, and PSL-Res's
// targetServingNodeForHandover CHOICE.

// AreaType (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// Extensible enum. Aliased from go-asn1.
type AreaType = gsm_map.AreaType

const (
	AreaTypeCountryCode    AreaType = gsm_map.AreaTypeCountryCode
	AreaTypePlmnId         AreaType = gsm_map.AreaTypePlmnId
	AreaTypeLocationAreaId AreaType = gsm_map.AreaTypeLocationAreaId
	AreaTypeRoutingAreaId  AreaType = gsm_map.AreaTypeRoutingAreaId
	AreaTypeCellGlobalId   AreaType = gsm_map.AreaTypeCellGlobalId
	AreaTypeUtranCellId    AreaType = gsm_map.AreaTypeUtranCellId
)

// AreaIdentification (OCTET STRING SIZE 2..7) per 3GPP TS 29.002 V19.1.0 §17.7.13. Internal structure per the spec comment
// (MCC/MNC/LAC/CI etc., depending on AreaType).
type AreaIdentification = HexBytes

// Area (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
type Area struct {
	AreaType           AreaType           // [0] mandatory
	AreaIdentification AreaIdentification // [1] mandatory, 2..7 octets
}

// AreaList (SEQUENCE SIZE 1..10 OF Area) per 3GPP TS 29.002 V19.1.0 §17.7.13 (maxNumOfAreas).
type AreaList []Area

// AreaDefinition (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
type AreaDefinition struct {
	AreaList AreaList // [0] mandatory, 1..10 entries
}

// OccurrenceInfo (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// Extensible enum. Aliased from go-asn1.
type OccurrenceInfo = gsm_map.OccurrenceInfo

const (
	OccurrenceOneTimeEvent      OccurrenceInfo = gsm_map.OccurrenceInfoOneTimeEvent
	OccurrenceMultipleTimeEvent OccurrenceInfo = gsm_map.OccurrenceInfoMultipleTimeEvent
)

// IntervalTime (INTEGER 1..32767) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// Minimum interval time between area reports, in seconds. Aliased from
// go-asn1 to int64.
type IntervalTime = gsm_map.IntervalTime

// AreaEventInfo (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// beingInsideArea "is always treated as oneTimeEvent regardless of the
// possible value of occurrenceInfo" (3GPP TS 29.002 V19.1.0 §17.7.13):
// ParseProvideSubscriberLocationArg sets OccurrenceInfo to oneTimeEvent when
// beingInsideArea is the only area event; with enteringIntoArea or
// leavingFromArea, OccurrenceInfo is kept for those events.
type AreaEventInfo struct {
	AreaDefinition AreaDefinition  // [0] mandatory
	OccurrenceInfo *OccurrenceInfo // [1] optional
	IntervalTime   *IntervalTime   // [2] optional, 1..32767 seconds
}

// ReportingAmount (INTEGER 1..8639999) per 3GPP TS 29.002 V19.1.0 §17.7.13 (maxReportingAmount). Aliased from go-asn1
// to int64.
type ReportingAmount = gsm_map.ReportingAmount

// ReportingInterval (INTEGER 1..8639999) per 3GPP TS 29.002 V19.1.0 §17.7.13 (maxReportingInterval). Value is in seconds.
// Aliased from go-asn1 to int64.
type ReportingInterval = gsm_map.ReportingInterval

// PeriodicLDRInfo (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
//
// Per spec: ReportingInterval × ReportingAmount must not exceed
// 8639999 (99 days, 23 hours, 59 minutes, 59 seconds) for compatibility
// with OMA MLP and RLP. Marshal checks this product; Parse preserves both operands.
//
// Note: the ASN.1 definition includes an optional
// reportingOptionMilliseconds at tag [0] past the extensibility marker;
// not surfaced by this API. It is dropped on decode and emitted as
// absent on encode — callers requiring millisecond-resolution
// reporting intervals must add it at a higher layer.
type PeriodicLDRInfo struct {
	ReportingAmount   ReportingAmount   // mandatory, 1..8639999
	ReportingInterval ReportingInterval // mandatory, 1..8639999 seconds
}

// RANTechnology (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// Extensible enum. Aliased from go-asn1.
type RANTechnology = gsm_map.RANTechnology

const (
	RANTechnologyGsm  RANTechnology = gsm_map.RANTechnologyGsm
	RANTechnologyUmts RANTechnology = gsm_map.RANTechnologyUmts
)

// ReportingPLMN (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// PlmnId is a 3-octet PLMN-Id per TS 23.003.
type ReportingPLMN struct {
	PlmnId                     HexBytes       // [0] mandatory, 3 octets
	RanTechnology              *RANTechnology // [1] optional
	RanPeriodicLocationSupport bool           // [2] optional NULL; true when present, false when absent
}

// PLMNList (SEQUENCE SIZE 1..20 OF ReportingPLMN) per 3GPP TS 29.002 V19.1.0 §17.7.13 (maxNumOfReportingPLMN).
type PLMNList []ReportingPLMN

// ReportingPLMNList (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
type ReportingPLMNList struct {
	PlmnListPrioritized bool     // [0] optional NULL; true when present, false when absent
	PlmnList            PLMNList // [1] mandatory, 1..20 entries
}

// TerminationCause (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// Extensible enum. Aliased from go-asn1. The encoder accepts only the listed
// values; the decoder treats any other value as TerminationErrorundefined
// (3GPP TS 29.002 V19.1.0 §17.7.13).
type TerminationCause = gsm_map.TerminationCause

const (
	TerminationNormal                              TerminationCause = gsm_map.TerminationCauseNormal
	TerminationErrorundefined                      TerminationCause = gsm_map.TerminationCauseErrorundefined
	TerminationInternalTimeout                     TerminationCause = gsm_map.TerminationCauseInternalTimeout
	TerminationCongestion                          TerminationCause = gsm_map.TerminationCauseCongestion
	TerminationMtLrRestart                         TerminationCause = gsm_map.TerminationCauseMtLrRestart
	TerminationPrivacyViolation                    TerminationCause = gsm_map.TerminationCausePrivacyViolation
	TerminationShapeOfLocationEstimateNotSupported TerminationCause = gsm_map.TerminationCauseShapeOfLocationEstimateNotSupported
	TerminationSubscriberTermination               TerminationCause = gsm_map.TerminationCauseSubscriberTermination
	TerminationUETermination                       TerminationCause = gsm_map.TerminationCauseUETermination
	TerminationNetworkTermination                  TerminationCause = gsm_map.TerminationCauseNetworkTermination
)

// ServingNodeAddress (CHOICE) per TS 29.002 §17.7.13 (used
// in PSL-Res targetServingNodeForHandover field). Set exactly one of
// MscNumber, SgsnNumber, or MmeNumber.
//
// Following the existing CHOICE pattern (AdditionalNumber,
// CancelLocationIdentity), the selected alternative is inferred from
// which field is set: empty `MscNumber` digits, empty `SgsnNumber`
// digits, and nil/empty `MmeNumber` mean "absent". Set exactly one.
//
// MscNumber and SgsnNumber are ISDN-AddressString digits + Nature/Plan
// triples (consistent with the rest of the public API). MmeNumber is a
// DiameterIdentity (9..255 octets per 3GPP TS 29.002 V19.1.0 §17.7.8).
// It names an MME by FQDN (RFC 6733 §4.3.1), although the ASN.1 field
// is named `mme-Number [2] DiameterIdentity`.
type ServingNodeAddress struct {
	MscNumber        string // ISDN-AddressString digits; "" = alternative not selected
	MscNumberNature  uint8
	MscNumberPlan    uint8
	SgsnNumber       string // ISDN-AddressString digits; "" = alternative not selected
	SgsnNumberNature uint8
	SgsnNumberPlan   uint8
	MmeNumber        HexBytes // DiameterIdentity FQDN (RFC 6733 §4.3.1); nil/empty = alternative not selected
}

const (
	// PeriodicLDRInfo combined cap: ReportingInterval × ReportingAmount
	// must not exceed this value (99 days, 23 hours, 59 minutes, 59
	// seconds) per TS 29.002 V19.1.0 §17.7.13 PeriodicLDRInfo.
	PeriodicLDRProductMax int64 = 8639999
)

// ============================================================================
// ProvideSubscriberLocationArg — 3GPP TS 29.002 V19.1.0 §17.7.13
// ============================================================================
//
// Top-level PSL-Arg public type, opCode 83. Wires the PSL leaf,
// LCS-Client, and area-event/periodic/PLMN-list converters in one public
// struct. Marshal and Parse entry points are in marshal.go and parse.go.

// ProvideSubscriberLocationArg represents a ProvideSubscriberLocation
// request (opCode 83) per 3GPP TS 29.002 V19.1.0 §17.7.13.
//
// Mandatory fields: LocationType, MlcNumber (digits string + Nature/Plan
// triple), and at least one of IMSI or MSISDN; Marshal rejects missing identities.
//
// Optional fields follow the package-wide conventions:
//   - Optional string fields (e.g., MSISDN, IMSI, IMEI, HGmlcAddress):
//     "" = absent.
//   - Pointer fields: nil = absent.
//   - bool NULL flags: false = absent, true = present.
//
// Note: ExtensionContainer at tag [8] is opaque metadata not surfaced
// to callers (per the package convention; see APNConfiguration). It
// is dropped on decode and emitted as absent on encode — callers
// requiring opaque pass-through must add it at a higher layer.
type ProvideSubscriberLocationArg struct {
	// Mandatory.
	LocationType    LocationType
	MlcNumber       string // ISDN-AddressString digits
	MlcNumberNature uint8  // address nature indicator
	MlcNumberPlan   uint8  // numbering plan indicator

	// Optional.
	LcsClientID               *LCSClientID
	PrivacyOverride           bool     // [1] NULL flag
	IMSI                      string   // TBCD-decoded digits; "" = absent (6..15 digits, identity.ErrIMSILength; Parse also keeps five digits, an MCC and a two-digit MNC, which Marshal rejects)
	MSISDN                    string   // ISDN-AddressString digits; "" = absent
	MSISDNNature              uint8    // address nature indicator
	MSISDNPlan                uint8    // numbering plan indicator
	LMSI                      HexBytes // 4 octets opaque
	IMEI                      string   // TBCD-decoded digits; "" = absent (15 digits, or 16 with the SVN; Parse keeps a non-zero spare digit; Marshal rejects a non-zero spare digit, see identity.ErrIMEISpareDigitNotZero)
	LcsPriority               LCSPriority
	LcsQoS                    *LCSQoS
	SupportedGADShapes        *SupportedGADShapes
	LcsReferenceNumber        LCSReferenceNumber
	LcsServiceTypeID          *int64 // 0..127 per LCSServiceTypeID INTEGER
	LcsCodeword               *LCSCodeword
	LcsPrivacyCheck           *LCSPrivacyCheck
	AreaEventInfo             *AreaEventInfo
	HGmlcAddress              string // GSN-Address as IP string (built via gsn.Build); "" = absent
	MoLrShortCircuitIndicator bool   // [16] NULL flag
	PeriodicLDRInfo           *PeriodicLDRInfo
	ReportingPLMNList         *ReportingPLMNList
}

// ============================================================================
// ProvideSubscriberLocationRes — 3GPP TS 29.002 V19.1.0 §17.7.13
// ============================================================================

// ProvideSubscriberLocationRes represents a ProvideSubscriberLocation
// response (opCode 83) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// The caller sends AddLocationEstimate only if the request included
// SupportedGADShapes. If it did and an estimate's shape is not marked there
// as supported, the caller returns MapErrorFacilityNotSupported with
// ShapeOfLocationEstimateNotSupported instead of a result (3GPP TS 29.002
// V19.1.0 §17.7.13).
//
// LocationEstimate (Ext-GeographicalInformation, 1..20 octets) is mandatory.
// Parse applies §17.7.13: a valid LocationEstimate discards
// AddLocationEstimate, valid or not; with DeferredmtLrResponseIndicator the
// LocationEstimate is ignored and left empty; a one-octet one is discarded
// beside AddLocationEstimate and is invalid data without it. Invalid data
// returns ErrExtGeographicalInformationInvalidData,
// ErrAddGeographicalInformationInvalidData or ErrVelocityEstimateInvalidData.
// Beside DeferredmtLrResponseIndicator, Marshal sends LocationEstimate as
// given, or as one zero octet when empty, since the receiver ignores it.
// Otherwise it sends an empty LocationEstimate beside AddLocationEstimate as
// one octet holding AddLocationEstimate's type of shape (§7.6.11.11), which
// the receiver discards, and rejects a one-octet one without
// AddLocationEstimate (ErrLocationEstimateOneOctetWithoutAdd) or of another
// type of shape (ErrLocationEstimateShapeMismatch).
// Optional fields follow the package-wide conventions:
//   - Pointer fields: nil = absent.
//   - HexBytes / string fields: nil/empty = absent.
//   - bool NULL flags: false = absent, true = present.
//
// Note: ExtensionContainer at tag [1] is opaque metadata not surfaced
// to callers (per the package convention; see APNConfiguration). It
// is dropped on decode and emitted as absent on encode.
//
// CellIdOrSai is an optional CHOICE between CGI/SAI (7 octets) and LAI
// (5 octets); set at most one of CellGlobalId or LAI on encode (leaving
// both empty omits the field), matching the existing
// CSLocationInformation pattern.
type ProvideSubscriberLocationRes struct {
	// Mandatory.
	LocationEstimate ExtGeographicalInformation // 1..20 octets per TS 23.032

	// Optional.
	AgeOfLocationEstimate         *int                       // [0] AgeOfLocationInformation, minutes; 3GPP TS 29.002 V19.1.0 §17.7.8
	AddLocationEstimate           AddGeographicalInformation // [2] 1..91 octets; nil/empty = absent
	DeferredmtLrResponseIndicator bool                       // [3] NULL flag
	GeranPositioningData          PositioningDataInformation // [4] 2..10 octets; nil/empty = absent
	UtranPositioningData          UtranPositioningDataInfo   // [5] 3..11 octets; nil/empty = absent

	// CellIdOrSai CHOICE [6] (explicit, optional). Set at most one of
	// CellGlobalId or LAI; leaving both empty omits the field.
	CellGlobalId HexBytes // CGI or SAI fixed-length 7 octets
	LAI          HexBytes // LAI fixed-length 5 octets

	SaiPresent                     bool                           // [7] NULL flag
	AccuracyFulfilmentIndicator    *AccuracyFulfilmentIndicator   // [8] extensible enum
	VelocityEstimate               VelocityEstimate               // [9] 4..7 octets
	MoLrShortCircuitIndicator      bool                           // [10] NULL flag
	GeranGANSSpositioningData      GeranGANSSpositioningData      // [11] 2..10 octets
	UtranGANSSpositioningData      UtranGANSSpositioningData      // [12] 1..9 octets
	TargetServingNodeForHandover   *ServingNodeAddress            // [13] explicit CHOICE
	UtranAdditionalPositioningData UtranAdditionalPositioningData // [14] 1..8 octets
	UtranBaroPressureMeas          *UtranBaroPressureMeas         // [15] INTEGER 30000..115000
	UtranCivicAddress              UtranCivicAddress              // [16] CivicAddress per TS 25.413
}

// ============================================================================
// MAP ReturnError diagnostics (TS 29.002 §17.6 / §17.7.7)
// ============================================================================
//
// TCAP ReturnError carries an opcode (e.g. absentSubscriberSM, callBarred)
// plus a BER-encoded Parameter that holds operationally-important
// diagnostic detail (which network resource broke; why a subscriber is
// absent; etc.). The wrapper-level types below mirror the gsm_map.*Param
// counterparts while keeping diagnostic enums as named upstream types
// so callers can call String() for free, without dropping down to
// gsm_map.* directly.

// MapErrorCode is a MAP ReturnError local error code: the CODE local
// value of an ERROR in 3GPP TS 29.002 V19.1.0 §17.6.
type MapErrorCode = gsm_map.MAPErrorCode

// MAP local error codes per 3GPP TS 29.002 V19.1.0 §17.6.
//
// The USSD operations of 3GPP TS 29.002 V19.1.0 §17.6.4 return systemFailure, dataMissing,
// unexpectedDataValue, absentSubscriber, illegalSubscriber, illegalEquipment,
// callBarred, unknownAlphabet and ussd-Busy.
const (
	MapErrorUnknownSubscriber             MapErrorCode = gsm_map.UnknownSubscriber
	MapErrorAbsentSubscriberSM            MapErrorCode = gsm_map.AbsentSubscriberSM
	MapErrorRoamingNotAllowed             MapErrorCode = gsm_map.RoamingNotAllowed
	MapErrorIllegalSubscriber             MapErrorCode = gsm_map.IllegalSubscriber
	MapErrorTeleserviceNotProvisioned     MapErrorCode = gsm_map.TeleserviceNotProvisioned
	MapErrorIllegalEquipment              MapErrorCode = gsm_map.IllegalEquipment
	MapErrorCallBarred                    MapErrorCode = gsm_map.CallBarred
	MapErrorFacilityNotSupported          MapErrorCode = gsm_map.FacilityNotSupported
	MapErrorAbsentSubscriber              MapErrorCode = gsm_map.AbsentSubscriber
	MapErrorSMDeliveryFailure             MapErrorCode = gsm_map.SmDeliveryFailure
	MapErrorSystemFailure                 MapErrorCode = gsm_map.SystemFailure
	MapErrorDataMissing                   MapErrorCode = gsm_map.DataMissing
	MapErrorUnexpectedDataValue           MapErrorCode = gsm_map.UnexpectedDataValue
	MapErrorUnauthorizedRequestingNetwork MapErrorCode = gsm_map.UnauthorizedRequestingNetwork
	MapErrorUnknownAlphabet               MapErrorCode = gsm_map.UnknownAlphabet
	MapErrorUSSDBusy                      MapErrorCode = gsm_map.UssdBusy
)

// SMEnumeratedDeliveryFailureCause is the mandatory cause in
// SM-DeliveryFailureCause (3GPP TS 29.002 V19.1.0 §17.7.7).
type SMEnumeratedDeliveryFailureCause = gsm_map.SMEnumeratedDeliveryFailureCause

const (
	SMEnumeratedDeliveryFailureCauseMemoryCapacityExceeded    SMEnumeratedDeliveryFailureCause = gsm_map.SMEnumeratedDeliveryFailureCauseMemoryCapacityExceeded
	SMEnumeratedDeliveryFailureCauseEquipmentProtocolError    SMEnumeratedDeliveryFailureCause = gsm_map.SMEnumeratedDeliveryFailureCauseEquipmentProtocolError
	SMEnumeratedDeliveryFailureCauseEquipmentNotSMEquipped    SMEnumeratedDeliveryFailureCause = gsm_map.SMEnumeratedDeliveryFailureCauseEquipmentNotSMEquipped
	SMEnumeratedDeliveryFailureCauseUnknownServiceCentre      SMEnumeratedDeliveryFailureCause = gsm_map.SMEnumeratedDeliveryFailureCauseUnknownServiceCentre
	SMEnumeratedDeliveryFailureCauseScCongestion              SMEnumeratedDeliveryFailureCause = gsm_map.SMEnumeratedDeliveryFailureCauseScCongestion
	SMEnumeratedDeliveryFailureCauseInvalidSMEAddress         SMEnumeratedDeliveryFailureCause = gsm_map.SMEnumeratedDeliveryFailureCauseInvalidSMEAddress
	SMEnumeratedDeliveryFailureCauseSubscriberNotSCSubscriber SMEnumeratedDeliveryFailureCause = gsm_map.SMEnumeratedDeliveryFailureCauseSubscriberNotSCSubscriber
)

// SMDeliveryFailureCause carries the parameter of sm-DeliveryFailure
// (3GPP TS 29.002 V19.1.0 §§17.6.6, 17.7.7). An empty DiagnosticInfo omits
// SignalInfo. A present value contains 1 to 200 octets (§17.7.8).
type SMDeliveryFailureCause struct {
	Cause          SMEnumeratedDeliveryFailureCause
	DiagnosticInfo HexBytes
}

// AbsentSubscriberDiagnosticSM is the wrapper-level named type for
// the AbsentSubscriberDiagnosticSM diagnostic carried by SRI-SM and
// MT-ForwardSM error responses (errorCode 6) and by some PSI/UDS
// fields. The ASN.1 type is `INTEGER (0..255)` per TS 29.002
// §17.7.7, with the named values defined out-of-spec in
// 3GPP TS 23.040 §3.3.2 (SMS-side diagnostic information). Upstream
// go-asn1 surfaces the type as a bare `int64` alias because the ASN.1
// declaration is not an ENUMERATED; this wrapper promotes it to a
// named type with the TS 23.040 constants and a String() method to
// match the ergonomics of the other diagnostic enums in this package
// (CallBarringCause, RoamingNotAllowedCause, NetworkResource, etc.).
type AbsentSubscriberDiagnosticSM int64

// AbsentSubscriberDiagnosticSM* values per 3GPP TS 23.040 V20.0.0 §3.3.2,
// Table 1a.
// Codes outside this set are valid wire values (the spec range
// is 0..255); String() returns "unknown" for unrecognized codes
// without rejecting them.
const (
	AbsentSubscriberDiagnosticNoPagingResponseViaTheMSC        AbsentSubscriberDiagnosticSM = 0
	AbsentSubscriberDiagnosticImsiDetached                     AbsentSubscriberDiagnosticSM = 1
	AbsentSubscriberDiagnosticRoamingRestriction               AbsentSubscriberDiagnosticSM = 2
	AbsentSubscriberDiagnosticDeregisteredInTheHLRForNonGPRS   AbsentSubscriberDiagnosticSM = 3
	AbsentSubscriberDiagnosticMsPurgedForNonGPRS               AbsentSubscriberDiagnosticSM = 4
	AbsentSubscriberDiagnosticNoPagingResponseViaTheSGSN       AbsentSubscriberDiagnosticSM = 5
	AbsentSubscriberDiagnosticGPRSDetached                     AbsentSubscriberDiagnosticSM = 6
	AbsentSubscriberDiagnosticDeregisteredInTheHLRForGPRS      AbsentSubscriberDiagnosticSM = 7
	AbsentSubscriberDiagnosticMsPurgedForGPRS                  AbsentSubscriberDiagnosticSM = 8
	AbsentSubscriberDiagnosticUnidentifiedSubscriberViaTheMSC  AbsentSubscriberDiagnosticSM = 9
	AbsentSubscriberDiagnosticUnidentifiedSubscriberViaTheSGSN AbsentSubscriberDiagnosticSM = 10
	AbsentSubscriberDiagnosticDeregisteredInTheHSSHLRForIMS    AbsentSubscriberDiagnosticSM = 11
	AbsentSubscriberDiagnosticNoResponseViaTheIPSMGW           AbsentSubscriberDiagnosticSM = 12
	AbsentSubscriberDiagnosticMsTemporarilyUnavailable         AbsentSubscriberDiagnosticSM = 13
)

// String returns the spec value name for known diagnostic codes per
// TS 23.040 §3.3.2, or "unknown" for unrecognized values. Wire values
// outside the named set are not rejected — callers should treat
// "unknown" as an unmodelled value rather than a decode error.
func (v AbsentSubscriberDiagnosticSM) String() string {
	switch v {
	case AbsentSubscriberDiagnosticNoPagingResponseViaTheMSC:
		return "noPagingResponseViaTheMSC"
	case AbsentSubscriberDiagnosticImsiDetached:
		return "imsiDetached"
	case AbsentSubscriberDiagnosticRoamingRestriction:
		return "roamingRestriction"
	case AbsentSubscriberDiagnosticDeregisteredInTheHLRForNonGPRS:
		return "deregisteredInTheHLR-ForNonGPRS"
	case AbsentSubscriberDiagnosticMsPurgedForNonGPRS:
		return "msPurged-ForNonGPRS"
	case AbsentSubscriberDiagnosticNoPagingResponseViaTheSGSN:
		return "noPagingResponseViaTheSGSN"
	case AbsentSubscriberDiagnosticGPRSDetached:
		return "gprsDetached"
	case AbsentSubscriberDiagnosticDeregisteredInTheHLRForGPRS:
		return "deregisteredInTheHLR-ForGPRS"
	case AbsentSubscriberDiagnosticMsPurgedForGPRS:
		return "msPurged-ForGPRS"
	case AbsentSubscriberDiagnosticUnidentifiedSubscriberViaTheMSC:
		return "unidentifiedSubscriberViaTheMSC"
	case AbsentSubscriberDiagnosticUnidentifiedSubscriberViaTheSGSN:
		return "unidentifiedSubscriberViaTheSGSN"
	case AbsentSubscriberDiagnosticDeregisteredInTheHSSHLRForIMS:
		return "deregisteredInTheHSS-HLR-ForIMS"
	case AbsentSubscriberDiagnosticNoResponseViaTheIPSMGW:
		return "noResponseViaTheIP-SM-GW"
	case AbsentSubscriberDiagnosticMsTemporarilyUnavailable:
		return "msTemporarilyUnavailable"
	default:
		return "unknown"
	}
}

// AbsentSubscriberSMParam (SEQUENCE) per TS 29.002 §17.7.7.
// Returned with errorCode 6 (absentSubscriberSM) by SRI-SM and
// MT-ForwardSM. The diagnostic fields explain why the subscriber is
// absent (phone off, out of coverage, purged from HLR, etc.) and
// drive different remediation paths on the caller side.
//
// AbsentSubscriberDiagnosticSM is the wrapper-level named type
// declared above (with String() per TS 23.040 §3.3.2) — distinct from
// the bare int64 alias on the upstream gsm_map.AbsentSubscriberDiagnosticSM
// type. Conversion happens in convertWireToAbsentSubscriberSMParam.
// 3GPP TS 29.002 V19.1.0 §17.7.7: "when sent from HLR to IP-SM-GW, IMSI
// shall be present if UNRI is not set to indicate that the absent condition
// is met for CS and PS but not for IMS". The caller enforces this rule.
// The caller interprets the diagnostics per the same clause: "if received,
// additionalAbsentSubscriberDiagnosticSM is for GPRS and absentSubscriberDiagnosticSM
// is for non-GPRS". Without the additional diagnostic, the primary can be for either.
type AbsentSubscriberSMParam struct {
	AbsentSubscriberDiagnosticSM           *AbsentSubscriberDiagnosticSM // untagged
	AdditionalAbsentSubscriberDiagnosticSM *AbsentSubscriberDiagnosticSM // [0]
	IMSI                                   string                        // [1] TBCD-decoded digits; "" = absent
	RequestedRetransmissionTime            HexBytes                      // [2] Time: four octets of NTP seconds since 1900-01-01 UTC; 2036 era wrap (RFC 6733 §4.3.1; TS 29.002 §17.7.8); nil = absent
	UserIdentifierAlert                    string                        // [3] TBCD-decoded digits; "" = absent
}

// UnknownSubscriberDiagnostic is extensible (3GPP TS 29.002 V19.1.0 §17.7.7).
type UnknownSubscriberDiagnostic = gsm_map.UnknownSubscriberDiagnostic

const (
	UnknownSubscriberDiagnosticImsiUnknown                UnknownSubscriberDiagnostic = gsm_map.UnknownSubscriberDiagnosticImsiUnknown
	UnknownSubscriberDiagnosticGprsEpsSubscriptionUnknown UnknownSubscriberDiagnostic = gsm_map.UnknownSubscriberDiagnosticGprsEpsSubscriptionUnknown
	UnknownSubscriberDiagnosticNpdbMismatch               UnknownSubscriberDiagnostic = gsm_map.UnknownSubscriberDiagnosticNpdbMismatch
)

// UnknownSubscriberParam (SEQUENCE) per TS 29.002 §17.7.7.
// Returned with errorCode 1 (unknownSubscriber). The diagnostic
// distinguishes "we never had this MSISDN" from "this MSISDN is not
// provisioned for the queried service".
// The caller observes 3GPP TS 29.002 V19.1.0 §17.6.6: "UnknownSubscriberParam
// must not be used in version <3".
type UnknownSubscriberParam struct {
	UnknownSubscriberDiagnostic *UnknownSubscriberDiagnostic
}

// CallBarringCause is non-extensible (3GPP TS 29.002 V19.1.0 §17.7.7).
type CallBarringCause = gsm_map.CallBarringCause

const (
	CallBarringCauseBarringServiceActive CallBarringCause = gsm_map.CallBarringCauseBarringServiceActive
	CallBarringCauseOperatorBarring      CallBarringCause = gsm_map.CallBarringCauseOperatorBarring
)

// CallBarredParam (CHOICE) per TS 29.002 §17.7.7.
// Returned with errorCode 13 (callBarred). The CHOICE is between a
// bare CallBarringCause and the extensible variant. Decode populates
// exactly one of CallBarringCause or ExtensibleCallBarredParam.
// The application context selects the alternative (3GPP TS 29.002 V19.1.0
// §17.1.4): "Operations used in a v2-application-context must consider only
// the first alternative while operations used in a vn-application-context
// (n>2) must consider only the second alternative." The caller applies it.
type CallBarredParam struct {
	CallBarringCause          *CallBarringCause          // bare alternative
	ExtensibleCallBarredParam *ExtensibleCallBarredParam // extensible alternative
}

// ExtensibleCallBarredParam (SEQUENCE) — extensible variant of the
// callBarred CHOICE.
type ExtensibleCallBarredParam struct {
	CallBarringCause              *CallBarringCause // untagged
	UnauthorisedMessageOriginator bool              // [1] NULL flag
	AnonymousCallRejection        bool              // [2] NULL flag
}

// NetworkResource is non-extensible (3GPP TS 29.002 V19.1.0 §17.7.8).
type NetworkResource = gsm_map.NetworkResource

const (
	NetworkResourcePlmn           NetworkResource = gsm_map.NetworkResourcePlmn
	NetworkResourceHlr            NetworkResource = gsm_map.NetworkResourceHlr
	NetworkResourceVlr            NetworkResource = gsm_map.NetworkResourceVlr
	NetworkResourcePvlr           NetworkResource = gsm_map.NetworkResourcePvlr
	NetworkResourceControllingMSC NetworkResource = gsm_map.NetworkResourceControllingMSC
	NetworkResourceVmsc           NetworkResource = gsm_map.NetworkResourceVmsc
	NetworkResourceEir            NetworkResource = gsm_map.NetworkResourceEir
	NetworkResourceRss            NetworkResource = gsm_map.NetworkResourceRss
)

// SystemFailureParam (CHOICE) per TS 29.002 §17.7.7.
// Returned with errorCode 34 (systemFailure). Identifies which network
// node broke — critical for incident triage. The CHOICE is between a
// bare NetworkResource and the extensible variant. Decode populates
// exactly one of NetworkResource or ExtensibleSystemFailureParam.
// NetworkResource is not extensible: Parse rejects a value other than plmn(0)
// to rss(7) in either alternative with the codec's *ber.ValidationError.
// The application context selects the alternative (3GPP TS 29.002 V19.1.0
// §17.1.4): "Operations used in a v2-application-context must consider only
// the first alternative while operations used in a vn-application-context
// (n>2) must consider only the second alternative." The caller applies it.
type SystemFailureParam struct {
	NetworkResource              *NetworkResource              // bare alternative
	ExtensibleSystemFailureParam *ExtensibleSystemFailureParam // extensible alternative
}

// AdditionalNetworkResource is extensible (3GPP TS 29.002 V19.1.0 §17.7.8).
type AdditionalNetworkResource = gsm_map.AdditionalNetworkResource

const (
	AdditionalNetworkResourceSgsn   AdditionalNetworkResource = gsm_map.AdditionalNetworkResourceSgsn
	AdditionalNetworkResourceGgsn   AdditionalNetworkResource = gsm_map.AdditionalNetworkResourceGgsn
	AdditionalNetworkResourceGmlc   AdditionalNetworkResource = gsm_map.AdditionalNetworkResourceGmlc
	AdditionalNetworkResourceGsmSCF AdditionalNetworkResource = gsm_map.AdditionalNetworkResourceGsmSCF
	AdditionalNetworkResourceNplr   AdditionalNetworkResource = gsm_map.AdditionalNetworkResourceNplr
	AdditionalNetworkResourceAuc    AdditionalNetworkResource = gsm_map.AdditionalNetworkResourceAuc
	AdditionalNetworkResourceUe     AdditionalNetworkResource = gsm_map.AdditionalNetworkResourceUe
	AdditionalNetworkResourceMme    AdditionalNetworkResource = gsm_map.AdditionalNetworkResourceMme
)

// FailureCauseParam is extensible (3GPP TS 29.002 V19.1.0 §17.7.7).
type FailureCauseParam = gsm_map.FailureCauseParam

const (
	FailureCauseParamLimitReachedOnNumberOfConcurrentLocationRequests FailureCauseParam = gsm_map.FailureCauseParamLimitReachedOnNumberOfConcurrentLocationRequests
)

// ExtensibleSystemFailureParam (SEQUENCE) — extensible variant of the
// systemFailure CHOICE.
type ExtensibleSystemFailureParam struct {
	NetworkResource           *NetworkResource           // untagged
	AdditionalNetworkResource *AdditionalNetworkResource // [0]
	FailureCauseParam         *FailureCauseParam         // [1]
}

// RoamingNotAllowedCause is non-extensible (3GPP TS 29.002 V19.1.0 §17.7.7).
type RoamingNotAllowedCause = gsm_map.RoamingNotAllowedCause

const (
	RoamingNotAllowedCausePlmnRoamingNotAllowed     RoamingNotAllowedCause = gsm_map.RoamingNotAllowedCausePlmnRoamingNotAllowed
	RoamingNotAllowedCauseOperatorDeterminedBarring RoamingNotAllowedCause = gsm_map.RoamingNotAllowedCauseOperatorDeterminedBarring
)

// AdditionalRoamingNotAllowedCause is extensible (3GPP TS 29.002 V19.1.0 §17.7.7).
type AdditionalRoamingNotAllowedCause = gsm_map.AdditionalRoamingNotAllowedCause

const (
	AdditionalRoamingNotAllowedCauseSupportedRATTypesNotAllowed AdditionalRoamingNotAllowedCause = gsm_map.AdditionalRoamingNotAllowedCauseSupportedRATTypesNotAllowed
)

// RoamingNotAllowedParam (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.7.
// Both causes are returned as received. An application acting as MSC/VLR or
// SGSN must ignore the base cause when the additional cause is present:
// "if the additionalRoamingNotallowedCause is received by the MSC/VLR or SGSN
// then the roamingNotAllowedCause shall be discarded" (§17.7.7).
// Other receivers keep both causes. Only UpdateLocation and UpdateGprsLocation
// return roamingNotAllowed (§17.6.1); they are sent by the VLR and SGSN, or by
// an IWF in their place (§8.1.2.1, §8.1.7.1).
type RoamingNotAllowedParam struct {
	// RoamingNotAllowedCause is mandatory and returned as received.
	// MSC/VLR and SGSN applications ignore it when the additional cause is present.
	RoamingNotAllowedCause RoamingNotAllowedCause // untagged
	// AdditionalRoamingNotAllowedCause is returned as received; nil if absent.
	AdditionalRoamingNotAllowedCause *AdditionalRoamingNotAllowedCause // [0]
}

// UnauthorizedRequestingNetworkParam (SEQUENCE) per TS 29.002
// §17.7.7. Returned with errorCode 52
// (unauthorizedRequestingNetwork). Carries only ExtensionContainer
// in the spec; the public type is empty. Marshal encodes an empty SEQUENCE.
type UnauthorizedRequestingNetworkParam struct{}

// FacilityNotSupParam (SEQUENCE) per TS 29.002 §17.7.7.
// Returned with errorCode 21 (facilityNotSupported). Optional
// indicators identify which sub-facility is unsupported.
// The caller observes 3GPP TS 29.002 V19.1.0 §17.6.6: "FacilityNotSupParam
// must not be used in version <3".
type FacilityNotSupParam struct {
	ShapeOfLocationEstimateNotSupported          bool // [0] NULL flag
	NeededLcsCapabilityNotSupportedInServingNode bool // [1] NULL flag
}

// TeleservNotProvParam (SEQUENCE) per TS 29.002 §17.7.7.
// Returned with errorCode 11 (teleserviceNotProvisioned). Carries
// only ExtensionContainer in the spec; the public type is empty.
// The caller observes 3GPP TS 29.002 V19.1.0 §17.6.6: "TeleservNotProvParam
// must not be used in version <3".
type TeleservNotProvParam struct{}

// DataMissingParam (SEQUENCE) per TS 29.002 §17.7.7.
// Returned with errorCode 35 (dataMissing). Carries only
// ExtensionContainer in the spec; the public type is empty.
// The caller observes 3GPP TS 29.002 V19.1.0 §17.6.6: "DataMissingParam
// must not be used in version <3".
type DataMissingParam struct{}

// AbsentSubscriberReason is extensible (3GPP TS 29.002 V19.1.0 §17.7.7).
type AbsentSubscriberReason = gsm_map.AbsentSubscriberReason

const (
	AbsentSubscriberReasonImsiDetach     AbsentSubscriberReason = gsm_map.AbsentSubscriberReasonImsiDetach
	AbsentSubscriberReasonRestrictedArea AbsentSubscriberReason = gsm_map.AbsentSubscriberReasonRestrictedArea
	AbsentSubscriberReasonNoPageResponse AbsentSubscriberReason = gsm_map.AbsentSubscriberReasonNoPageResponse
	AbsentSubscriberReasonPurgedMS       AbsentSubscriberReason = gsm_map.AbsentSubscriberReasonPurgedMS
	AbsentSubscriberReasonMtRoamingRetry AbsentSubscriberReason = gsm_map.AbsentSubscriberReasonMtRoamingRetry
	AbsentSubscriberReasonBusySubscriber AbsentSubscriberReason = gsm_map.AbsentSubscriberReasonBusySubscriber
)

// AbsentSubscriberParam (SEQUENCE) per TS 29.002 §17.7.7.
// Returned with errorCode 27 (absentSubscriber) by SRI and PSI on the
// GSM CS side. Distinct from AbsentSubscriberSMParam (errorCode 6),
// which is the SMS-side variant. The optional AbsentSubscriberReason
// distinguishes imsiDetach / pageReceiveFailure / etc.
// A caller forwarding a ProvideRoamingNumber response into a SendRoutingInfo
// response maps purgedMS (3) to imsiDetach (0)
// (3GPP TS 29.002 V19.1.0 §17.7.7).
// The caller observes 3GPP TS 29.002 V19.1.0 §17.6.6: "AbsentSubscriberParam
// must not be used in version <3".
type AbsentSubscriberParam struct {
	AbsentSubscriberReason *AbsentSubscriberReason // [0]
}

// IllegalSubscriberParam (SEQUENCE) per TS 29.002 §17.7.7. Returned with
// errorCode 9 (illegalSubscriber), e.g. by unstructuredSS-Request and
// unstructuredSS-Notify when the MS failed authentication (§11.10.3).
// Carries only ExtensionContainer in the spec; the public type is empty.
// The caller observes 3GPP TS 29.002 V19.1.0 §17.6.6: "IllegalSubscriberParam
// must not be used in version <3".
type IllegalSubscriberParam struct{}

// IllegalEquipmentParam (SEQUENCE) per TS 29.002 §17.7.7. Returned with
// errorCode 12 (illegalEquipment). Carries only ExtensionContainer in the
// spec; the public type is empty.
// The caller observes 3GPP TS 29.002 V19.1.0 §17.6.6: "IllegalEquipmentParam
// must not be used in version <3".
type IllegalEquipmentParam struct{}

// UnexpectedDataParam (SEQUENCE) per TS 29.002 §17.7.7. Returned with
// errorCode 36 (unexpectedDataValue), e.g. by the USSD operations when the
// responder cannot deal with the contents of the USSD string (§11.9.3).
// The caller enforces this operation rule (3GPP TS 29.002 V19.1.0 §17.7.7):
// "the unexpectedSubscriber indication in the unexpectedDataValue error shall
// not be used for operations that allow the unidentifiedSubscriber error".
// The caller observes 3GPP TS 29.002 V19.1.0 §17.6.6: "UnexpectedDataParam
// must not be used in version <3".
type UnexpectedDataParam struct {
	// UnexpectedSubscriber is the unexpectedSubscriber [0] NULL indication.
	UnexpectedSubscriber bool
}

// ============================================================================
// SubscriberLocationReport foundation types (TS 29.002 §17.7.13)
// ============================================================================
//
// The types of SubscriberLocationReport (opCode 86) that
// ProvideSubscriberLocation (opCode 83) does not already define: LCSEvent,
// SequenceNumber, LCSLocationInfo, Deferredmt-lrData. The shared LCS
// positioning/area/PLMN types are those of ProvideSubscriberLocation.

// LCSEvent (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// Extensible enum. Aliased from go-asn1. Marshal sends only the listed
// values. 3GPP TS 29.002 V19.1.0 §17.7.13: "a SubscriberLocationReport-Arg
// containing an unrecognized LCS-Event shall be rejected by a receiver with
// a return error cause of unexpected data value", so Parse rejects it with
// ErrLCSEventUnrecognized.
type LCSEvent = gsm_map.LCSEvent

const (
	LCSEventEmergencyCallOrigination   LCSEvent = gsm_map.LCSEventEmergencyCallOrigination
	LCSEventEmergencyCallRelease       LCSEvent = gsm_map.LCSEventEmergencyCallRelease
	LCSEventMoLr                       LCSEvent = gsm_map.LCSEventMoLr
	LCSEventDeferredmtLrResponse       LCSEvent = gsm_map.LCSEventDeferredmtLrResponse
	LCSEventDeferredmoLrTTTPInitiation LCSEvent = gsm_map.LCSEventDeferredmoLrTTTPInitiation
	LCSEventEmergencyCallHandover      LCSEvent = gsm_map.LCSEventEmergencyCallHandover
)

// SequenceNumber (INTEGER 1..maxReportingAmount=8639999) per TS 29.002
// §17.7.13. Identifies a periodic LDR report within a
// reporting sequence. Aliased from go-asn1 to int64.
type SequenceNumber = gsm_map.SequenceNumber

// LCSLocationInfo (SEQUENCE) per TS 29.002 §17.7.13.
// Identifies the network node that produced the location report.
// NetworkNodeNumber is an ISDN-AddressString (MSC, SGSN, or the dummy
// value "0") surfaced as digits + Nature/Plan triple consistent with
// the rest of the public API. Marshal excludes GprsNodeIndicator with dummy 0;
// callers confirm that other indicated numbers belong to an SGSN.
// The DiameterIdentity fields (MmeName,
// AaaServerName, SgsnName, SgsnRealm) are 9..255 octets per 3GPP TS
// 29.002 V19.1.0 §17.7.8. Node names are FQDNs; SgsnRealm is a realm
// (RFC 6733 §4.3.1).
type LCSLocationInfo struct {
	NetworkNodeNumber       string // mandatory ISDN-AddressString digits
	NetworkNodeNumberNature uint8  // address nature indicator
	NetworkNodeNumberPlan   uint8  // numbering plan indicator

	LMSI                        HexBytes                    // [0] optional, 4 octets
	GprsNodeIndicator           bool                        // [2] optional NULL; set when NetworkNodeNumber is an SGSN number
	AdditionalNumber            *AdditionalNumber           // [3] optional
	SupportedLCSCapabilitySets  *SupportedLCSCapabilitySets // [4] optional
	AdditionalLCSCapabilitySets *SupportedLCSCapabilitySets // [5] optional
	MmeName                     HexBytes                    // [6] optional DiameterIdentity FQDN (RFC 6733 §4.3.1)
	AaaServerName               HexBytes                    // [8] optional DiameterIdentity FQDN (RFC 6733 §4.3.1)
	SgsnName                    HexBytes                    // [9] optional DiameterIdentity FQDN (RFC 6733 §4.3.1)
	SgsnRealm                   HexBytes                    // [10] optional DiameterIdentity FQDN or realm (RFC 6733 §4.3.1)
	// ExtensionContainer at [1] is opaque metadata not surfaced (per
	// the package convention; see APNConfiguration). It is dropped on
	// decode and emitted as absent on encode.
}

// DeferredmtLrData (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.13.
// Present in SLR-Arg only when LcsEvent indicates a
// deferredmt-lrResponse. LcsLocationInfo may be present only if
// TerminationCause indicates mt-lrRestart; Marshal checks both conditions.
type DeferredmtLrData struct {
	DeferredLocationEventType DeferredLocationEventType // mandatory
	TerminationCause          *TerminationCause         // [0] optional
	LcsLocationInfo           *LCSLocationInfo          // [1] optional
}

// ============================================================================
// SubscriberLocationReportArg — 3GPP TS 29.002 V19.1.0 §17.7.13
// ============================================================================

// SubscriberLocationReportArg represents a SubscriberLocationReport
// request (opCode 86) per 3GPP TS 29.002 V19.1.0 §17.7.13. Sent
// from the MSC/SGSN/MME (or GMLC) to report a computed location.
// For deferredmt-lrResponse, if the saved ProvideSubscriberLocation request
// included SupportedGADShapes and an estimate's shape was not supported,
// the caller omits LocationEstimate and AddLocationEstimate and sets
// DeferredmtLrData.TerminationCause to
// TerminationShapeOfLocationEstimateNotSupported
// (3GPP TS 29.002 V19.1.0 §17.7.13).
//
// Mandatory fields: LcsEvent, LcsClientID, LcsLocationInfo, and at least one
// of MSISDN or IMSI. Marshal requires DeferredmtLrData and LcsReferenceNumber
// for a deferredmt-lrResponse and excludes DeferredmtLrData for other events.
//
// Optional fields follow the package-wide conventions:
//   - String fields (MSISDN, IMSI, IMEI, NaESRD, NaESRK, HGmlcAddress):
//     "" = absent.
//   - Pointer fields: nil = absent.
//   - HexBytes fields: nil/empty = absent.
//   - bool NULL flags: false = absent, true = present.
//
// CellIdOrSai is an optional CHOICE between CGI/SAI (7 octets) and LAI
// (5 octets); set at most one of CellGlobalId or LAI on encode (leaving
// both empty omits the field), matching the PSL-Res pattern.
// SlrArgExtensionContainer (tag [7]) is opaque metadata not surfaced;
// dropped on decode, emitted as absent on encode.
// Parse applies §17.7.13: a valid LocationEstimate discards
// AddLocationEstimate, valid or not; a one-octet LocationEstimate is
// discarded beside AddLocationEstimate and is invalid data without it.
// Invalid data returns the matching Err*InvalidData sentinel. Marshal sends an
// empty LocationEstimate beside AddLocationEstimate as one octet holding its
// type of shape (§§7.6.11.11, 13A.3.3), and rejects a one-octet
// LocationEstimate without AddLocationEstimate
// (ErrLocationEstimateOneOctetWithoutAdd) or of another type of shape
// (ErrLocationEstimateShapeMismatch).
type SubscriberLocationReportArg struct {
	// Mandatory.
	LcsEvent        LCSEvent
	LcsClientID     LCSClientID
	LcsLocationInfo LCSLocationInfo

	// Optional subscriber identity.
	MSISDN       string // [0] ISDN-AddressString digits; "" = absent
	MSISDNNature uint8
	MSISDNPlan   uint8
	IMSI         string // [1] TBCD-decoded digits; "" = absent (6..15 digits, identity.ErrIMSILength; Parse also keeps five digits, an MCC and a two-digit MNC, which Marshal rejects)
	IMEI         string // [2] TBCD-decoded digits; "" = absent (15 digits, or 16 with the SVN; Parse keeps a non-zero spare digit; Marshal rejects a non-zero spare digit, see identity.ErrIMEISpareDigitNotZero)

	// Optional emergency-services routing identifiers (ISDN-AddressString).
	NaESRD       string // [3] North-American Emergency Service Routing Digits; "" = absent
	NaESRDNature uint8
	NaESRDPlan   uint8
	NaESRK       string // [4] North-American Emergency Service Routing Key; "" = absent
	NaESRKNature uint8
	NaESRKPlan   uint8

	// Optional location data.
	LocationEstimate      ExtGeographicalInformation // [5] 1..20 octets
	AgeOfLocationEstimate *int                       // [6] AgeOfLocationInformation, minutes; 3GPP TS 29.002 V19.1.0 §17.7.8
	AddLocationEstimate   AddGeographicalInformation // [8] 1..91 octets
	DeferredmtLrData      *DeferredmtLrData          // [9]
	LcsReferenceNumber    LCSReferenceNumber         // [10] 1 octet
	GeranPositioningData  PositioningDataInformation // [11] 2..10 octets
	UtranPositioningData  UtranPositioningDataInfo   // [12] 3..11 octets

	// CellIdOrSai CHOICE [13] (explicit, optional). Set at most one of
	// CellGlobalId or LAI; leaving both empty omits the field.
	CellGlobalId HexBytes // CGI or SAI fixed-length 7 octets
	LAI          HexBytes // LAI fixed-length 5 octets

	HGmlcAddress     string // [14] GSN-Address as IP string (built via gsn.Build); "" = absent
	LcsServiceTypeID *int64 // [15] 0..127

	SaiPresent                     bool                           // [17] NULL flag
	PseudonymIndicator             bool                           // [18] NULL flag
	AccuracyFulfilmentIndicator    *AccuracyFulfilmentIndicator   // [19] extensible enum
	VelocityEstimate               VelocityEstimate               // [20] 4..7 octets
	SequenceNumber                 *SequenceNumber                // [21] 1..8639999
	PeriodicLDRInfo                *PeriodicLDRInfo               // [22]
	MoLrShortCircuitIndicator      bool                           // [23] NULL flag
	GeranGANSSpositioningData      GeranGANSSpositioningData      // [24] 2..10 octets
	UtranGANSSpositioningData      UtranGANSSpositioningData      // [25] 1..9 octets
	TargetServingNodeForHandover   *ServingNodeAddress            // [26] explicit CHOICE
	UtranAdditionalPositioningData UtranAdditionalPositioningData // [27] 1..8 octets
	UtranBaroPressureMeas          *UtranBaroPressureMeas         // [28] INTEGER 30000..115000
	UtranCivicAddress              UtranCivicAddress              // [29] CivicAddress per TS 25.413
}

// ============================================================================
// SubscriberLocationReportRes — 3GPP TS 29.002 V19.1.0 §17.7.13
// ============================================================================

// SubscriberLocationReportRes represents a SubscriberLocationReport
// response (opCode 86) per 3GPP TS 29.002 V19.1.0 §17.7.13. Sent by
// the GMLC back to the reporting node to acknowledge the report and,
// for emergency calls, return the routing identifiers it assigned.
//
// Every field is optional; an empty response (all fields absent) is a
// valid acknowledgement. NaESRK and NaESRD are mutually exclusive, and
// "receipt of both na-ESRK and na-ESRD shall be treated the same as a return
// error" (§17.7.13): Parse returns ErrSLRResRoutingIdentifiersReturnError,
// and the caller handles the response as it would a return error.
//
// Fields follow the package-wide conventions:
//   - String fields (NaESRK, NaESRD, HGmlcAddress): "" = absent.
//   - HexBytes fields (LcsReferenceNumber): nil/empty = absent.
//   - Pointer fields (ReportingPLMNList): nil = absent.
//   - bool NULL flag (MoLrShortCircuitIndicator): false = absent.
//
// ExtensionContainer is opaque metadata not surfaced; dropped on decode,
// emitted as absent on encode.
type SubscriberLocationReportRes struct {
	NaESRK       string // [0] North-American Emergency Service Routing Key; "" = absent
	NaESRKNature uint8
	NaESRKPlan   uint8
	NaESRD       string // [1] North-American Emergency Service Routing Digits; "" = absent
	NaESRDNature uint8
	NaESRDPlan   uint8

	HGmlcAddress              string             // [2] GSN-Address as IP string (built via gsn.Build); "" = absent
	MoLrShortCircuitIndicator bool               // [3] NULL flag
	ReportingPLMNList         *ReportingPLMNList // [4]
	LcsReferenceNumber        LCSReferenceNumber // [5] 1 octet
}

// ============================================================================
// SendRoutingInfoForLCS — 3GPP TS 29.002 V19.1.0 §17.7.13
// ============================================================================

// SriLcs represents a SendRoutingInfoForLCS request (opCode 85) per
// 3GPP TS 29.002 V19.1.0 §17.7.13 (RoutingInfoForLCS-Arg). Sent from
// the GMLC to the HLR to locate the serving node (MSC/SGSN/MME) of a
// target subscriber before a location request, and to learn the
// applicable GMLC/PPR addresses.
//
// Both fields are mandatory:
//   - MlcNumber: the requesting GMLC's ISDN-AddressString.
//   - TargetMS:  SubscriberIdentity CHOICE — set exactly one of IMSI or
//     MSISDN.
//
// ExtensionContainer (tag [2]) is opaque metadata not surfaced; dropped
// on decode, emitted as absent on encode.
type SriLcs struct {
	MlcNumber       string // mandatory ISDN-AddressString digits
	MlcNumberNature uint8
	MlcNumberPlan   uint8
	TargetMS        SubscriberIdentity // mandatory CHOICE (IMSI or MSISDN)
}

// SriLcsRes represents a SendRoutingInfoForLCS response (opCode 85) per
// 3GPP TS 29.002 V19.1.0 §17.7.13 (RoutingInfoForLCS-Res). Returned
// by the HLR with the target's serving-node location info and the
// GMLC/PPR addresses involved in the location procedure.
//
// Mandatory: TargetMS (echoed back) and LcsLocationInfo (the serving
// node). The four GMLC/PPR addresses are optional GSN-Address fields
// surfaced as IP strings ("" = absent), built/parsed via the gsn helper.
//
// ExtensionContainer (tag [2]) is opaque metadata not surfaced.
type SriLcsRes struct {
	TargetMS        SubscriberIdentity // [0] mandatory CHOICE (IMSI or MSISDN)
	LcsLocationInfo LCSLocationInfo    // [1] mandatory

	VGmlcAddress           string // [3] GSN-Address as IP string; "" = absent
	HGmlcAddress           string // [4] GSN-Address as IP string; "" = absent
	PprAddress             string // [5] GSN-Address as IP string; "" = absent
	AdditionalVGmlcAddress string // [6] GSN-Address as IP string; "" = absent
}

// ============================================================================
// SGSN-CAMEL-SubscriptionInfo (3GPP TS 29.002 V19.1.0 §17.7.1)
// ============================================================================

// GPRSTriggerDetectionPoint (ENUMERATED) per TS 29.002
// §17.7.1 (extensible enum). Aliased from go-asn1. The encoder
// accepts only the listed values; the decoder ignores a GPRSCamelTDPData
// carrying any other value, and a GPRSCSI left without entries decodes as
// absent (3GPP TS 29.002 V19.1.0 §17.7.1).
type GPRSTriggerDetectionPoint = gsm_map.GPRSTriggerDetectionPoint

const (
	GPRSTDPAttach                                 GPRSTriggerDetectionPoint = gsm_map.GPRSTriggerDetectionPointAttach
	GPRSTDPAttachChangeOfPosition                 GPRSTriggerDetectionPoint = gsm_map.GPRSTriggerDetectionPointAttachChangeOfPosition
	GPRSTDPPdpContextEstablishment                GPRSTriggerDetectionPoint = gsm_map.GPRSTriggerDetectionPointPdpContextEstablishment
	GPRSTDPPdpContextEstablishmentAcknowledgement GPRSTriggerDetectionPoint = gsm_map.GPRSTriggerDetectionPointPdpContextEstablishmentAcknowledgement
	GPRSTDPPdpContextChangeOfPosition             GPRSTriggerDetectionPoint = gsm_map.GPRSTriggerDetectionPointPdpContextChangeOfPosition
)

// DefaultGPRSHandling (ENUMERATED) per 3GPP TS 29.002 V19.1.0 §17.7.1. Its
// exception handling maps received values 2..31 to continueTransaction and
// values above 31 to releaseTransaction; Parse applies it.
type DefaultGPRSHandling = gsm_map.DefaultGPRSHandling

const (
	DefaultGPRSContinueTransaction DefaultGPRSHandling = gsm_map.DefaultGPRSHandlingContinueTransaction
	DefaultGPRSReleaseTransaction  DefaultGPRSHandling = gsm_map.DefaultGPRSHandlingReleaseTransaction
)

// GPRSCamelTDPData (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// All four fields are mandatory per spec.
type GPRSCamelTDPData struct {
	GprsTriggerDetectionPoint GPRSTriggerDetectionPoint // [0] mandatory
	ServiceKey                int64                     // [1] mandatory, 0..2147483647 per 3GPP TS 29.002 V19.1.0 §17.7.1 ServiceKey
	GsmSCFAddress             string                    // [2] mandatory ISDN-AddressString digits
	GsmSCFAddressNature       uint8
	GsmSCFAddressPlan         uint8
	DefaultSessionHandling    DefaultGPRSHandling // [3] mandatory
}

// GPRSCamelTDPDataList (SEQUENCE SIZE 1..10 OF GPRS-CamelTDPData) per
// 3GPP TS 29.002 V19.1.0 §17.7.1.
type GPRSCamelTDPDataList []GPRSCamelTDPData

// GPRSCSI (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
//
// 3GPP TS 29.002 V19.1.0 §17.7.1: "GPRS-CamelTDPData and
// camelCapabilityHandling shall be present in the GPRS-CSI sequence. If
// GPRS-CSI is segmented, gprs-CamelTDPDataList and camelCapabilityHandling
// shall be present in the first segment". A message may hold any segment, so
// Marshal and Parse enforce neither: a nil list and a nil
// CamelCapabilityHandling are absent on the wire and back. The presence
// rules apply to the reassembled GPRS-CSI and are the caller's to check. A
// received entry the receiver ignores (see GPRSTriggerDetectionPoint) is
// dropped from the list.
//
// 3GPP TS 29.002 V19.1.0 §17.7.1: "notificationToCSE and csi-Active shall
// not be present when GPRS-CSI is sent to SGSN.
// They may only be included in ATSI/ATM ack/NSDC message." No implemented
// message is an AnyTimeSubscriptionInterrogation, AnyTimeModification ack or
// NoteSubscriberDataModified, so the type has no field for the two flags.
// Parse drops them: the clause gives the receiver no rule, and they mean
// nothing to the node the CSI is sent to.
type GPRSCSI struct {
	GprsCamelTDPDataList    GPRSCamelTDPDataList // [0] 1..10 entries; nil = absent
	CamelCapabilityHandling *int                 // [1] CAMEL phase 1..4; nil = absent
}

// MGCSI (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1.
// MobilityTriggers SIZE 1..10, PS domain MM-Codes only (see MMCode).
//
// 3GPP TS 29.002 V19.1.0 §17.7.1: "notificationToCSE and csi-Active shall
// not be present when MG-CSI is sent to SGSN.
// They may only be included in ATSI/ATM ack/NSDC message." No implemented
// message is an AnyTimeSubscriptionInterrogation, AnyTimeModification ack or
// NoteSubscriberDataModified, so the type has no field for the two flags.
// Parse drops them: the clause gives the receiver no rule, and they mean
// nothing to the node the CSI is sent to.
type MGCSI struct {
	MobilityTriggers    []MMCode // mandatory, 1..10 PS domain MM-Codes
	ServiceKey          int64    // mandatory, 0..2147483647 per 3GPP TS 29.002 V19.1.0 §17.7.1 ServiceKey
	GsmSCFAddress       string   // [0] mandatory ISDN-AddressString digits
	GsmSCFAddressNature uint8
	GsmSCFAddressPlan   uint8
}

// SGSNCAMELSubscriptionInfo (SEQUENCE) per 3GPP TS 29.002 V19.1.0 §17.7.1. All fields optional.
type SGSNCAMELSubscriptionInfo struct {
	GprsCSI                   *GPRSCSI                // [0] optional
	MoSmsCSI                  *SMSCSI                 // [1] optional
	MtSmsCSI                  *SMSCSI                 // [3] optional
	MtSmsCAMELTDPCriteriaList []MTSmsCAMELTDPCriteria // [4] optional
	MgCsi                     *MGCSI                  // [5] optional
}

// ============================================================================
// InsertSubscriberData (opCode 7) — 3GPP TS 29.002 V19.1.0 §17.7.1
// ============================================================================

// InsertSubscriberDataArg (SEQUENCE) per TS 29.002. All fields are
// OPTIONAL per spec. Sub-types use their public Go equivalents; opaque scalar
// fields are surfaced as `HexBytes` or typed integers.
// The caller sends NetworkAccessMode only in the first sequence when
// segmentation is used (3GPP TS 29.002 V19.1.0 §17.7.1).
type InsertSubscriberDataArg struct {
	// Identification (typically present together)
	IMSI         string // [0] optional, IMSI digits ("" = absent)
	MSISDN       string // [1] optional, ISDN-AddressString digits ("" = absent)
	MSISDNNature uint8
	MSISDNPlan   uint8

	// Subscriber profile
	Category         HexBytes          // [2] optional, OCTET STRING SIZE 1
	SubscriberStatus *SubscriberStatus // [3] optional

	// Service lists
	BearerServiceList []HexBytes  // [4] optional, list of Ext-BearerServiceCode (1..5 octets each)
	TeleserviceList   []HexBytes  // [6] optional, list of Ext-TeleserviceCode (1..5 octets each)
	ProvisionedSS     []ExtSSInfo // [7] optional, ExtSSInfoList

	// Operator-determined barring
	OdbData                                   *ODBData // [8] optional
	RoamingRestrictionDueToUnsupportedFeature bool     // [9] optional NULL

	// Voice services and zones
	RegionalSubscriptionData ZoneCodeList // [10] optional, 1..10 entries
	VbsSubscriptionData      VBSDataList  // [11] optional, 1..50 entries
	VgcsSubscriptionData     VGCSDataList // [12] optional, 1..50 entries

	// CAMEL VLR-side
	VlrCamelSubscriptionInfo *VlrCamelSubscriptionInfo // [13] optional

	NaeaPreferredCI *NaeaPreferredCI // [15] optional

	GprsSubscriptionData                           *GPRSSubscriptionData // [16] optional
	RoamingRestrictedInSgsnDueToUnsupportedFeature bool                  // [23] optional NULL
	NetworkAccessMode                              *NetworkAccessMode    // [24] optional
	LsaInformation                                 *LSAInformation       // [25] optional

	// LCS / IST / supercharger
	LmuIndicator                  bool                       // [21] optional NULL
	LcsInformation                *LCSInformation            // [22] optional
	IstAlertTimer                 *int                       // [26] optional, IST-AlertTimerValue INTEGER (15..255), 3GPP TS 29.002 V19.1.0 §17.7.1
	SuperChargerSupportedInHLR    HexBytes                   // [27] optional, AgeIndicator OCTET STRING (SIZE 1..6)
	McSSInfo                      *MCSSInfo                  // [28] optional
	CsAllocationRetentionPriority HexBytes                   // [29] optional, OCTET STRING SIZE 1
	SgsnCAMELSubscriptionInfo     *SGSNCAMELSubscriptionInfo // [17] optional

	// Charging / access restriction
	ChargingCharacteristics HexBytes               // [18] optional, OCTET STRING SIZE 2
	AccessRestrictionData   *AccessRestrictionData // [19] optional
	IcsIndicator            *bool                  // [20] optional

	// EPS subscription
	EpsSubscriptionData     *EPSSubscriptionData    // [31] optional
	CsgSubscriptionDataList CSGSubscriptionDataList // [32] optional, 1..50 entries

	// Reachability + network identifiers
	UeReachabilityRequestIndicator bool   // [33] optional NULL
	SgsnNumber                     string // [34] optional ISDN-AddressString
	SgsnNumberNature               uint8
	SgsnNumberPlan                 uint8
	MmeName                        HexBytes // [35] optional DiameterIdentity FQDN (RFC 6733 §4.3.1)

	SubscribedPeriodicRAUTAUtimer *int64 // [36] optional INTEGER
	VplmnLIPAAllowed              bool   // [37] optional NULL
	MdtUserConsent                *bool  // [38] optional
	SubscribedPeriodicLAUtimer    *int64 // [39] optional INTEGER

	// VPLMN CSG / additional MSISDN
	VplmnCsgSubscriptionDataList VPLMNCSGSubscriptionDataList // [40] optional, 1..50 entries
	AdditionalMSISDN             string                       // [41] optional ISDN-AddressString
	AdditionalMSISDNNature       uint8
	AdditionalMSISDNPlan         uint8

	// Service provision flags (NULL)
	PsAndSMSOnlyServiceProvision bool // [42]
	SmsInSGSNAllowed             bool // [43]
	CsToPsSRVCCAllowedIndicator  bool // [44]
	PcscfRestorationRequest      bool // [45]

	AdjacentAccessRestrictionDataList AdjacentAccessRestrictionDataList // [46] optional, 1..50 entries
	ImsiGroupIdList                   IMSIGroupIdList                   // [47] optional, 1..50 entries

	UeUsageType                           HexBytes            // [48] optional OCTET STRING
	UserPlaneIntegrityProtectionIndicator bool                // [49] optional NULL
	DlBufferingSuggestedPacketCount       *int64              // [50] optional INTEGER
	ResetIdList                           ResetIdList         // [51] optional, 1..50 entries
	EDRXCycleLengthList                   EDRXCycleLengthList // [52] optional, 1..8 entries

	ExtAccessRestrictionData     *ExtAccessRestrictionData // [53] optional
	IabOperationAllowedIndicator bool                      // [54] optional NULL
}

// InsertSubscriberDataRes (SEQUENCE) per TS 29.002. All fields are
// OPTIONAL per spec. Returns the HLR's view of the subscriber's
// services + ODB + supported CAMEL phases / features.
type InsertSubscriberDataRes struct {
	TeleserviceList              []HexBytes                    // [1] optional, list of Ext-TeleserviceCode
	BearerServiceList            []HexBytes                    // [2] optional, list of Ext-BearerServiceCode
	SsList                       []SsCode                      // [3] optional, list of SS-Code
	OdbGeneralData               *ODBGeneralData               // [4] optional
	RegionalSubscriptionResponse *RegionalSubscriptionResponse // [5] optional
	SupportedCamelPhases         *SupportedCamelPhases         // [6] optional
	OfferedCamel4CSIs            *OfferedCamel4CSIs            // [8] optional
	SupportedFeatures            *SupportedFeatures            // [9] optional
	ExtSupportedFeatures         *ExtSupportedFeatures         // [10] optional
}

// DeleteSubscriberDataArg (opCode 8) withdraws subscription data
// (3GPP TS 29.002 V19.1.0 §§8.8.2.3, 17.7.1).
// BasicServiceList is used by VLR/SGSN; the caller ignores unsupported values
// and the IWF ignores the list. SsList is used by VLR, and by SGSN/IWF for
// Call Barring and LCS; otherwise SGSN/IWF ignore it.
// RoamingRestrictionDueToUnsupportedFeature and VbsGroupIndication are VLR-only;
// SGSN/IWF ignore them. VgcsGroupIndication is VLR-only; SGSN ignores it.
// The caller ignores VBS/VGCS deletion if the service is unsupported or no
// corresponding Group Ids are stored.
// CamelSubscriptionInfoWithdraw, SpecificCSIWithdraw and LsaInformationWithdraw
// are used by VLR/SGSN; IWF ignores the CAMEL withdrawal parameters.
// GprsSubscriptionDataWithdraw is SGSN-only; VLR ignores it.
// EpsSubscriptionDataWithdraw is used by SGSN/MME; VLR ignores it.
// RoamingRestrictedInSgsnDueToUnsupportedFeature, ChargingCharacteristicsWithdraw,
// ApnOiReplacementWithdraw, StnSrWithdraw and SubscribedPeriodicTAURAUTimerWithdraw
// are used by SGSN/IWF; VLR ignores them. SubscribedVsrvccWithdraw is used by
// MME/IWF; SGSN/VLR ignore it. SubscribedPeriodicLAUTimerWithdraw is VLR-only;
// MME/SGSN ignore it. AdditionalMSISDNWithdraw is used by SGSN/IWF.
// RegionalSubscriptionIdentifier is used by VLR/SGSN/MME; GmlcListWithdraw
// and CsgSubscriptionDeleted are used by VLR/SGSN/IWF.
// These parameters and IstInformationWithdraw are not applicable for CSS;
// VLR/SGSN/IWF ignore them when received from CSS. VplmnCsgSubscriptionDeleted
// is used by VLR/SGSN, is not applicable for HLR/HSS and is ignored when
// received from HLR/HSS. UeUsageTypeWithdraw is not applicable for VLRs;
// the HLR sends it to SGSN/MME supporting Dedicated Core Network functionality.
// The caller applies these node and peer restrictions.
type DeleteSubscriberDataArg struct {
	IMSI             string
	BasicServiceList []ExtBasicServiceCode
	SsList           []SsCode
	// The Zone Code's binary coding "shall not be checked" (§8.8.2.3); the
	// codec checks SIZE 2. The caller sends it only to networks supporting
	// Regional Subscription. A receiver "shall check for its location areas
	// whether they are allowed or not", and returns Network Node Area Restricted
	// if the whole area is, or Regional Subscription Not Supported. With no
	// Zone Codes stored, the request is ignored "and no Regional Subscription
	// Response shall be returned".
	RegionalSubscriptionIdentifier ZoneCode
	// "This parameter should not be sent in the same message as" Specific
	// CSI Withdraw (§8.8.2.3).
	CamelSubscriptionInfoWithdraw bool
	// "This parameter should not be sent in the same message as" CAMEL
	// Subscription Info Withdraw. "It shall not be sent to VLRs that do not
	// support CAMEL phase 3 or higher" (§8.8.2.3).
	SpecificCSIWithdraw          *SpecificCSIWithdraw
	GprsSubscriptionDataWithdraw *GPRSSubscriptionDataWithdraw
	EpsSubscriptionDataWithdraw  *EPSSubscriptionDataWithdraw
	LsaInformationWithdraw       *LSAInformationWithdraw
	// If sent, "the VLR shall check if the current Location Area is possibly
	// allowed now" (§8.8.2.3).
	RoamingRestrictionDueToUnsupportedFeature bool
	VbsGroupIndication                        bool
	VgcsGroupIndication                       bool
	// If sent, "the SGSN shall check if the current Location Area is possibly
	// allowed now" (§8.8.2.3).
	RoamingRestrictedInSgsnDueToUnsupportedFeature bool
	GmlcListWithdraw                               bool
	IstInformationWithdraw                         bool
	ChargingCharacteristicsWithdraw                bool
	StnSrWithdraw                                  bool
	ApnOiReplacementWithdraw                       bool
	CsgSubscriptionDeleted                         bool
	SubscribedPeriodicTAURAUTimerWithdraw          bool
	SubscribedPeriodicLAUTimerWithdraw             bool
	SubscribedVsrvccWithdraw                       bool
	VplmnCsgSubscriptionDeleted                    bool
	AdditionalMSISDNWithdraw                       bool
	CsToPsSRVCCWithdraw                            bool
	ImsiGroupIdListWithdraw                        bool
	UserPlaneIntegrityProtectionWithdraw           bool
	DlBufferingSuggestedPacketCountWithdraw        bool
	UeUsageTypeWithdraw                            bool
	ResetIdsWithdraw                               bool
	IabOperationWithdraw                           bool
}

// DeleteSubscriberDataRes is the optional result parameter of opCode 8.
// RegionalSubscriptionResponse is used by VLR/SGSN/IWF and is not applicable
// for CSS; the caller ignores it when received from CSS (§8.8.2.3).
type DeleteSubscriberDataRes struct {
	RegionalSubscriptionResponse *RegionalSubscriptionResponse
}

// GPRSSubscriptionDataWithdraw selects all data or a context list (§17.7.1).
// A nil list is unselected; an empty non-nil list is checked by the codec.
type GPRSSubscriptionDataWithdraw struct {
	AllGPRSData   bool
	ContextIDList []int
}

// EPSSubscriptionDataWithdraw selects all data or a context list (§17.7.1).
// A nil list is unselected; an empty non-nil list is checked by the codec.
type EPSSubscriptionDataWithdraw struct {
	AllEPSData    bool
	ContextIDList []int
}

// LSAInformationWithdraw selects all data or an identity list (§17.7.1).
// A nil list is unselected; an empty non-nil list is checked by the codec.
type LSAInformationWithdraw struct {
	AllLSAData      bool
	LSAIdentityList []HexBytes
}

// SpecificCSIWithdraw names elements withdrawable by DeleteSubscriberData
// (3GPP TS 29.002 V19.1.0 §8.8.2.3). Parse ignores bits 11..31, since "bits 11
// to 31 shall be ignored if received by a non-IP Multimedia Core Network
// entity" (§17.7.1) and this operation's receivers are a VLR, SGSN or IWF.
// TCSI is bit 8, kept as received: "Bit 8 and bits 11-13 are only applicable
// for the NoteSubscriberDataModified operation" (§17.7.1), so Marshal refuses
// it with ErrSpecificCSIWithdrawTCSINotApplicable.
type SpecificCSIWithdraw struct {
	OCSI, SsCSI, TifCSI, DCSI, VtCSI, MoSmsCSI, MCSI, GprsCSI, TCSI, MtSmsCSI, MgCSI bool
}

// ResetArg (opCode 37) carries a restart or shared subscription update
// (3GPP TS 29.002 V19.1.0 §§8.10.1.3, 17.7.1). The caller ensures that
// ResetIdList "shall not be present if Reset-IDs are not supported by the
// HLR/HSS and by the VLR or SGSN or MME".
type ResetArg struct {
	SendingNodeNumber        SendingNodeNumber
	HLRList                  []string
	ResetIdList              ResetIdList
	SubscriptionData         *InsertSubscriberDataArg
	SubscriptionDataDeletion *DeleteSubscriberDataArg
}

// SendingNodeNumber selects exactly one address (TS 29.002 §17.7.1).
type SendingNodeNumber struct {
	HLRNumber                      string
	HLRNumberNature, HLRNumberPlan uint8
	CSSNumber                      string
	CSSNumberNature, CSSNumberPlan uint8
}

// CheckIMEIArg (opCode 43) requests equipment information
// (3GPP TS 29.002 V19.1.0 §§8.7.1.3, 17.7.1).
type CheckIMEIArg struct {
	IMEI                   string // 15 digits with spare digit 0, or a 16-digit IMEISV.
	RequestedEquipmentInfo RequestedEquipmentInfo
}

// RequestedEquipmentInfo names the requested information. Parse discards
// unknown bit assignments (3GPP TS 29.002 V19.1.0 §17.7.1).
type RequestedEquipmentInfo struct{ EquipmentStatus, BMUEF bool }

// CheckIMEIRes (opCode 43) carries equipment information. The caller sends
// each parameter "if Equipment status was requested" or "if BMUEF was
// requested", respectively (3GPP TS 29.002 V19.1.0 §8.7.1.3).
type CheckIMEIRes struct {
	EquipmentStatus *EquipmentStatus
	BMUEF           *UESBIIu
}

// EquipmentStatus is the equipment listing status (TS 29.002 §17.7.1).
type EquipmentStatus = gsm_map.EquipmentStatus

const (
	EquipmentStatusPermittedListed  EquipmentStatus = gsm_map.EquipmentStatusPermittedListed
	EquipmentStatusProhibitedListed EquipmentStatus = gsm_map.EquipmentStatusProhibitedListed
	EquipmentStatusTrackingListed   EquipmentStatus = gsm_map.EquipmentStatusTrackingListed
)

// UESBIIu carries optional unnamed BIT STRINGs of SIZE 1..128 (§17.7.1).
// Empty octets with a zero bit count mean absent.
type UESBIIu struct {
	UESBIIuA     HexBytes
	UESBIIuABits int
	UESBIIuB     HexBytes
	UESBIIuBBits int
}

// ReadyForSMArg (opCode 66) reports SM reachability
// (3GPP TS 29.002 V19.1.0 §§12.4.3, 17.7.6).
type ReadyForSMArg struct {
	IMSI        string
	AlertReason AlertReason
	// "set only when" the alert sent to HLR is for GPRS (§17.7.6).
	AlertReasonIndicator bool
	// "set only when" the alert sent to HLR is for IP-SM-GW (§17.7.6).
	AdditionalAlertReasonIndicator bool
	// Time: four octets of NTP seconds since 1900-01-01 UTC; 2036 era wrap
	// (RFC 6733 §4.3.1; TS 29.002 §17.7.8); nil if absent.
	// The UTC timestamp until which a UE using a power saving mechanism is
	// expected to be reachable for SM delivery (§7.6.8.25). The SGSN or MSC
	// may include it when notifying the HLR that the MS is reachable (§12.4.3).
	MaximumUEAvailabilityTime HexBytes
}

// ReadyForSMRes is the optional empty result parameter of opCode 66.
type ReadyForSMRes struct{}

// AlertReason indicates presence or available memory (TS 29.002 §17.7.6).
type AlertReason = gsm_map.AlertReason

const (
	AlertReasonMsPresent       AlertReason = gsm_map.AlertReasonMsPresent
	AlertReasonMemoryAvailable AlertReason = gsm_map.AlertReasonMemoryAvailable
)

// ActivateTraceModeArg activates subscriber tracing (opCode 50).
// 3GPP TS 29.002 V19.1.0 §9.1.1.3: "The IMSI is a mandatory parameter in a
// stand-alone operation". TraceReference2, TraceDepthList, TraceNETypeList,
// TraceInterfaceList and TraceEventList "shall be used for UMTS trace activation".
// For UMTS-only tracing, TraceType shall contain "No MSC Trace" for MSC Record
// Type and "No BSS Trace" for BSS Record Type (§7.6.10.3).
// The caller applies these context rules and TS 52.008 TraceType coding;
// TS 32.422 coding for the other trace parameters is not checked here (§7.6.10).
type ActivateTraceModeArg struct {
	IMSI                  string
	TraceReference        HexBytes
	TraceType             int
	OMCID                 string
	OMCIDNature           uint8
	OMCIDPlan             uint8
	TraceReference2       HexBytes
	TraceDepthList        *TraceDepthList
	TraceNETypeList       *TraceNETypeList
	TraceInterfaceList    *TraceInterfaceList
	TraceEventList        *TraceEventList
	TraceCollectionEntity string
	MDTConfiguration      *MDTConfiguration
}

// ActivateTraceModeRes is the optional result of activateTraceMode (opCode 50).
// TraceSupportIndicator "shall be used for UMTS trace activation";
// the caller applies this context rule (3GPP TS 29.002 V19.1.0 §9.1.1.3).
type ActivateTraceModeRes struct{ TraceSupportIndicator bool }

// DeactivateTraceModeArg deactivates subscriber tracing (opCode 51).
// 3GPP TS 29.002 V19.1.0 §9.1.2.3: "The IMSI is a mandatory parameter in a
// stand-alone operation"; TraceReference2 "shall be used for UMTS trace activation".
// The caller applies these context rules and TS 32.422 reference coding (§7.6.10).
type DeactivateTraceModeArg struct {
	IMSI            string
	TraceReference  HexBytes
	TraceReference2 HexBytes
}

// DeactivateTraceModeRes is the optional empty result of deactivateTraceMode (opCode 51).
type DeactivateTraceModeRes struct{}

// TraceDepthList holds the per-network-element depths (3GPP TS 29.002 V19.1.0 §17.7.2).
// "If one of the TraceDepthExtension types is received and supported, the
// corresponding TraceDepth type shall be ignored." The caller decides support;
// Parse retains both, mapping medium to minimum for non-RNC fields.
type TraceDepthList struct {
	MscSTraceDepth          *TraceDepth
	MgwTraceDepth           *TraceDepth
	SgsnTraceDepth          *TraceDepth
	GgsnTraceDepth          *TraceDepth
	RncTraceDepth           *TraceDepth
	BmscTraceDepth          *TraceDepth
	MmeTraceDepth           *TraceDepth
	SgwTraceDepth           *TraceDepth
	PgwTraceDepth           *TraceDepth
	ENBTraceDepth           *TraceDepth
	MscSTraceDepthExtension *TraceDepthExtension
	MgwTraceDepthExtension  *TraceDepthExtension
	SgsnTraceDepthExtension *TraceDepthExtension
	GgsnTraceDepthExtension *TraceDepthExtension
	RncTraceDepthExtension  *TraceDepthExtension
	BmscTraceDepthExtension *TraceDepthExtension
	MmeTraceDepthExtension  *TraceDepthExtension
	SgwTraceDepthExtension  *TraceDepthExtension
	PgwTraceDepthExtension  *TraceDepthExtension
	ENBTraceDepthExtension  *TraceDepthExtension
}

// TraceDepth is the ASN.1 enumeration in 3GPP TS 29.002 V19.1.0 §17.7.2.
type TraceDepth = gsm_map.TraceDepth

const (
	TraceDepthMinimum TraceDepth = gsm_map.TraceDepthMinimum
	TraceDepthMedium  TraceDepth = gsm_map.TraceDepthMedium
	TraceDepthMaximum TraceDepth = gsm_map.TraceDepthMaximum
)

// TraceDepthExtension is the ASN.1 enumeration in 3GPP TS 29.002 V19.1.0 §17.7.2.
type TraceDepthExtension = gsm_map.TraceDepthExtension

const (
	TraceDepthExtensionMinimumWithoutVendorSpecificExtension TraceDepthExtension = gsm_map.TraceDepthExtensionMinimumWithoutVendorSpecificExtension
	TraceDepthExtensionMediumWithoutVendorSpecificExtension  TraceDepthExtension = gsm_map.TraceDepthExtensionMediumWithoutVendorSpecificExtension
	TraceDepthExtensionMaximumWithoutVendorSpecificExtension TraceDepthExtension = gsm_map.TraceDepthExtensionMaximumWithoutVendorSpecificExtension
)

// JobType is the ASN.1 enumeration in 3GPP TS 29.002 V19.1.0 §17.7.2.
type JobType = gsm_map.JobType

const (
	JobTypeImmediateMDTOnly     JobType = gsm_map.JobTypeImmediateMDTOnly
	JobTypeLoggedMDTOnly        JobType = gsm_map.JobTypeLoggedMDTOnly
	JobTypeTraceOnly            JobType = gsm_map.JobTypeTraceOnly
	JobTypeImmediateMDTAndTrace JobType = gsm_map.JobTypeImmediateMDTAndTrace
)

// PeriodUMTS is the ASN.1 enumeration in 3GPP TS 29.002 V19.1.0 §17.7.2.
type PeriodUMTS = gsm_map.PeriodUMTS

const (
	PeriodUMTSD250ms   PeriodUMTS = gsm_map.PeriodUMTSD250ms
	PeriodUMTSD500ms   PeriodUMTS = gsm_map.PeriodUMTSD500ms
	PeriodUMTSD1000ms  PeriodUMTS = gsm_map.PeriodUMTSD1000ms
	PeriodUMTSD2000ms  PeriodUMTS = gsm_map.PeriodUMTSD2000ms
	PeriodUMTSD3000ms  PeriodUMTS = gsm_map.PeriodUMTSD3000ms
	PeriodUMTSD4000ms  PeriodUMTS = gsm_map.PeriodUMTSD4000ms
	PeriodUMTSD6000ms  PeriodUMTS = gsm_map.PeriodUMTSD6000ms
	PeriodUMTSD8000ms  PeriodUMTS = gsm_map.PeriodUMTSD8000ms
	PeriodUMTSD12000ms PeriodUMTS = gsm_map.PeriodUMTSD12000ms
	PeriodUMTSD16000ms PeriodUMTS = gsm_map.PeriodUMTSD16000ms
	PeriodUMTSD20000ms PeriodUMTS = gsm_map.PeriodUMTSD20000ms
	PeriodUMTSD24000ms PeriodUMTS = gsm_map.PeriodUMTSD24000ms
	PeriodUMTSD28000ms PeriodUMTS = gsm_map.PeriodUMTSD28000ms
	PeriodUMTSD32000ms PeriodUMTS = gsm_map.PeriodUMTSD32000ms
	PeriodUMTSD64000ms PeriodUMTS = gsm_map.PeriodUMTSD64000ms
)

// PeriodLTE is the ASN.1 enumeration in 3GPP TS 29.002 V19.1.0 §17.7.2.
type PeriodLTE = gsm_map.PeriodLTE

const (
	PeriodLTED1024ms  PeriodLTE = gsm_map.PeriodLTED1024ms
	PeriodLTED1280ms  PeriodLTE = gsm_map.PeriodLTED1280ms
	PeriodLTED2048ms  PeriodLTE = gsm_map.PeriodLTED2048ms
	PeriodLTED2560ms  PeriodLTE = gsm_map.PeriodLTED2560ms
	PeriodLTED5120ms  PeriodLTE = gsm_map.PeriodLTED5120ms
	PeriodLTED10240ms PeriodLTE = gsm_map.PeriodLTED10240ms
	PeriodLTED1min    PeriodLTE = gsm_map.PeriodLTED1min
)

// ReportInterval is the ASN.1 enumeration in 3GPP TS 29.002 V19.1.0 §17.7.2.
type ReportInterval = gsm_map.ReportInterval

const (
	ReportIntervalUmts250ms   ReportInterval = gsm_map.ReportIntervalUmts250ms
	ReportIntervalUmts500ms   ReportInterval = gsm_map.ReportIntervalUmts500ms
	ReportIntervalUmts1000ms  ReportInterval = gsm_map.ReportIntervalUmts1000ms
	ReportIntervalUmts2000ms  ReportInterval = gsm_map.ReportIntervalUmts2000ms
	ReportIntervalUmts3000ms  ReportInterval = gsm_map.ReportIntervalUmts3000ms
	ReportIntervalUmts4000ms  ReportInterval = gsm_map.ReportIntervalUmts4000ms
	ReportIntervalUmts6000ms  ReportInterval = gsm_map.ReportIntervalUmts6000ms
	ReportIntervalUmts8000ms  ReportInterval = gsm_map.ReportIntervalUmts8000ms
	ReportIntervalUmts12000ms ReportInterval = gsm_map.ReportIntervalUmts12000ms
	ReportIntervalUmts16000ms ReportInterval = gsm_map.ReportIntervalUmts16000ms
	ReportIntervalUmts20000ms ReportInterval = gsm_map.ReportIntervalUmts20000ms
	ReportIntervalUmts24000ms ReportInterval = gsm_map.ReportIntervalUmts24000ms
	ReportIntervalUmts28000ms ReportInterval = gsm_map.ReportIntervalUmts28000ms
	ReportIntervalUmts32000ms ReportInterval = gsm_map.ReportIntervalUmts32000ms
	ReportIntervalUmts64000ms ReportInterval = gsm_map.ReportIntervalUmts64000ms
	ReportIntervalLte120ms    ReportInterval = gsm_map.ReportIntervalLte120ms
	ReportIntervalLte240ms    ReportInterval = gsm_map.ReportIntervalLte240ms
	ReportIntervalLte480ms    ReportInterval = gsm_map.ReportIntervalLte480ms
	ReportIntervalLte640ms    ReportInterval = gsm_map.ReportIntervalLte640ms
	ReportIntervalLte1024ms   ReportInterval = gsm_map.ReportIntervalLte1024ms
	ReportIntervalLte2048ms   ReportInterval = gsm_map.ReportIntervalLte2048ms
	ReportIntervalLte5120ms   ReportInterval = gsm_map.ReportIntervalLte5120ms
	ReportIntervalLte10240ms  ReportInterval = gsm_map.ReportIntervalLte10240ms
	ReportIntervalLte1min     ReportInterval = gsm_map.ReportIntervalLte1min
	ReportIntervalLte6min     ReportInterval = gsm_map.ReportIntervalLte6min
	ReportIntervalLte12min    ReportInterval = gsm_map.ReportIntervalLte12min
	ReportIntervalLte30min    ReportInterval = gsm_map.ReportIntervalLte30min
	ReportIntervalLte60min    ReportInterval = gsm_map.ReportIntervalLte60min
)

// ReportAmount is the ASN.1 enumeration in 3GPP TS 29.002 V19.1.0 §17.7.2.
type ReportAmount = gsm_map.ReportAmount

const (
	ReportAmountD1       ReportAmount = gsm_map.ReportAmountD1
	ReportAmountD2       ReportAmount = gsm_map.ReportAmountD2
	ReportAmountD4       ReportAmount = gsm_map.ReportAmountD4
	ReportAmountD8       ReportAmount = gsm_map.ReportAmountD8
	ReportAmountD16      ReportAmount = gsm_map.ReportAmountD16
	ReportAmountD32      ReportAmount = gsm_map.ReportAmountD32
	ReportAmountD64      ReportAmount = gsm_map.ReportAmountD64
	ReportAmountInfinity ReportAmount = gsm_map.ReportAmountInfinity
)

// LoggingInterval is the ASN.1 enumeration in 3GPP TS 29.002 V19.1.0 §17.7.2.
type LoggingInterval = gsm_map.LoggingInterval

const (
	LoggingIntervalD1dot28  LoggingInterval = gsm_map.LoggingIntervalD1dot28
	LoggingIntervalD2dot56  LoggingInterval = gsm_map.LoggingIntervalD2dot56
	LoggingIntervalD5dot12  LoggingInterval = gsm_map.LoggingIntervalD5dot12
	LoggingIntervalD10dot24 LoggingInterval = gsm_map.LoggingIntervalD10dot24
	LoggingIntervalD20dot48 LoggingInterval = gsm_map.LoggingIntervalD20dot48
	LoggingIntervalD30dot72 LoggingInterval = gsm_map.LoggingIntervalD30dot72
	LoggingIntervalD40dot96 LoggingInterval = gsm_map.LoggingIntervalD40dot96
	LoggingIntervalD61dot44 LoggingInterval = gsm_map.LoggingIntervalD61dot44
)

// LoggingDuration is the ASN.1 enumeration in 3GPP TS 29.002 V19.1.0 §17.7.2.
type LoggingDuration = gsm_map.LoggingDuration

const (
	LoggingDurationD600sec  LoggingDuration = gsm_map.LoggingDurationD600sec
	LoggingDurationD1200sec LoggingDuration = gsm_map.LoggingDurationD1200sec
	LoggingDurationD2400sec LoggingDuration = gsm_map.LoggingDurationD2400sec
	LoggingDurationD3600sec LoggingDuration = gsm_map.LoggingDurationD3600sec
	LoggingDurationD5400sec LoggingDuration = gsm_map.LoggingDurationD5400sec
	LoggingDurationD7200sec LoggingDuration = gsm_map.LoggingDurationD7200sec
)

// TraceInterfaceList holds optional per-network-element lists (3GPP TS 29.002 V19.1.0 §17.7.2).
type TraceInterfaceList struct {
	MscSList *MSCSInterfaceList
	MgwList  *MGWInterfaceList
	SgsnList *SGSNInterfaceList
	GgsnList *GGSNInterfaceList
	RncList  *RNCInterfaceList
	BmscList *BMSCInterfaceList
	MmeList  *MMEInterfaceList
	SgwList  *SGWInterfaceList
	PgwList  *PGWInterfaceList
	ENBList  *ENBInterfaceList
}

// TraceEventList holds optional per-network-element lists (3GPP TS 29.002 V19.1.0 §17.7.2).
type TraceEventList struct {
	MscSList *MSCSEventList
	MgwList  *MGWEventList
	SgsnList *SGSNEventList
	GgsnList *GGSNEventList
	BmscList *BMSCEventList
	MmeList  *MMEEventList
	SgwList  *SGWEventList
	PgwList  *PGWEventList
}

// TraceNETypeList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type TraceNETypeList struct {
	MscS bool
	Mgw  bool
	Sgsn bool
	Ggsn bool
	Rnc  bool
	Bmsc bool
	Mme  bool
	Sgw  bool
	Pgw  bool
	ENB  bool
}

// MSCSInterfaceList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type MSCSInterfaceList struct {
	A    bool
	Iu   bool
	Mc   bool
	MapG bool
	MapB bool
	MapE bool
	MapF bool
	Cap  bool
	MapD bool
	MapC bool
}

// MGWInterfaceList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type MGWInterfaceList struct {
	Mc   bool
	NbUp bool
	IuUp bool
}

// SGSNInterfaceList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type SGSNInterfaceList struct {
	Gb    bool
	Iu    bool
	Gn    bool
	MapGr bool
	MapGd bool
	MapGf bool
	Gs    bool
	Ge    bool
	S3    bool
	S4    bool
	S6d   bool
}

// GGSNInterfaceList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type GGSNInterfaceList struct {
	Gn  bool
	Gi  bool
	Gmb bool
}

// RNCInterfaceList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type RNCInterfaceList struct {
	Iu  bool
	Iur bool
	Iub bool
	Uu  bool
}

// BMSCInterfaceList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type BMSCInterfaceList struct {
	Gmb bool
}

// MMEInterfaceList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type MMEInterfaceList struct {
	S1Mme bool
	S3    bool
	S6a   bool
	S10   bool
	S11   bool
}

// SGWInterfaceList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type SGWInterfaceList struct {
	S4  bool
	S5  bool
	S8b bool
	S11 bool
	Gxc bool
}

// PGWInterfaceList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type PGWInterfaceList struct {
	S2a bool
	S2b bool
	S2c bool
	S5  bool
	S6b bool
	Gx  bool
	S8b bool
	Sgi bool
}

// ENBInterfaceList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type ENBInterfaceList struct {
	S1Mme bool
	X2    bool
	Uu    bool
}

// MSCSEventList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type MSCSEventList struct {
	MoMtCall               bool
	MoMtSms                bool
	LuImsiAttachImsiDetach bool
	Handovers              bool
	Ss                     bool
}

// MGWEventList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type MGWEventList struct {
	Context bool
}

// SGSNEventList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type SGSNEventList struct {
	PdpContext              bool
	MoMtSms                 bool
	RauGprsAttachGprsDetach bool
	MbmsContext             bool
}

// GGSNEventList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type GGSNEventList struct {
	PdpContext  bool
	MbmsContext bool
}

// BMSCEventList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type BMSCEventList struct {
	MbmsMulticastServiceActivation bool
}

// MMEEventList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type MMEEventList struct {
	UeInitiatedPDNConnectivityRequest     bool // ue-initiatedPDNconectivityRequest (0)
	ServiceRequest                        bool // serviceRequestts (1)
	InitialAttachTrackingAreaUpdateDetach bool
	UeInitiatedPDNdisconnection           bool
	BearerActivationModificationDeletion  bool
	Handover                              bool
}

// SGWEventList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type SGWEventList struct {
	PdnConnectionCreation                bool
	PdnConnectionTermination             bool
	BearerActivationModificationDeletion bool
}

// PGWEventList holds the named bits of 3GPP TS 29.002 V19.1.0 §17.7.2.
// Other received bits are discarded.
type PGWEventList struct {
	PdnConnectionCreation                bool
	PdnConnectionTermination             bool
	BearerActivationModificationDeletion bool
}

// MDTConfiguration carries MDT parameters (3GPP TS 29.002 V19.1.0 §§7.6.10.11,17.7.2).
// The caller applies TS 32.422 coding and the conditional presence rules it defines;
// this package checks only ASN.1 constraints and the shared PLMN digit coding.
// Empty octets and nil lists and scalar pointers mean absent.
type MDTConfiguration struct {
	JobType                 JobType
	AreaScope               *AreaScope
	ListOfMeasurements      HexBytes
	ReportingTrigger        HexBytes
	ReportInterval          *ReportInterval
	ReportAmount            *ReportAmount
	EventThresholdRSRP      *int
	EventThresholdRSRQ      *int
	LoggingInterval         *LoggingInterval
	LoggingDuration         *LoggingDuration
	MeasurementPeriodUMTS   *PeriodUMTS
	MeasurementPeriodLTE    *PeriodLTE
	CollectionPeriodRRMUMTS *PeriodUMTS
	CollectionPeriodRRMLTE  *PeriodLTE
	PositioningMethod       HexBytes
	MeasurementQuantity     HexBytes
	EventThreshold1F        *int
	EventThreshold1I        *int
	MDTAllowedPLMNList      []HexBytes
}

// AreaScope holds optional lists of cell and area identities (§17.7.2).
// Nil lists are absent; present empty lists are subject to the codec SIZE check.
type AreaScope struct {
	CgiList            []HexBytes
	EUtranCgiList      []HexBytes
	RoutingAreaIdList  []HexBytes
	LocationAreaIdList []HexBytes
	TrackingAreaIdList []HexBytes
}

// MAP operation sentinel errors.
var (
	// 3GPP TS 29.002 V19.1.0 §17.7.8; RFC 6733 §4.3.1.
	ErrDiameterIdentityNotASCII                  = errors.New("diameterIdentity: bytes must be ASCII per 3GPP TS 29.002 V19.1.0 §17.7.8 and RFC 6733 §4.3.1")
	ErrExtForwOptionsReservedOctets              = errors.New("ExtForwOptions octets 2..5 are reserved for future use per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrExtForwOptionsUnusedBits                  = errors.New("ForwardingOptions bits 5, 2 and 1 must be zero per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrInterCUGRestrictionsUnusedBits            = errors.New("InterCUGRestrictions bits 8..3 must be zero per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrLCSPrivacyNotificationNotApplicable       = errors.New("LCSPrivacyClass.NotificationToMSUser requires SS-Code callSessionRelated or callSessionUnrelated per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrLCSPrivacyExternalClientListNotApplicable = errors.New("LCSPrivacyClass.ExternalClientList requires SS-Code callSessionRelated or callSessionUnrelated per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrLCSPrivacyPLMNClientListNotApplicable     = errors.New("LCSPrivacyClass.PlmnClientList requires SS-Code plmnoperator per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrLCSPrivacyExtendedClientCountInvalid      = errors.New("LCSPrivacyClass.ExtExternalClientList requires more than five clients per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrLCSPrivacyServiceTypeListNotApplicable    = errors.New("LCSPrivacyClass.ServiceTypeList requires SS-Code serviceType per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrSSCodeReserved                            = errors.New("SS-Code is reserved for future use per 3GPP TS 29.002 V19.1.0 §17.7.5")
	ErrSSCodeOperationInvalid                    = errors.New("SS-Code ccbs-A or ccbs-B is not permitted in this operation per 3GPP TS 29.002 V19.1.0 §17.7.5")
	ErrISDNSubaddressHeaderInvalid               = errors.New("ISDNSubaddressString extension, type or unused bits are invalid per 3GPP TS 29.002 V19.1.0 §17.7.8")
	ErrLCSServiceTypeIDReserved                  = errors.New("LCSServiceTypeID navigation (8) is reserved for previous releases per 3GPP TS 29.002 V19.1.0 §17.7.8")
	ErrExtSSStatusUnusedBits                     = errors.New("ExtSSStatus bits 8..5 must be zero per 3GPP TS 29.002 V19.1.0 §17.7.8")
	ErrExtSSStatusReservedOctets                 = errors.New("ExtSSStatus octets 2..5 are reserved for future use per 3GPP TS 29.002 V19.1.0 §17.7.8")
	ErrExtTeleserviceCodeReservedOctets          = errors.New("ExtTeleserviceCode octets 2..5 are reserved for future use per 3GPP TS 29.002 V19.1.0 §17.7.9")
	ErrExtBearerServiceCodeReservedOctets        = errors.New("ExtBearerServiceCode octets 2..5 are reserved for future use per 3GPP TS 29.002 V19.1.0 §17.7.10")
	ErrCompoundTeleserviceCodeNotAllowed         = errors.New("compound teleservice codes require a call-independent supplementary-service operation per 3GPP TS 29.002 V19.1.0 §17.7.9")
	ErrBearerServiceCodeUnusedBit                = errors.New("non-PLMN-specific bearer service codes require bit 8 zero per 3GPP TS 29.002 V19.1.0 §17.7.10")
	ErrCompoundBearerServiceCodeNotAllowed       = errors.New("compound bearer service codes require a call-independent supplementary-service operation per 3GPP TS 29.002 V19.1.0 §17.7.10")

	ErrSGSNCapabilityLCSSet1NotAllowed                        = errors.New("sgsnCapability: LCS capability set1 is forbidden for SGSNs per 3GPP TS 29.002 V19.1.0 §17.7.1 SupportedLCS-CapabilitySets")
	ErrPdnGwUpdateMissingIdentity                             = errors.New("pdnGwUpdate: PdnGwIdentity is required per 3GPP TS 29.002 V19.1.0 §17.7.1 PDN-GW-Update")
	ErrPdnGwUpdateMissingAPNOrContextID                       = errors.New("pdnGwUpdate: APN or ContextID is required per 3GPP TS 29.002 V19.1.0 §17.7.1 PDN-GW-Update")
	ErrPDNTypeInvalid                                         = errors.New("apnConfiguration: PDN type must be 01, 02, 03 or 04 per 3GPP TS 29.002 V19.1.0 §17.7.1 PDN-Type")
	ErrPDPAddressFamilyCombinationInvalid                     = errors.New("pdpAddress: paired addresses must have different IPv4/IPv6 families per 3GPP TS 29.002 V19.1.0 §17.7.1 PDP-Context and PDP-ContextInfo")
	ErrPDPTypeInvalid                                         = errors.New("pdpType: only PPP, IPv4, IPv6 and Non-IP are allowed per 3GPP TS 29.002 V19.1.0 §17.7.1 PDP-Type and TS 29.060 V19.0.0 §7.7.27")
	ErrExtPDPTypeInvalid                                      = errors.New("extPdpType: only IPv4v6 is allowed per 3GPP TS 29.002 V19.1.0 §17.7.1 Ext-PDP-Type and TS 29.060 V19.0.0 §7.7.27")
	ErrPSIResImsVoiceOverPSSessionsIndicationUnknown          = errors.New("provideSubscriberInfoRes: IMS voice-over-PS indication unknown is forbidden per 3GPP TS 29.002 V19.1.0 §17.7.1 IMS-VoiceOverPS-SessionsInd")
	ErrNumberPortabilityStatusATIOnly                         = errors.New("numberPortabilityStatus: values 4 and 5 are restricted to Any Time Interrogation per 3GPP TS 29.002 V19.1.0 §17.7.1 NumberPortabilityStatus")
	ErrRequestedInfoCurrentLocationWithoutLocationInformation = errors.New("requestedInfo: CurrentLocation requires LocationInformation per 3GPP TS 29.002 V19.1.0 §17.7.1 RequestedInfo")
	ErrRequestedInfoEPSSupportedWithoutLocationInformation    = errors.New("requestedInfo: LocationInformationEPSSupported requires LocationInformation per 3GPP TS 29.002 V19.1.0 §17.7.1 RequestedInfo")
	ErrRequestedInfoRequestedNodesInCSDomain                  = errors.New("requestedInfo: RequestedNodes is forbidden in cs-Domain per 3GPP TS 29.002 V19.1.0 §17.7.1 RequestedInfo")
	ErrRequestedInfoServingNodeWithoutLocationInformation     = errors.New("requestedInfo: ServingNodeIndication requires LocationInformation per 3GPP TS 29.002 V19.1.0 §17.7.1 RequestedInfo")
	ErrRequestedInfoServingNodeWithCurrentLocation            = errors.New("requestedInfo: ServingNodeIndication is forbidden with CurrentLocation per 3GPP TS 29.002 V19.1.0 §17.7.1 RequestedInfo")
	ErrGeographicalInformationInvalid                         = errors.New("geographicalInformation: only an ellipsoid point with uncertainty circle coded per 3GPP TS 23.032 V19.0.0 §7.3.2 is allowed per 3GPP TS 29.002 V19.1.0 §17.7.1 GeographicalInformation")
	ErrGeodeticInformationShapeInvalid                        = errors.New("geodeticInformation: only ellipsoid point with uncertainty circle is allowed per 3GPP TS 29.002 V19.1.0 §17.7.1 GeodeticInformation and Q.763 (1999) §3.88(c)")
	ErrCSLocationInformationEPSConflictingFields              = errors.New("csLocationInformation: LocationInformationEPS excludes CellGlobalId, LAI, AgeOfLocationInformation, GeographicalInformation, GeodeticInformation and CurrentLocationRetrieved per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrRouteingNumberTBCDInvalid                              = errors.New("mnpInfoRes: RouteingNumber filler is permitted only in the final high nibble per 3GPP TS 29.002 V19.1.0 §17.7.8 TBCD-STRING")

	ErrSriSmResNodeIndicatorsMutuallyExclusive        = errors.New("sriSmRes: at most one network node indicator may be present per 3GPP TS 29.002 V19.1.0 §17.7.6")
	ErrSriSmResAdditionalNumbersSameType              = errors.New("sriSmRes: AdditionalNumber and ThirdNumber must contain different number types per 3GPP TS 29.002 V19.1.0 §17.7.6")
	ErrReportSMDeliveryStatusConflictingOutcomeFields = errors.New("reportSMDeliveryStatus: outcome indicators exclude the corresponding additional outcome and diagnostic, and IpSmGwIndicator excludes DeliveryOutcomeIndicator per 3GPP TS 29.002 V19.1.0 §17.7.6")
	ErrIscAdditionalDiagnosticWithoutPrimary          = errors.New("informServiceCentre: AdditionalAbsentSubscriberDiagnosticSM requires AbsentSubscriberDiagnosticSM per 3GPP TS 29.002 V19.1.0 §17.7.6")
	ErrLCSLocationInfoGPRSIndicatorWithDummyNode      = errors.New("lcsLocationInfo: GprsNodeIndicator must not be set with dummy NetworkNodeNumber 0 per 3GPP TS 29.002 V19.1.0 §17.7.13")
	ErrLCSSubscriberIdentityMissing                   = errors.New("lcs: at least one of IMSI or MSISDN is mandatory in ProvideSubscriberLocationArg and SubscriberLocationReportArg per 3GPP TS 29.002 V19.1.0 §17.7.13")
	ErrLCSDeferredReferenceNumberMissing              = errors.New("lcs: LcsReferenceNumber is required for activated/cancelled deferred PSL location and deferred SLR responses per 3GPP TS 29.002 V19.1.0 §17.7.13")
	ErrLCSClientNameDataCodingSchemeInvalid           = errors.New("lcsClientName: DataCodingScheme must be 0x0f (default alphabet) per 3GPP TS 29.002 V19.1.0 §17.7.13")
	ErrExtGeographicalInformationInvalid              = errors.New("lcs: ExtGeographicalInformation has an unsupported shape, incorrect shape length or coding per 3GPP TS 29.002 V19.1.0 §17.7.13 and 3GPP TS 23.032 V19.0.0 §7.3")
	ErrAddGeographicalInformationInvalid              = errors.New("lcs: AddGeographicalInformation has an undefined shape, incorrect shape length or coding per 3GPP TS 29.002 V19.1.0 §17.7.13 and 3GPP TS 23.032 V19.0.0 §7.3")
	ErrVelocityEstimateInvalid                        = errors.New("lcs: VelocityEstimate has an undefined velocity type, incorrect length or coding per 3GPP TS 29.002 V19.1.0 §17.7.13 and 3GPP TS 23.032 V19.0.0 §8")
	ErrSLRArgDeferredmtLrDataPresence                 = errors.New("subscriberLocationReportArg: DeferredmtLrData must be present if and only if LcsEvent is deferredmt-lrResponse per 3GPP TS 29.002 V19.1.0 §17.7.13")
	ErrDeferredmtLrDataLocationInfoRequiresRestart    = errors.New("deferredmt-lrData: LcsLocationInfo may be included only with TerminationCause mt-lrRestart per 3GPP TS 29.002 V19.1.0 §17.7.13")
	ErrSLRResRoutingIdentifiersMutuallyExclusive      = errors.New("subscriberLocationReportRes: NaESRK and NaESRD are mutually exclusive per 3GPP TS 29.002 V19.1.0 §17.7.13")

	ErrSMDeliveryFailureParameterMissing     = errors.New("sm-DeliveryFailure: mandatory parameter missing per 3GPP TS 29.002 V19.1.0 §§17.1.2, 17.6.6")
	ErrRoamingNotAllowedParameterMissing     = errors.New("roamingNotAllowed: mandatory parameter missing per 3GPP TS 29.002 V19.1.0 §17.1.2 and §17.6.6")
	ErrExtGeographicalInformationInvalidData = errors.New("lcs: received ExtGeographicalInformation is invalid data per 3GPP TS 29.002 V19.1.0 §17.7.13")
	ErrAddGeographicalInformationInvalidData = errors.New("lcs: received AddGeographicalInformation is invalid data without a valid ExtGeographicalInformation per 3GPP TS 29.002 V19.1.0 §17.7.13")
	ErrVelocityEstimateInvalidData           = errors.New("lcs: received VelocityEstimate has an invalid velocity type per 3GPP TS 29.002 V19.1.0 §17.7.13 and 3GPP TS 23.032 V19.0.0 §8.6")
	ErrSLRResRoutingIdentifiersReturnError   = errors.New("subscriberLocationReportRes: receipt of both NaESRK and NaESRD is treated as a return error per 3GPP TS 29.002 V19.1.0 §17.7.13")
	ErrLocationEstimateOneOctetWithoutAdd    = errors.New("lcs: a one-octet LocationEstimate is sent only beside AddLocationEstimate, or in a deferred PSL result, per 3GPP TS 29.002 V19.1.0 §17.7.13")
	ErrLocationEstimateShapeMismatch         = errors.New("lcs: a one-octet LocationEstimate beside AddLocationEstimate holds its type of shape per 3GPP TS 29.002 V19.1.0 §7.6.11.11")

	ErrReturnErrorParameterNil                              = errors.New("returnErrorParameter: nil argument is not permitted")
	ErrCallBarredParamNoAlternative                         = errors.New("callBarredParam: CHOICE has no alternative set")
	ErrCallBarredParamMultipleAlternatives                  = errors.New("callBarredParam: CHOICE has multiple alternatives set")
	ErrSystemFailureParamNoAlternative                      = errors.New("systemFailureParam: CHOICE has no alternative set")
	ErrSystemFailureParamMultipleAlternatives               = errors.New("systemFailureParam: CHOICE has multiple alternatives set")
	ErrExtensibleCallBarredParamMutuallyExclusiveIndicators = errors.New("extensibleCallBarredParam: unauthorisedMessageOriginator and anonymousCallRejection are mutually exclusive per 3GPP TS 29.002 V19.1.0 §17.7.7")
	ErrUnknownSubscriberDiagnosticInvalid                   = errors.New("unknownSubscriberDiagnostic: must be a defined value per 3GPP TS 29.002 V19.1.0 §17.7.7")
	ErrAdditionalNetworkResourceInvalid                     = errors.New("additionalNetworkResource: must be a defined value per 3GPP TS 29.002 V19.1.0 §17.7.8")
	ErrFailureCauseParamInvalid                             = errors.New("failureCauseParam: must be a defined value per 3GPP TS 29.002 V19.1.0 §17.7.7")
	ErrAbsentSubscriberReasonInvalid                        = errors.New("absentSubscriberReason: must be a defined value per 3GPP TS 29.002 V19.1.0 §17.7.7")
	ErrAdditionalRoamingNotAllowedCauseInvalid              = errors.New("additionalRoamingNotAllowedCause: must be a defined value per 3GPP TS 29.002 V19.1.0 §17.7.7")

	ErrCallBarredParamUnknownAlternative        = errors.New("callBarredParam: unknown CHOICE alternative")
	ErrInt64Overflow                            = errors.New("integer does not fit int64")
	ErrIntOverflow                              = errors.New("integer does not fit int")
	ErrIntegerMissing                           = errors.New("integer value is missing")
	ErrPdnGwIdentityAddressMissing              = errors.New("PdnGwIdentity has no address or name")
	ErrPdnGwIdentityIPv4AddressInvalidLength    = errors.New("PdnGwIdentity IPv4Address has invalid length")
	ErrPdnGwIdentityIPv6AddressInvalidLength    = errors.New("PdnGwIdentity IPv6Address has invalid length")
	ErrPsSubscriberStateUnknownAlternative      = errors.New("psSubscriberState: unknown CHOICE alternative")
	ErrAuthenticationSetListUnknownAlternative  = errors.New("authenticationSetList: unknown CHOICE alternative")
	ErrSmRpDaUnknownAlternative                 = errors.New("smRpDa: unknown CHOICE alternative")
	ErrSmRpOaUnknownAlternative                 = errors.New("smRpOa: unknown CHOICE alternative")
	ErrSubscriberStateUnknownAlternative        = errors.New("subscriberState: unknown CHOICE alternative")
	ErrSubscriberStateInvalid                   = errors.New("SubscriberState state is invalid")
	ErrSubscriberStateNotReachableReasonMissing = errors.New("SubscriberState NotReachableReason is missing")
	ErrSystemFailureParamUnknownAlternative     = errors.New("systemFailureParam: unknown CHOICE alternative")
	ErrTPDUDecodedNil                           = errors.New("TPDU decoder returned nil without an error")

	ErrNumberPortabilityStatusInvalid = errors.New("NumberPortabilityStatus must be a listed value")

	ErrAdditionalNumberUnknownAlternative                   = errors.New("additionalNumber: unknown CHOICE alternative")
	ErrExtBasicServiceCodeUnknownAlternative                = errors.New("extBasicServiceCode: unknown CHOICE alternative")
	ErrRoutingInfoUnknownAlternative                        = errors.New("routingInfo: unknown CHOICE alternative")
	ErrExtendedRoutingInfoUnknownAlternative                = errors.New("extendedRoutingInfo: unknown CHOICE alternative")
	ErrEpsInfoUnknownAlternative                            = errors.New("epsInfo: unknown CHOICE alternative")
	ErrServingNodeAddressUnknownAlternative                 = errors.New("servingNodeAddress: unknown CHOICE alternative")
	ErrSSSubscriptionOptionUnknownAlternative               = errors.New("ssSubscriptionOption: unknown CHOICE alternative")
	ErrExtSSInfoUnknownAlternative                          = errors.New("extSSInfo: unknown CHOICE alternative")
	ErrCancelLocationIdentityUnknownAlternative             = errors.New("cancelLocationIdentity: unknown CHOICE alternative")
	ErrAdditionalNumberNoAlternative                        = errors.New("additionalNumber: CHOICE has no alternative set")
	ErrAdditionalNumberMultipleAlternatives                 = errors.New("additionalNumber: CHOICE has multiple alternatives set")
	ErrExtBasicServiceCodeNoAlternative                     = errors.New("extBasicServiceCode: CHOICE has no alternative set")
	ErrExtBasicServiceCodeMultipleAlternatives              = errors.New("extBasicServiceCode: CHOICE has multiple alternatives set")
	ErrRoutingInfoNoAlternative                             = errors.New("routingInfo: CHOICE has no alternative set")
	ErrRoutingInfoMultipleAlternatives                      = errors.New("routingInfo: CHOICE has multiple alternatives set")
	ErrExtendedRoutingInfoNoAlternative                     = errors.New("extendedRoutingInfo: CHOICE has no alternative set")
	ErrExtendedRoutingInfoMultipleAlternatives              = errors.New("extendedRoutingInfo: CHOICE has multiple alternatives set")
	ErrEpsInfoNoAlternative                                 = errors.New("epsInfo: CHOICE has no alternative set")
	ErrEpsInfoMultipleAlternatives                          = errors.New("epsInfo: CHOICE has multiple alternatives set")
	ErrSmRpDaNoAlternative                                  = errors.New("smRpDa: CHOICE has no alternative set")
	ErrSmRpDaMultipleAlternatives                           = errors.New("smRpDa: CHOICE has multiple alternatives set")
	ErrSmRpOaNoAlternative                                  = errors.New("smRpOa: CHOICE has no alternative set")
	ErrSmRpOaMultipleAlternatives                           = errors.New("smRpOa: CHOICE has multiple alternatives set")
	ErrCellGlobalIdOrServiceAreaIdOrLAIUnknownAlternative   = errors.New("cellGlobalIdOrServiceAreaIdOrLAI: unknown CHOICE alternative")
	ErrCellGlobalIdOrServiceAreaIdOrLAIMultipleAlternatives = errors.New("cellGlobalIdOrServiceAreaIdOrLAI: CellGlobalId and LAI are alternatives of one CHOICE; set at most one")

	ErrSriMissingMSISDN              = errors.New("sri: MSISDN is empty")
	ErrSriMissingGmscOrGsmSCFAddress = errors.New("sri: GmscOrGsmSCFAddress is empty")
	ErrSriInvalidSupportedCCBSPhase  = errors.New("sri: SupportedCCBSPhase must be 1; 3GPP TS 29.002 V19.1.0 §17.7.3 reserves 2..127, which a receiver maps to 1")
	// ErrISTSupportIndicatorInvalid and ErrUnavailabilityCauseInvalid: the
	// encoder sends only the listed values. Both types are extensible: the
	// decoder maps an IST-SupportIndicator above 1 to istCommandSupported
	// (3GPP TS 29.002 V19.1.0 §17.7.1) and keeps any other unlisted value
	// (§17.1.4).
	ErrISTSupportIndicatorInvalid = errors.New("istSupportIndicator: must be basicISTSupported(0) or istCommandSupported(1); a receiver maps values above 1 to istCommandSupported per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrUnavailabilityCauseInvalid = errors.New("unavailabilityCause: must be 1..6 per 3GPP TS 29.002 V19.1.0 §17.7.3 (extensible enum: unknown values preserved on decode)")

	// A selected CHOICE alternative whose address carries no digits would
	// select nothing in the public type.
	ErrAdditionalNumberMscNumberDecodedEmpty  = errors.New("additionalNumber: present wire msc-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrAdditionalNumberSgsnNumberDecodedEmpty = errors.New("additionalNumber: present wire sgsn-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrRoutingInfoRoamingNumberDecodedEmpty   = errors.New("routingInfo: present wire roamingNumber decoded to empty digits; presence cannot round-trip through string-based API")

	ErrSriSmMissingSipUriB = errors.New("sriSm: CorrelationID.SipUriB is mandatory but empty")

	// ErrExtProtocolIDInvalid: the encoder sends only ets-300356 (1); the
	// decoder ignores an Ext-ExternalSignalInfo with any other value per
	// 3GPP TS 29.002 V19.1.0 §17.7.8.
	ErrExtProtocolIDInvalid = errors.New("extExternalSignalInfo: ExtProtocolID must be ets-300356(1); a receiver ignores the whole Ext-ExternalSignalInfo with any other value per 3GPP TS 29.002 V19.1.0 §17.7.8")

	// ErrProtocolIDReserved is returned by Marshal for ProtocolID gsm-BSSMAP
	// (3). 3GPP TS 29.002 V19.1.0 §17.7.8 ProtocolId: "Value 3 is reserved
	// and must not be used". The value is listed, so Parse keeps it.
	ErrProtocolIDReserved = errors.New("externalSignalInfo: ProtocolID gsm-BSSMAP(3) is reserved and must not be used per 3GPP TS 29.002 V19.1.0 §17.7.8")

	ErrNilArgument                  = errors.New("nil MAP argument")
	ErrMoFsmAddresses               = errors.New("moFsm: expected service centre destination and MSISDN originator")
	ErrMtFsmAddresses               = errors.New("mtFsm: expected IMSI or LMSI destination and service centre originator, or both addresses omitted")
	ErrCorrelationIDFields          = errors.New("correlationID: fields inconsistent with SMS operation")
	ErrMoFsmCorrelationOutcome      = errors.New("moFsm: correlation requires an unsuccessful delivery outcome")
	ErrMtFsmMissingSmsGmscAddress   = errors.New("mtFsm: maximum retransmission time requires SMS-GMSC address")
	ErrMtFsmInvalidSmsGmscAddress   = errors.New("mtFsm: SMS-GMSC address must contain 1 to 15 decimal digits")
	ErrAscConflictingInterfaces     = errors.New("alertServiceCentre: mixed HLR and serving node fields")
	ErrSingleAttemptDeliveryOutcome = errors.New("reportSMDeliveryStatus: single attempt requires unsuccessful delivery")
	ErrMSISDNInvalid                = errors.New("MSISDN must contain 1 to 15 decimal digits")
	ErrSaiAdditionalVectorsNode     = errors.New("sendAuthenticationInfo: additional vectors require a combined MME/SGSN")
	ErrSaiMissingAdditionalVectors  = errors.New("sendAuthenticationInfo: combined MME/SGSN or EPS indicator requires an additional vector count")
	ErrSaiBsfVectorCount            = errors.New("sendAuthenticationInfo: BSF may request only one vector")
	ErrUSSDArgumentFields           = errors.New("ussd: MSISDN is for operation 59 only and alerting pattern is for operations 60 and 61 only")
	ErrAreaIdentificationLength     = errors.New("area: identification length does not match area type")
	ErrAreaCountryCodeFiller        = errors.New("area: country code requires a high filler nibble in octet 2")
	ErrLCSMissingAdditionalNumber   = errors.New("additional LCS capability sets or V-GMLC address require an additional number")
	ErrSAIPresentWithoutSAI         = errors.New("sai-Present requires a seven-octet service area identity")

	ErrMtFsmUnexpectedTPDUType = errors.New("mtFsm: unexpected TPDU type")
	ErrMoFsmUnexpectedTPDUType = errors.New("moFsm: unexpected TPDU type")

	ErrSuperChargerInfoNoAlternative        = errors.New("superChargerInfo: CHOICE has no alternative set")
	ErrSuperChargerInfoMultipleAlternatives = errors.New("superChargerInfo: CHOICE has multiple alternatives set")
	ErrSuperChargerInfoUnknownAlternative   = errors.New("superChargerInfo: unknown CHOICE alternative")

	ErrPsSubscriberStateNoAlternative        = errors.New("psSubscriberState: CHOICE has no alternative set")
	ErrPsSubscriberStateMultipleAlternatives = errors.New("psSubscriberState: CHOICE has multiple alternatives set")

	// ErrAddressNatureInvalid is returned for an unassigned sender nature
	// (bits 7..5 of AddressString, 3GPP TS 29.002 V19.1.0 §17.7.8).
	ErrAddressNatureInvalid = errors.New("address: nature of address must be 0x00, 0x10, 0x20, 0x30, 0x40 or 0x60 per 3GPP TS 29.002 V19.1.0 §17.7.8")
	// ErrAddressPlanInvalid rejects unassigned numbering plans (TS 29.002 §17.7.8).
	ErrAddressPlanInvalid = errors.New("address: numbering plan must be 0, 1, 3, 4, 6, 8 or 9 per 3GPP TS 29.002 V19.1.0 §17.7.8")

	// ErrIscStoredMSISDNDecodedEmpty is returned when a wire storedMSISDN
	// carries no digits: StoredMSISDN "" means absent, so the field could not
	// round-trip.
	ErrIscStoredMSISDNDecodedEmpty = errors.New("informServiceCentre: present wire storedMSISDN decoded to empty digits; presence cannot round-trip through string-based API")

	// A present OPTIONAL address that holds only its nature/plan octet (or
	// filler) has no digits. The public field uses "" for absent, so the
	// address could not round-trip and is rejected on decode.
	ErrAscNewSGSNNumberDecodedEmpty                    = errors.New("alertServiceCentre: present wire newSGSN-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrAscNewMMENumberDecodedEmpty                     = errors.New("alertServiceCentre: present wire newMME-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrAscNewMSCNumberDecodedEmpty                     = errors.New("alertServiceCentre: present wire newMSC-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrCancelLocNewMSCNumberDecodedEmpty               = errors.New("cancelLocation: present wire newMSC-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrCancelLocNewVLRNumberDecodedEmpty               = errors.New("cancelLocation: present wire newVLR-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrExtForwFeatureForwardedToNumberDecodedEmpty     = errors.New("extForwFeature: present wire forwardedToNumber decoded to empty digits; presence cannot round-trip through string-based API")
	ErrExtForwFeatureLongForwardedToNumberDecodedEmpty = errors.New("extForwFeature: present wire longForwardedToNumber decoded to empty digits; presence cannot round-trip through string-based API")
	ErrForwardingDataForwardedToNumberDecodedEmpty     = errors.New("forwardingData: present wire forwardedToNumber decoded to empty digits; presence cannot round-trip through string-based API")
	ErrForwardingDataLongForwardedToNumberDecodedEmpty = errors.New("forwardingData: present wire longForwardedToNumber decoded to empty digits; presence cannot round-trip through string-based API")
	ErrSriSmResSmsf3gppNumberDecodedEmpty              = errors.New("sriSmRes: present wire smsf-3gpp-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrSriSmResSmsfNon3gppNumberDecodedEmpty           = errors.New("sriSmRes: present wire smsf-non-3gpp-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrPurgeMSVlrNumberDecodedEmpty                    = errors.New("purgeMS: present wire vlr-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrPurgeMSSgsnNumberDecodedEmpty                   = errors.New("purgeMS: present wire sgsn-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrMnpInfoResMSISDNDecodedEmpty                    = errors.New("mnpInfoRes: present wire msisdn decoded to empty digits; presence cannot round-trip through string-based API")
	ErrUpdateGprsLocationMmeNumberForMTSMSDecodedEmpty = errors.New("updateGprsLocation: present wire mmeNumberforMTSMS decoded to empty digits; presence cannot round-trip through string-based API")
	ErrSriResVmscAddressDecodedEmpty                   = errors.New("sriRes: present wire vmsc-Address decoded to empty digits; presence cannot round-trip through string-based API")
	ErrSriResMSISDNDecodedEmpty                        = errors.New("sriRes: present wire msisdn decoded to empty digits; presence cannot round-trip through string-based API")
	ErrLocationInformationVlrNumberDecodedEmpty        = errors.New("locationInformation: present wire vlr-number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrLocationInformationMscNumberDecodedEmpty        = errors.New("locationInformation: present wire msc-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrLocationInformationGPRSSgsnNumberDecodedEmpty   = errors.New("locationInformationGPRS: present wire sgsn-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrMtFsmSmsGmscAddressDecodedEmpty                 = errors.New("mtFsm: present wire smsGmscAddress decoded to empty digits; presence cannot round-trip through string-based API")
	ErrIsdSgsnNumberDecodedEmpty                       = errors.New("insertSubscriberDataArg: present wire sgsn-Number decoded to empty digits; presence cannot round-trip through string-based API")
	ErrIsdAdditionalMSISDNDecodedEmpty                 = errors.New("insertSubscriberDataArg: present wire additionalMSISDN decoded to empty digits; presence cannot round-trip through string-based API")
	ErrEPSSubscriptionDataStnSrDecodedEmpty            = errors.New("epsSubscriptionData: present wire stn-sr decoded to empty digits; presence cannot round-trip through string-based API")
	ErrLCSClientExternalIDExternalAddressDecodedEmpty  = errors.New("lcsClientExternalID: present wire externalAddress decoded to empty digits; presence cannot round-trip through string-based API")

	ErrAscMissingMSISDN               = errors.New("alertServiceCentre: MSISDN is empty")
	ErrAscMissingServiceCentreAddress = errors.New("alertServiceCentre: ServiceCentreAddress is empty")

	ErrUpdateLocationMissingMscNumber        = errors.New("updateLocation: MscNumber is empty")
	ErrUpdateLocationMissingVlrNumber        = errors.New("updateLocation: VlrNumber is empty")
	ErrUpdateLocationResMissingHlrNumber     = errors.New("updateLocationRes: HlrNumber is empty")
	ErrUpdateGprsLocationMissingSgsnNumber   = errors.New("updateGprsLocation: SgsnNumber is mandatory and must be non-empty")
	ErrUpdateGprsLocationResMissingHlrNumber = errors.New("updateGprsLocationRes: HlrNumber is mandatory and must be non-empty")

	// ErrUsedRATTypeInvalid, ErrUESRVCCCapabilityInvalid and
	// ErrSMSRegisterRequestInvalid: the encoder sends only the listed
	// values; the decoder keeps any other (the types are extensible, 3GPP TS
	// 29.002 V19.1.0 §17.1.4, and §17.7.1 gives no exception handling).
	ErrUsedRATTypeInvalid        = errors.New("usedRAT-Type: must be utran(0), geran(1), gan(2), i-hspa-evolution(3), e-utran(4) or nb-iot(5) per 3GPP TS 29.002 V19.1.0 §17.7.1 (extensible enum: unknown values preserved on decode)")
	ErrUESRVCCCapabilityInvalid  = errors.New("updateGprsLocation: UeSrvccCapability must be ue-srvcc-not-supported(0) or ue-srvcc-supported(1) per 3GPP TS 29.002 V19.1.0 §17.7.1 (extensible enum: unknown values preserved on decode)")
	ErrSMSRegisterRequestInvalid = errors.New("updateGprsLocation: SmsRegisterRequest must be sms-registration-required(0), sms-registration-not-preferred(1) or no-preference(2) per 3GPP TS 29.002 V19.1.0 §17.7.1 (extensible enum: unknown values preserved on decode)")

	ErrSmRpDaServiceCentreAddressDADecodedEmpty = errors.New("smRpDa: present wire serviceCentreAddressDA decoded to empty digits; presence cannot round-trip through string-based API")
	ErrSmRpDaLMSIDecodedEmpty                   = errors.New("smRpDa: present wire LMSI has no octets; presence cannot round-trip through HexBytes")
	ErrSmRpOaMSISDNDecodedEmpty                 = errors.New("smRpOa: present wire MSISDN decoded to empty digits; presence cannot round-trip through string-based API")
	ErrSmRpOaServiceCentreAddressOADecodedEmpty = errors.New("smRpOa: present wire serviceCentreAddressOA decoded to empty digits; presence cannot round-trip through string-based API")

	ErrSriSmMissingMSISDN               = errors.New("sriSm: MSISDN is empty")
	ErrSriSmMissingServiceCentreAddress = errors.New("sriSm: ServiceCentreAddress is empty")
	ErrSriSmInvalidSmRpSmea             = errors.New("sriSm: invalid SM-RP-SMEA address")
	ErrSriSmInvalidSmRpMti              = errors.New("sriSm: SmRpMti must be 0 (SMS Deliver) or 1 (SMS Status Report); 3GPP TS 29.002 V19.1.0 §17.7.6 reserves 2..10, which a receiver discards")
	ErrSriSmResMissingNetworkNodeNumber = errors.New("sriSmRes: LocationInfoWithLMSI.NetworkNodeNumber is empty")

	// ErrSMDeliveryNotIntendedInvalid: the encoder sends only the listed
	// values; the decoder keeps any other (the type is extensible, 3GPP TS
	// 29.002 V19.1.0 §17.1.4, and §17.7.6 gives no exception handling).
	ErrSMDeliveryNotIntendedInvalid = errors.New("sriSm: SmDeliveryNotIntended must be onlyIMSI-requested(0) or onlyMCC-MNC-requested(1) per 3GPP TS 29.002 V19.1.0 §17.7.6 (extensible enum: unknown values preserved on decode)")

	ErrAuthenticationSetListMultipleAlternatives = errors.New("authenticationSetList: CHOICE has multiple alternatives set")
	ErrAuthenticationSetListNoAlternative        = errors.New("authenticationSetList: CHOICE has no alternative set")
	// Sender accepts defined values; receivers map 6..15 to vlr and values above 17 to sgsn (3GPP TS 29.002 V19.1.0 §17.7.1).
	ErrSaiInvalidRequestingNodeType = errors.New("sai: RequestingNodeType must be one of vlr(0), sgsn(1), s-cscf(2), bsf(3), gan-aaa-server(4), wlan-aaa-server(5), mme(16), mme-sgsn(17)")

	ErrCancelLocationIdentityNoAlternative        = errors.New("cancelLocationIdentity: CHOICE has no alternative set")
	ErrCancelLocationIdentityMultipleAlternatives = errors.New("cancelLocationIdentity: CHOICE has multiple alternatives set")
	// Sender accepts only defined values (3GPP TS 29.002 V19.1.0 §17.7.1).
	ErrCancelLocInvalidCancellationType = errors.New("cancelLocation: CancellationType must be one of updateProcedure(0), subscriptionWithdraw(1), initialAttachProcedure(2) (extensible enum: unknown values preserved on decode)")
	// Sender accepts only defined values; receivers preserve unknown extensions (3GPP TS 29.002 V19.1.0 §17.1.4).
	ErrCancelLocInvalidTypeOfUpdate       = errors.New("cancelLocation: TypeOfUpdate must be one of sgsn-change(0), mme-change(1) (extensible enum: unknown values preserved on decode)")
	ErrCancelLocTypeOfUpdateNotApplicable = errors.New("cancelLocation: TypeOfUpdate is only valid when CancellationType is updateProcedure or initialAttachProcedure")
	ErrCancelLocMtrfBothSet               = errors.New("cancelLocation: MtrfSupportedAndAuthorized and MtrfSupportedAndNotAuthorized are mutually exclusive")

	ErrCamelInvalidOTriggerPoint             = errors.New("camel: O-BcsmTriggerDetectionPoint must be collectedInfo(2) or routeSelectFailure(4)")
	ErrCamelInvalidTTriggerPoint             = errors.New("camel: T-BcsmTriggerDetectionPoint must be termAttemptAuthorized(12), tBusy(13), or tNoAnswer(14)")
	ErrCamelInvalidDefaultCallHandling       = errors.New("camel: DefaultCallHandling must be continueCall(0) or releaseCall(1)")
	ErrCamelMissingGsmSCFAddress             = errors.New("camel: GsmSCFAddress is mandatory and must be non-empty")
	ErrCamelMissingDialledNumber             = errors.New("camel: DialledNumber is mandatory on DPAnalysedInfoCriterium")
	ErrCamelInvalidCauseValue                = errors.New("camel: CauseValue must be 0..127")
	ErrCamelMissingDestinationNumber         = errors.New("camel: DestinationNumberList entry must have non-empty Digits")
	ErrCamelMissingDestinationNumberCriteria = errors.New("camel: DestinationNumberCriteria requires at least one of DestinationNumberList or DestinationNumberLengthList")
	ErrCamelInvalidSMSTriggerDetectionPoint  = errors.New("camel: SmsTriggerDetectionPoint must be sms-CollectedInfo(1) in an MO-SMS-CSI and sms-DeliveryRequest(2) in an MT-SMS-CSI or MT-smsCAMELTDP-Criteria; a receiver ignores any other entry per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrCamelInvalidDefaultSMSHandling        = errors.New("camel: DefaultSMSHandling must be continueTransaction(0) or releaseTransaction(1)")
	ErrCamelInvalidMTSMSTPDUType             = errors.New("camel: MT-SMS-TPDU-Type must be sms-DELIVER(0) or sms-STATUS-REPORT(2); sms-SUBMIT-REPORT(1) is not used in CAMEL phase 4 per 3GPP TS 29.002 V19.1.0 §17.7.1")
	// ErrCamelDuplicateTriggerDetectionPoint is returned when an
	// O-BcsmCamelTDPDataList, T-BcsmCamelTDPDataList, SMS-CAMEL-TDP-DataList
	// or GPRS-CamelTDPDataList holds two entries with the same trigger
	// detection point during Marshal (3GPP TS 29.002 V19.1.0 §17.7.1).
	// Parse retains repeated entries after explicit ignore rules.
	ErrCamelDuplicateTriggerDetectionPoint = errors.New("camel: a CAMEL TDP data list shall not contain more than one instance with the same trigger detection point per 3GPP TS 29.002 V19.1.0 §17.7.1")
	// ErrCamelDCSICapabilityHandlingWithoutList is returned by Marshal when a D-CSI
	// carries camelCapabilityHandling without dp-AnalysedInfoCriteriaList.
	// Only an unsegmented D-CSI or its first segment carries
	// camelCapabilityHandling, and both carry the list (3GPP TS 29.002
	// V19.1.0 §17.7.1 D-CSI).
	ErrCamelDCSICapabilityHandlingWithoutList = errors.New("camel: a D-CSI with CamelCapabilityHandling must carry a non-empty DPAnalysedInfoCriteriaList; only subsequent segments, which have no CamelCapabilityHandling, may omit it per 3GPP TS 29.002 V19.1.0 §17.7.1")
	// ErrSSEventUnlisted and ErrSSCSICCBSToVLR: an SS-CSI sent to the VLR
	// carries ectSS-Code, multiPTYSS-Code or cdSS-Code only; the receiver
	// ignores other codes and the VLR discards ccbs (3GPP TS 29.002 V19.1.0
	// §17.7.1 SS-EventList).
	ErrSSEventUnlisted = errors.New("ssCSI: SsEventList entry must be ectSS-Code (0x31), multiPTYSS-Code (0x51), cdSS-Code (0x24) or ccbsSS-Code (0x44); all other SS codes shall be ignored per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrSSCSICCBSToVLR  = errors.New("ssCSI: an SS-CSI sent to the VLR shall not contain a marking for ccbs, which the VLR discards, per 3GPP TS 29.002 V19.1.0 §17.7.1")

	// Ext-SS-Info CHOICE / nested SEQUENCE validation
	ErrExtSSInfoNoAlternative                   = errors.New("extSSInfo: exactly one of ForwardingInfo, CallBarringInfo, CugInfo, SsData, EmlppInfo must be set")
	ErrExtSSInfoMultipleAlternatives            = errors.New("extSSInfo: only one of ForwardingInfo, CallBarringInfo, CugInfo, SsData, EmlppInfo may be set")
	ErrSSSubscriptionOptionNoAlternative        = errors.New("ssSubscriptionOption: CHOICE requires exactly one of CliRestriction or Override")
	ErrSSSubscriptionOptionMultipleAlternatives = errors.New("ssSubscriptionOption: CHOICE may only have one of CliRestriction or Override set")
	ErrEMLPPPriorityOutOfRange                  = errors.New("EMLPP priority: values 7..15 are spare per 3GPP TS 29.002 V19.1.0 §17.7.8 EMLPP-Priority")
	// ErrNoReplyConditionTimeOutOfRange is returned when an Ext-ForwFeature
	// NoReplyConditionTime lies outside 5..30, the only values a sender uses
	// (3GPP TS 29.002 V19.1.0 §17.7.1 Ext-NoRepCondTime).
	ErrNoReplyConditionTimeOutOfRange = errors.New("extSSInfo: NoReplyConditionTime must be 5..30 per 3GPP TS 29.002 V19.1.0 §17.7.1 Ext-NoRepCondTime (values 1..4 and 31..100 are reserved and are mapped to 5 and 30 on decode)")

	ErrODBDataMissingGeneralData = errors.New("odbData: OdbGeneralData is mandatory and must be non-nil")
	ErrGroupIdMissingWithoutLong = errors.New("voiceGroupCallData/voiceBroadcastData: GroupId must contain digits when LongGroupId is absent")
	ErrGroupIdFillerRequired     = errors.New("voiceGroupCallData/voiceBroadcastData: when LongGroupId is present, GroupId must be empty (sent as six TBCD fillers) per TS 29.002")
	ErrLongGroupIdDecodedEmpty   = errors.New("voiceGroupCallData/voiceBroadcastData: present wire LongGroupId holds no digits; presence cannot round-trip through the string-based API")

	ErrExtQoSHierarchyViolated            = errors.New("PDP-Context/PDP-ContextInfo: each QoS extension requires its immediate predecessor per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrExtPDPAddressWithoutPDPAddress     = errors.New("PDP-Context/PDP-ContextInfo: ExtPdpAddress may be present only if PdpAddress is present per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrGPRSSubscriptionDataMissingList    = errors.New("gprsSubscriptionData: GprsDataList is mandatory and must contain at least one entry")
	ErrAMBRBandwidthOutOfRange            = errors.New("ambr: bandwidth fields must be non-negative")
	ErrAPNConfigurationProfileMissingList = errors.New("apnConfigurationProfile: EpsDataList is mandatory and must contain at least one entry")

	ErrGMLCRestrictionInvalid      = errors.New("externalClient: GmlcRestriction must be gmlcList(0) or homeCountry(1)")
	ErrNotificationToMSUserInvalid = errors.New("notificationToMSUser: must be 0..3 per 3GPP TS 29.002 V19.1.0 §17.7.1")
	// Sender accepts only defined values; receivers preserve unknown extensions (3GPP TS 29.002 V19.1.0 §17.1.4).
	ErrLCSClientInternalIDInvalid = errors.New("lcsClientInternalID: LCSClientInternalID must be 0..4 per 3GPP TS 29.002 V19.1.0 §17.7.8 (extensible enum: unknown values preserved on decode)")
	ErrGMLCListEntryEmpty         = errors.New("gmlcList: entry must carry digits, on encode and decode")

	// ErrLCSAddPrivacyExceptionListNotAllowed: "add-lcs-PrivacyExceptionList
	// may be sent only if lcs-PrivacyExceptionList is present and contains four
	// instances of LCS-PrivacyClass" (3GPP TS 29.002 V19.1.0 §17.7.1). Marshal
	// rejects it otherwise; Parse discards it, as the clause requires.
	ErrLCSAddPrivacyExceptionListNotAllowed = errors.New("lcsInformation: AddLcsPrivacyExceptionList requires LcsPrivacyExceptionList with four LCS-PrivacyClass entries per 3GPP TS 29.002 V19.1.0 §17.7.1")
	// ErrLCSPrivacyClassDuplicateSSCode: "If an LCS-PrivacyClass is received
	// both in lcs-PrivacyExceptionList and in add-lcs-PrivacyExceptionList
	// with the same SS-Code, then the error unexpected data value shall be
	// returned" (3GPP TS 29.002 V19.1.0 §17.7.1). Marshal and Parse reject it.
	ErrLCSPrivacyClassDuplicateSSCode = errors.New("lcsInformation: an SS-Code appears in both LcsPrivacyExceptionList and AddLcsPrivacyExceptionList per 3GPP TS 29.002 V19.1.0 §17.7.1")

	ErrIsdArgNil = errors.New("insertSubscriberDataArg: argument must not be nil")
	// ErrNetworkAccessModeInvalid: the encoder sends only the listed values;
	// the decoder discards any other per 3GPP TS 29.002 V19.1.0 §17.7.1.
	ErrNetworkAccessModeInvalid = errors.New("insertSubscriberDataArg: NetworkAccessMode must be packetAndCircuit(0), onlyCircuit(1) or onlyPacket(2); a receiver discards any other value per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrIsdResNil                = errors.New("insertSubscriberDataRes: argument must not be nil")
	ErrIsdMSISDNDecodedEmpty    = errors.New("insertSubscriberDataArg: present wire ISDN-AddressString decoded to empty digits; presence cannot round-trip through string-based API")

	ErrDefaultGPRSHandlingInvalid        = errors.New("gprsCamelTDPData: DefaultSessionHandling encoder requires continueTransaction(0) or releaseTransaction(1); decoder applies spec exception clause 3GPP TS 29.002 V19.1.0 §17.7.1 (values 2..31 → continueTransaction; >31 → releaseTransaction)")
	ErrGPRSTriggerDetectionPointInvalid  = errors.New("gprsCamelTDPData: GprsTriggerDetectionPoint must be attach(1), attachChangeOfPosition(2), pdp-ContextEstablishment(11), pdp-ContextEstablishmentAcknowledgement(12) or pdp-ContextChangeOfPosition(14); a receiver ignores any other entry per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrCamelCapabilityHandlingOutOfRange = errors.New("camel: CamelCapabilityHandling must be 1..4 (CAMEL phases 1 to 4) when set; the decoder treats received values above 4 as phase 4 per 3GPP TS 29.002 V19.1.0 §17.7.1")

	// ErrMCSIMMCodeInvalid and ErrMGCSIMMCodeInvalid: an M-CSI, sent to the
	// VLR, carries the CS domain MM-Codes and an MG-CSI, sent to the SGSN,
	// the PS domain ones; the receiver ignores any other (3GPP TS 29.002
	// V19.1.0 §17.7.1 MM-Code).
	ErrMCSIMMCodeInvalid  = errors.New("mCSI: MobilityTriggers entry must be a CS domain MM-Code (0x00 to 0x04); the MSC ignores any other per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrMGCSIMMCodeInvalid = errors.New("mgCSI: MobilityTriggers entry must be a PS domain MM-Code (0x80 to 0x86); the SGSN ignores any other per 3GPP TS 29.002 V19.1.0 §17.7.1")

	// Sender accepts only defined values; 3GPP TS 29.002 V19.1.0 §17.7.13 specifies receiver rejection of unknown values.
	ErrLocationEstimateTypeInvalid = errors.New("locationType: LocationEstimateType must be 0..5 per 3GPP TS 29.002 V19.1.0 §17.7.13 (a receiver rejects unknown values: ErrLocationEstimateTypeUnrecognized)")
	// ErrLocationEstimateTypeUnrecognized is returned by Parse for a
	// ProvideSubscriberLocation-Arg whose LocationEstimateType is not a
	// listed value. 3GPP TS 29.002 V19.1.0 §17.7.13: such an argument "shall
	// be rejected by the receiver with a return error cause of unexpected
	// data value".
	ErrLocationEstimateTypeUnrecognized = errors.New("locationType: unrecognized LocationEstimateType; the ProvideSubscriberLocation-Arg is rejected with unexpected data value per 3GPP TS 29.002 V19.1.0 §17.7.13")
	// ErrDeferredLocationEventTypeUnrecognized is returned by Parse for a
	// ProvideSubscriberLocation-Arg whose DeferredLocationEventType sets a
	// bit other than msAvailable(0) to periodicLDR(4). 3GPP TS 29.002
	// V19.1.0 §17.7.13: "a ProvideSubscriberLocation-Arg containing other
	// values than listed above in DeferredLocationEventType shall be rejected
	// by the receiver with a return error cause of unexpected data value".
	ErrDeferredLocationEventTypeUnrecognized = errors.New("locationType: DeferredLocationEventType sets a bit other than msAvailable(0) to periodicLDR(4); the ProvideSubscriberLocation-Arg is rejected with unexpected data value per 3GPP TS 29.002 V19.1.0 §17.7.13")
	// Sender accepts only defined values; 3GPP TS 29.002 V19.1.0 §17.7.13 gives conditional receiver handling of unknown values.
	ErrLCSClientTypeInvalid = errors.New("lcsClientID: LcsClientType must be 0..3 per 3GPP TS 29.002 V19.1.0 §17.7.13 (a receiver keeps an unknown value only under privacyOverride: ErrLCSClientTypeUnrecognized)")
	// ErrLCSClientTypeUnrecognized is returned by Parse for an LCS-ClientID
	// whose LCSClientType is not a listed value, unless the
	// ProvideSubscriberLocation-Arg carrying it has privacyOverride. 3GPP TS
	// 29.002 V19.1.0 §17.7.13: "unrecognized values may be ignored if the LCS
	// client uses the privacy override
	// otherwise, an unrecognized value shall be treated as unexpected data by a receiver
	// a return error shall then be returned if received in a MAP invoke".
	ErrLCSClientTypeUnrecognized = errors.New("lcsClientID: unrecognized LcsClientType without privacy override; the invoke is rejected with unexpected data value per 3GPP TS 29.002 V19.1.0 §17.7.13")
	// Sender accepts only defined values; receivers preserve unknown extensions (3GPP TS 29.002 V19.1.0 §17.1.4).
	ErrLCSFormatIndicatorInvalid = errors.New("lcsClientName/lcsRequestorID: LCSFormatIndicator must be 0..4 per 3GPP TS 29.002 V19.1.0 §17.7.13 (extensible enum: unknown values preserved on decode)")
	// Sender accepts only defined values; 3GPP TS 29.002 V19.1.0 §17.7.13 specifies receiver rejection of unknown values.
	ErrPrivacyCheckRelatedActionInvalid = errors.New("lcsPrivacyCheck: PrivacyCheckRelatedAction must be 0..4 per 3GPP TS 29.002 V19.1.0 §17.7.13 (a receiver rejects unknown values: ErrPrivacyCheckRelatedActionUnrecognized)")
	// ErrPrivacyCheckRelatedActionUnrecognized is returned by Parse for a
	// ProvideSubscriberLocation-Arg whose LCS-PrivacyCheck holds a
	// PrivacyCheckRelatedAction that is not a listed value. 3GPP TS 29.002
	// V19.1.0 §17.7.13: such an argument "shall be rejected by the receiver
	// with a return error cause of unexpected data value".
	ErrPrivacyCheckRelatedActionUnrecognized = errors.New("lcsPrivacyCheck: unrecognized PrivacyCheckRelatedAction; the ProvideSubscriberLocation-Arg is rejected with unexpected data value per 3GPP TS 29.002 V19.1.0 §17.7.13")
	// Sender accepts only defined values; receivers preserve unknown extensions (3GPP TS 29.002 V19.1.0 §17.1.4).
	ErrAccuracyFulfilmentIndicatorInvalid = errors.New("psl: AccuracyFulfilmentIndicator must be 0..1 per 3GPP TS 29.002 V19.1.0 §17.7.13 (extensible enum: unknown values preserved on decode)")
	// Sender accepts only defined values; receivers map unknown values to delaytolerant (3GPP TS 29.002 V19.1.0 §17.7.13).
	// ErrLCSQoSClassInvalid: the encoder sends only bestEffort(0) or
	// assured(1); the decoder treats any other value as bestEffort per 3GPP
	// TS 29.002 V19.1.0 §17.7.13 LCS-QoS-Class.
	ErrLCSQoSClassInvalid                           = errors.New("lcsQoS: LcsQosClass must be bestEffort(0) or assured(1); a receiver treats an unrecognized value as bestEffort per 3GPP TS 29.002 V19.1.0 §17.7.13")
	ErrResponseTimeCategoryInvalid                  = errors.New("responseTime: ResponseTimeCategory encoder requires lowdelay(0) or delaytolerant(1); decoder applies spec exception clause 3GPP TS 29.002 V19.1.0 §17.7.13 (unrecognized values → delaytolerant)")
	ErrHorizontalAccuracyReservedBit                = errors.New("lcsQoS: HorizontalAccuracy bit 8 must be 0 per 3GPP TS 29.002 V19.1.0 §17.7.13 (only the low 7 bits encode the uncertainty code per TS 23.032)")
	ErrVerticalAccuracyReservedBit                  = errors.New("lcsQoS: VerticalAccuracy bit 8 must be 0 per 3GPP TS 29.002 V19.1.0 §17.7.13 (only the low 7 bits encode the vertical uncertainty code per TS 23.032)")
	ErrLCSClientIDDialedByMSDecodedEmpty            = errors.New("lcsClientID: present wire LcsClientDialedByMS decoded to empty digits; presence cannot round-trip through string-based API")
	ErrLCSClientIDDialedByMSNaturePlanWithoutDigits = errors.New("lcsClientID: LcsClientDialedByMSNature/Plan must not be set when LcsClientDialedByMS digits are empty")
	// ErrLCSPriorityInvalid: the encoder sends only 0 (highest) or 1
	// (normal); the decoder treats any other value as 1 per 3GPP TS 29.002
	// V19.1.0 §17.7.13 LCS-Priority.
	ErrLCSPriorityInvalid = errors.New("lcsPriority: must be 0 (highest priority) or 1 (normal priority); a receiver treats all other values as 1 per 3GPP TS 29.002 V19.1.0 §17.7.13")

	// Sender accepts only defined values; receivers preserve unknown extensions (3GPP TS 29.002 V19.1.0 §17.1.4).
	ErrAreaTypeInvalid = errors.New("area: AreaType must be 0..5 per 3GPP TS 29.002 V19.1.0 §17.7.13 (extensible enum: unknown values preserved on decode)")
	// Sender accepts only defined values; receivers preserve unknown extensions (3GPP TS 29.002 V19.1.0 §17.1.4).
	ErrOccurrenceInfoInvalid      = errors.New("areaEventInfo: OccurrenceInfo must be 0..1 per 3GPP TS 29.002 V19.1.0 §17.7.13 (extensible enum: unknown values preserved on decode)")
	ErrPeriodicLDRProductExceeded = errors.New("periodicLDRInfo: ReportingInterval × ReportingAmount must not exceed 8639999 (99d 23h 59m 59s) per 3GPP TS 29.002 V19.1.0 §17.7.13")
	// Sender accepts only defined values; receivers preserve unknown extensions (3GPP TS 29.002 V19.1.0 §17.1.4).
	ErrRANTechnologyInvalid                     = errors.New("reportingPLMN: RanTechnology must be 0..1 per 3GPP TS 29.002 V19.1.0 §17.7.13 (extensible enum: unknown values preserved on decode)")
	ErrTerminationCauseInvalid                  = errors.New("deferredmt-lrData: TerminationCause must be 0..9; the decoder treats unrecognized values as errorundefined(1) per 3GPP TS 29.002 V19.1.0 §17.7.13")
	ErrServingNodeAddressMultipleAlternatives   = errors.New("servingNodeAddress: CHOICE has multiple alternatives set; pick exactly one of MscNumber, SgsnNumber, or MmeNumber")
	ErrServingNodeAddressNoAlternative          = errors.New("servingNodeAddress: CHOICE has no alternative set; pick exactly one of MscNumber, SgsnNumber, or MmeNumber")
	ErrServingNodeAddressMscNumberDecodedEmpty  = errors.New("servingNodeAddress: present wire MscNumber decoded to empty digits; presence cannot round-trip through string-based API")
	ErrServingNodeAddressSgsnNumberDecodedEmpty = errors.New("servingNodeAddress: present wire SgsnNumber decoded to empty digits; presence cannot round-trip through string-based API")

	ErrPSLArgNil                = errors.New("provideSubscriberLocationArg: argument must not be nil")
	ErrPSLArgMlcNumberEmpty     = errors.New("provideSubscriberLocationArg: MlcNumber digits are mandatory on encode and decode")
	ErrPSLArgMSISDNDecodedEmpty = errors.New("provideSubscriberLocationArg: present wire MSISDN decoded to empty digits; presence cannot round-trip through string-based API")

	ErrPSLResNil = errors.New("provideSubscriberLocationRes: argument must not be nil")

	// Encoder accepts only defined LCS-Event values; 3GPP TS 29.002 V19.1.0 §17.7.13 specifies receiver rejection of unknown values.
	ErrLCSEventInvalid = errors.New("subscriberLocationReport: LcsEvent must be 0..5 per 3GPP TS 29.002 V19.1.0 §17.7.13 (a receiver rejects unknown values: ErrLCSEventUnrecognized)")
	// ErrLCSEventUnrecognized is returned by Parse for a
	// SubscriberLocationReport-Arg whose LCS-Event is not a listed value.
	// 3GPP TS 29.002 V19.1.0 §17.7.13: such an argument "shall be rejected
	// by a receiver with a return error cause of unexpected data value".
	ErrLCSEventUnrecognized                  = errors.New("subscriberLocationReport: unrecognized LcsEvent; the SubscriberLocationReport-Arg is rejected with unexpected data value per 3GPP TS 29.002 V19.1.0 §17.7.13")
	ErrLCSLocationInfoNetworkNodeNumberEmpty = errors.New("lcsLocationInfo: NetworkNodeNumber digits are mandatory on encode and decode")

	// SubscriberLocationReportArg top-level (3GPP TS 29.002 V19.1.0 §17.7.13).
	ErrSLRArgNil                = errors.New("subscriberLocationReportArg: nil argument is not permitted")
	ErrSLRArgMSISDNDecodedEmpty = errors.New("subscriberLocationReportArg: present wire MSISDN decoded to empty digits; presence cannot round-trip through string-based API")
	ErrSLRArgNaESRDDecodedEmpty = errors.New("subscriberLocationReportArg: present wire NaESRD decoded to empty digits; presence cannot round-trip through string-based API")
	ErrSLRArgNaESRKDecodedEmpty = errors.New("subscriberLocationReportArg: present wire NaESRK decoded to empty digits; presence cannot round-trip through string-based API")

	// SubscriberLocationReportRes top-level (3GPP TS 29.002 V19.1.0 §17.7.13).
	ErrSLRResNil                = errors.New("subscriberLocationReportRes: nil argument is not permitted")
	ErrSLRResNaESRKDecodedEmpty = errors.New("subscriberLocationReportRes: present wire NaESRK decoded to empty digits; presence cannot round-trip through string-based API")
	ErrSLRResNaESRDDecodedEmpty = errors.New("subscriberLocationReportRes: present wire NaESRD decoded to empty digits; presence cannot round-trip through string-based API")

	// SubscriberIdentity CHOICE (TS 29.002 §17.7.8).
	ErrSubscriberIdentityNoAlternative        = errors.New("subscriberIdentity: exactly one of IMSI or MSISDN must be set (CHOICE); neither was provided")
	ErrSubscriberIdentityMultipleAlternatives = errors.New("subscriberIdentity: exactly one of IMSI or MSISDN must be set (CHOICE); both were provided")
	ErrSubscriberIdentityMSISDNDecodedEmpty   = errors.New("subscriberIdentity: present wire MSISDN decoded to empty digits; presence cannot round-trip through string-based API")
	ErrSubscriberIdentityUnknownAlternative   = errors.New("subscriberIdentity: unknown CHOICE alternative")

	// SendRoutingInfoForLCS top-level (3GPP TS 29.002 V19.1.0 §17.7.13).
	ErrSriLcsNil            = errors.New("sriLcs: nil argument is not permitted")
	ErrSriLcsMlcNumberEmpty = errors.New("sriLcs: MlcNumber digits are mandatory on encode and decode")
	ErrSriLcsResNil         = errors.New("sriLcsRes: nil argument is not permitted")

	// AnyTimeInterrogation top-level (3GPP TS 29.002 V19.1.0 §17.7.1).
	ErrAnyTimeInterrogationNil = errors.New("anyTimeInterrogation: nil argument is not permitted")
	ErrAtiMissingGsmSCFAddress = errors.New("anyTimeInterrogation: GsmSCFAddress is empty")

	// RequestedInfo, shared by AnyTimeInterrogation and ProvideSubscriberInfo.
	ErrRequestedDomainInvalid = errors.New("requestedInfo: RequestedDomain must be cs-Domain(0) or ps-Domain(1); a receiver maps values above 1 to cs-Domain per 3GPP TS 29.002 V19.1.0 §17.7.1")

	// ReportSMDeliveryStatus top-level (TS 29.002 §17.7.6).
	ErrReportSMDeliveryStatusNil                         = errors.New("reportSMDeliveryStatus: nil argument is not permitted")
	ErrReportSMDeliveryStatusMSISDNEmpty                 = errors.New("reportSMDeliveryStatus: MSISDN digits are mandatory on encode and decode")
	ErrReportSMDeliveryStatusServiceCentreAddressEmpty   = errors.New("reportSMDeliveryStatus: ServiceCentreAddress digits are mandatory on encode and decode")
	ErrReportSMDeliveryStatusResNil                      = errors.New("reportSMDeliveryStatusRes: nil argument is not permitted")
	ErrReportSMDeliveryStatusResStoredMSISDNDecodedEmpty = errors.New("reportSMDeliveryStatusRes: present wire StoredMSISDN decoded to empty digits; presence cannot round-trip through string-based API")

	// SMServingNodeAddress CHOICE (TS 29.002 §17.7.6), the entry of
	// ReportSMDeliveryStatus.FailedSMServingNodes and
	// ReportSMDeliveryStatusRes.RegisteredSMServingNodes.
	ErrSMServingNodeAddressNoAlternative                 = errors.New("smServingNodeAddress: CHOICE has no alternative set; set exactly one of NetworkNodeNumber or DiameterAddress")
	ErrSMServingNodeAddressMultipleAlternatives          = errors.New("smServingNodeAddress: CHOICE has multiple alternatives set; set exactly one of NetworkNodeNumber or DiameterAddress")
	ErrSMServingNodeAddressUnknownAlternative            = errors.New("smServingNodeAddress: unknown CHOICE alternative")
	ErrSMServingNodeAddressNetworkNodeNumberDecodedEmpty = errors.New("smServingNodeAddress: present wire networkNode-Number decoded to empty digits; presence cannot round-trip through string-based API")

	// DeleteSubscriberData, Reset, CheckIMEI and ReadyForSM.
	ErrDeleteSubscriberDataArgNil                                 = errors.New("deleteSubscriberDataArg: nil argument is not permitted")
	ErrDeleteSubscriberDataResNil                                 = errors.New("deleteSubscriberDataRes: nil argument is not permitted")
	ErrResetArgNil                                                = errors.New("resetArg: nil argument is not permitted")
	ErrCheckIMEIArgNil                                            = errors.New("checkIMEIArg: nil argument is not permitted")
	ErrCheckIMEIResNil                                            = errors.New("checkIMEIRes: nil argument is not permitted")
	ErrReadyForSMArgNil                                           = errors.New("readyForSMArg: nil argument is not permitted")
	ErrReadyForSMResNil                                           = errors.New("readyForSMRes: nil argument is not permitted")
	ErrGPRSSubscriptionDataWithdrawNoAlternative                  = errors.New("gprsSubscriptionDataWithdraw: CHOICE has no alternative set")
	ErrGPRSSubscriptionDataWithdrawMultipleAlternatives           = errors.New("gprsSubscriptionDataWithdraw: CHOICE has multiple alternatives set")
	ErrGPRSSubscriptionDataWithdrawUnknownAlternative             = errors.New("gprsSubscriptionDataWithdraw: unknown CHOICE alternative")
	ErrEPSSubscriptionDataWithdrawNoAlternative                   = errors.New("epsSubscriptionDataWithdraw: CHOICE has no alternative set")
	ErrEPSSubscriptionDataWithdrawMultipleAlternatives            = errors.New("epsSubscriptionDataWithdraw: CHOICE has multiple alternatives set")
	ErrEPSSubscriptionDataWithdrawUnknownAlternative              = errors.New("epsSubscriptionDataWithdraw: unknown CHOICE alternative")
	ErrLSAInformationWithdrawNoAlternative                        = errors.New("lsaInformationWithdraw: CHOICE has no alternative set")
	ErrLSAInformationWithdrawMultipleAlternatives                 = errors.New("lsaInformationWithdraw: CHOICE has multiple alternatives set")
	ErrLSAInformationWithdrawUnknownAlternative                   = errors.New("lsaInformationWithdraw: unknown CHOICE alternative")
	ErrSendingNodeNumberNoAlternative                             = errors.New("sendingNodeNumber: CHOICE has no alternative set")
	ErrSendingNodeNumberMultipleAlternatives                      = errors.New("sendingNodeNumber: CHOICE has multiple alternatives set")
	ErrSendingNodeNumberUnknownAlternative                        = errors.New("sendingNodeNumber: unknown CHOICE alternative")
	ErrSendingNodeNumberHLRNumberDecodedEmpty                     = errors.New("sendingNodeNumber: present wire HLRNumber decoded to empty digits")
	ErrSendingNodeNumberCSSNumberDecodedEmpty                     = errors.New("sendingNodeNumber: present wire CSSNumber decoded to empty digits")
	ErrSpecificCSIWithdrawTCSINotApplicable                       = errors.New("specificCSIWithdraw: T-CSI applies only to NoteSubscriberDataModified per 3GPP TS 29.002 V19.1.0 §17.7.1")
	ErrSpecificCSIWithdrawEmpty                                   = errors.New("specificCSIWithdraw: at least one element must be withdrawn per 3GPP TS 29.002 V19.1.0 §8.8.2.3")
	ErrDeleteSubscriberDataResRegionalSubscriptionResponseInvalid = errors.New("deleteSubscriberDataRes: only Network Node Area Restricted or Regional Subscription Not Supported may be sent per 3GPP TS 29.002 V19.1.0 §8.8.2.3")
	ErrResetArgHLRListWithCSSNumber                               = errors.New("resetArg: HLRList applies only to HSS/HLR restart per 3GPP TS 29.002 V19.1.0 §8.10.1.3")
	ErrResetArgHLRListWithResetIdList                             = errors.New("resetArg: HLRList shall not be present with ResetIdList per 3GPP TS 29.002 V19.1.0 §8.10.1.3")
	ErrResetArgSubscriptionDataConflict                           = errors.New("resetArg: SubscriptionData and SubscriptionDataDeletion shall not be present together per 3GPP TS 29.002 V19.1.0 §8.10.1.3")
	ErrResetArgSubscriptionDataWithoutResetIdList                 = errors.New("resetArg: SubscriptionData requires ResetIdList per 3GPP TS 29.002 V19.1.0 §8.10.1.3")
	ErrResetArgSubscriptionDataDeletionWithoutResetIdList         = errors.New("resetArg: SubscriptionDataDeletion requires ResetIdList per 3GPP TS 29.002 V19.1.0 §8.10.1.3")
	ErrCheckIMEIArgBMUEFRequiresIMEISV                            = errors.New("checkIMEIArg: BMUEF requires a 16-digit IMEISV per 3GPP TS 29.002 V19.1.0 §8.7.1.3")
	ErrCheckIMEIArgNoEquipmentInfoRequested                       = errors.New("checkIMEIArg: EquipmentStatus or BMUEF or both must be requested per 3GPP TS 29.002 V19.1.0 §8.7.1.3")
	// Trace mode operations (3GPP TS 29.002 V19.1.0 §17.7.2).
	ErrActivateTraceModeArgNil               = errors.New("activateTraceModeArg: nil argument is not permitted")
	ErrActivateTraceModeResNil               = errors.New("activateTraceModeRes: nil argument is not permitted")
	ErrDeactivateTraceModeArgNil             = errors.New("deactivateTraceModeArg: nil argument is not permitted")
	ErrDeactivateTraceModeResNil             = errors.New("deactivateTraceModeRes: nil argument is not permitted")
	ErrActivateTraceModeArgOMCIDDecodedEmpty = errors.New("activateTraceModeArg: present OMCID decoded to empty digits")
	ErrTraceDepthInvalid                     = errors.New("traceDepth: undefined enumeration value")
	ErrTraceDepthExtensionInvalid            = errors.New("traceDepthExtension: undefined enumeration value")
	ErrTraceDepthMediumNonRNC                = errors.New("traceDepth: medium is applicable only for RNC")
	ErrTraceDepthExtensionMediumNonRNC       = errors.New("traceDepthExtension: mediumWithoutVendorSpecificExtension is applicable only for RNC")
	ErrTraceDepthExtensionMismatch           = errors.New("traceDepthList: extension requires the corresponding base depth with the same enumeration value")
	// MAP dialogue information (TS 29.002 V19.1.0 §17.4).
	ErrDialoguePDUNoAlternative                     = errors.New("dialoguePDU: CHOICE has no alternative set")
	ErrDialoguePDUMultipleAlternatives              = errors.New("dialoguePDU: CHOICE has multiple alternatives set")
	ErrDialoguePDUUnknownAlternative                = errors.New("dialoguePDU: unknown CHOICE alternative")
	ErrDialogueUserAbortNoAlternative               = errors.New("dialogueUserAbort: CHOICE has no alternative set")
	ErrDialogueUserAbortMultipleAlternatives        = errors.New("dialogueUserAbort: CHOICE has multiple alternatives set")
	ErrDialogueUserAbortUnknownAlternative          = errors.New("dialogueUserAbort: unknown CHOICE alternative")
	ErrDialogueOpenDestinationReferenceDecodedEmpty = errors.New("dialogueOpen: present wire destinationReference decoded to empty digits")
	ErrDialogueOpenOriginationReferenceDecodedEmpty = errors.New("dialogueOpen: present wire originationReference decoded to empty digits")
	ErrInvalidOID                                   = errors.New("invalid object identifier")
	// Application context component catalogue.
	ErrNotMAPApplicationContext     = errors.New("applicationContext: not a canonical MAP application context name")
	ErrComponentCodecUnset          = errors.New("componentCodec: no edition selected")
	ErrComponentUnknownOperation    = errors.New("componentCodec: unknown operation code")
	ErrComponentUnknownError        = errors.New("componentCodec: unknown error code")
	ErrComponentUnexpectedParameter = errors.New("componentCodec: parameter has no ASN.1 type")
	ErrComponentNoResult            = errors.New("componentCodec: operation has no RESULT clause")
	ErrComponentErrorNotListed      = errors.New("componentCodec: error is not in the operation's ERRORS")
	ErrComponentValueType           = errors.New("componentCodec: wrong generated value type")
	ErrVersionRule                  = errors.New("componentCodec: ASN.1 version rule violated")
	ErrComponentPasswordFormat      = errors.New("componentCodec: password is not four digits")
)
