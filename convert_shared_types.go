package gsmmap

import (
	"fmt"

	gsm_map "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
)

// --- SRI-SM helper converters ---

func convertAdditionalNumberToWire(a *AdditionalNumber) (*gsm_map.AdditionalNumber, error) {
	hasMsc := a.MscNumber != ""
	hasSgsn := a.SgsnNumber != ""
	switch {
	case hasMsc && hasSgsn:
		return nil, ErrAdditionalNumberMultipleAlternatives
	case hasMsc:
		encoded, err := encodeAddressField(a.MscNumber, a.MscNumberNature, a.MscNumberPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding MscNumber: %w", err)
		}
		v := gsm_map.NewAdditionalNumberMscNumber(encoded)
		return &v, nil
	case hasSgsn:
		encoded, err := encodeAddressField(a.SgsnNumber, a.SgsnNumberNature, a.SgsnNumberPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding SgsnNumber: %w", err)
		}
		v := gsm_map.NewAdditionalNumberSgsnNumber(encoded)
		return &v, nil
	default:
		return nil, ErrAdditionalNumberNoAlternative
	}
}

func convertWireToAdditionalNumber(w *gsm_map.AdditionalNumber) (*AdditionalNumber, error) {
	an := &AdditionalNumber{}
	switch w.Choice {
	case gsm_map.AdditionalNumberChoiceMscNumber:
		num, nature, plan, err := decodeAddressWithDigits(*w.MscNumber, ErrAdditionalNumberMscNumberDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding MscNumber: %w", err)
		}
		an.MscNumber = num
		an.MscNumberNature = nature
		an.MscNumberPlan = plan
	case gsm_map.AdditionalNumberChoiceSgsnNumber:
		num, nature, plan, err := decodeAddressWithDigits(*w.SgsnNumber, ErrAdditionalNumberSgsnNumberDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding SgsnNumber: %w", err)
		}
		an.SgsnNumber = num
		an.SgsnNumberNature = nature
		an.SgsnNumberPlan = plan
	default:
		return nil, ErrAdditionalNumberUnknownAlternative
	}
	return an, nil
}

func convertNetworkNodeDiameterAddressToWire(n *NetworkNodeDiameterAddress) (*gsm_map.NetworkNodeDiameterAddress, error) {
	if err := validateDiameterIdentityASCII(n.DiameterName, "DiameterName"); err != nil {
		return nil, err
	}
	if err := validateDiameterIdentityASCII(n.DiameterRealm, "DiameterRealm"); err != nil {
		return nil, err
	}
	return &gsm_map.NetworkNodeDiameterAddress{
		DiameterName:  gsm_map.DiameterIdentity(n.DiameterName),
		DiameterRealm: gsm_map.DiameterIdentity(n.DiameterRealm),
	}, nil
}

func convertWireToNetworkNodeDiameterAddress(w *gsm_map.NetworkNodeDiameterAddress) *NetworkNodeDiameterAddress {
	return &NetworkNodeDiameterAddress{
		DiameterName:  HexBytes(w.DiameterName),
		DiameterRealm: HexBytes(w.DiameterRealm),
	}
}

// TS 29.002 V19.1.0 §§12.1.3, 12.3.3 require SRI-SM and ReportSM-DeliveryStatus
// to carry the IMSI or, if unavailable, the HLR-ID when the MSISDN is dummy.
// A correlation ID does not replace this parameter.
func encodeSMDestinationIMSI(msisdn, imsi string) (*gsm_map.IMSI, error) {
	if imsi == "" && msisdn != dummyMSISDN {
		return nil, nil
	}
	digits, err := encodeIdentityDigits(identityIMSI, imsi)
	if err != nil {
		return nil, err
	}
	return &digits, nil
}

// TS 29.002 V19.1.0 §§12.1.3, 12.3.3, 12.5.3. SRI-SM, delivery
// status and service-centre alerts identify only the destination user.
func convertDestinationCorrelationID(c *SriSmCorrelationID, msisdn string) (*gsm_map.CorrelationID, error) {
	if msisdn != dummyMSISDN {
		return nil, fmt.Errorf("%w: expected dummy MSISDN", ErrCorrelationIDFields)
	}
	if c.HlrID != "" || len(c.SipUriA) != 0 {
		return nil, ErrCorrelationIDFields
	}
	return convertCorrelationIDToWire(c)
}

func unsuccessfulDelivery(outcome SmDeliveryOutcome) bool {
	return outcome == SmDeliveryAbsentSubscriber || outcome == SmDeliveryMemoryCapacityExceeded
}

func convertCorrelationIDToWire(c *SriSmCorrelationID) (*gsm_map.CorrelationID, error) {
	if len(c.SipUriB) == 0 {
		return nil, ErrSriSmMissingSipUriB
	}
	out := &gsm_map.CorrelationID{
		SipUriB: gsm_map.SIPURI(c.SipUriB),
	}
	if c.HlrID != "" {
		// HLR-Id ::= IMSI (3GPP TS 29.002 V19.1.0 §17.7.8). An HLR id
		// consists "of the leading digits of the IMSI (MCC + MNC + leading
		// digits of MSIN)" (3GPP TS 23.003 V20.1.0 §5.2), at least one MSIN
		// digit included, so the IMSI digit rule applies.
		hlr, err := encodeIdentityDigits(identityIMSI, c.HlrID)
		if err != nil {
			return nil, fmt.Errorf("encoding CorrelationID.HlrID: %w", err)
		}
		v := hlr
		out.HlrId = &v
	}
	if len(c.SipUriA) > 0 {
		v := gsm_map.SIPURI(c.SipUriA)
		out.SipUriA = &v
	}
	return out, nil
}

// convertWireToCorrelationID decodes a CorrelationID, enforcing the
// encoder's mandatory-SipUriB rule on decode so malformed peer input
// fails to parse instead of later failing re-encode.
func convertWireToCorrelationID(w *gsm_map.CorrelationID) (*SriSmCorrelationID, error) {
	if len(w.SipUriB) == 0 {
		return nil, ErrSriSmMissingSipUriB
	}
	c := &SriSmCorrelationID{
		SipUriB: HexBytes(w.SipUriB),
	}
	if w.HlrId != nil {
		hlr, err := decodeIdentityDigits(identityIMSI, *w.HlrId)
		if err != nil {
			return nil, fmt.Errorf("decoding CorrelationID.HlrID: %w", err)
		}
		c.HlrID = hlr
	}
	if w.SipUriA != nil {
		c.SipUriA = HexBytes(*w.SipUriA)
	}
	return c, nil
}

func convertIpSmGwGuidanceToWire(g *IpSmGwGuidance) (*gsm_map.IPSMGWGuidance, error) {
	return &gsm_map.IPSMGWGuidance{
		MinimumDeliveryTimeValue:     gsm_map.SMDeliveryTimerValue(g.MinimumDeliveryTimeValue),
		RecommendedDeliveryTimeValue: gsm_map.SMDeliveryTimerValue(g.RecommendedDeliveryTimeValue),
	}, nil
}

// convertWireToIpSmGwGuidance decodes IPSMGWGuidance.
func convertWireToIpSmGwGuidance(w *gsm_map.IPSMGWGuidance) (*IpSmGwGuidance, error) {
	return &IpSmGwGuidance{
		MinimumDeliveryTimeValue:     int(w.MinimumDeliveryTimeValue),
		RecommendedDeliveryTimeValue: int(w.RecommendedDeliveryTimeValue),
	}, nil
}

// --- UpdateLocation helpers ---

func convertSuperChargerInfoToWire(s *SuperChargerInfo) (*gsm_map.SuperChargerInfo, error) {
	hasSend := s.SendSubscriberData
	hasStored := len(s.SubscriberDataStored) > 0
	if hasSend && hasStored {
		return nil, ErrSuperChargerInfoMultipleAlternatives
	}
	if !hasSend && !hasStored {
		return nil, ErrSuperChargerInfoNoAlternative
	}
	if hasSend {
		v := gsm_map.NewSuperChargerInfoSendSubscriberData(struct{}{})
		return &v, nil
	}
	v := gsm_map.NewSuperChargerInfoSubscriberDataStored(gsm_map.AgeIndicator(s.SubscriberDataStored))
	return &v, nil
}

func convertWireToSuperChargerInfo(w *gsm_map.SuperChargerInfo) (*SuperChargerInfo, error) {
	out := &SuperChargerInfo{}
	switch w.Choice {
	case gsm_map.SuperChargerInfoChoiceSendSubscriberData:
		out.SendSubscriberData = true
	case gsm_map.SuperChargerInfoChoiceSubscriberDataStored:
		out.SubscriberDataStored = HexBytes(*w.SubscriberDataStored)
	default:
		return nil, ErrSuperChargerInfoUnknownAlternative
	}
	return out, nil
}

func convertAddInfoToWire(a *AddInfo) (*gsm_map.ADDInfo, error) {
	imeisvBytes, err := encodeIdentityDigits(identityIMEISV, a.IMEISV)
	if err != nil {
		return nil, fmt.Errorf("encoding IMEISV: %w", err)
	}
	out := &gsm_map.ADDInfo{
		Imeisv:                   imeisvBytes,
		SkipSubscriberDataUpdate: boolToNullPtr(a.SkipSubscriberDataUpdate),
	}
	return out, nil
}

func convertWireToAddInfo(w *gsm_map.ADDInfo) (*AddInfo, error) {
	imeisv, err := decodeIdentityDigits(identityIMEISV, w.Imeisv)
	if err != nil {
		return nil, fmt.Errorf("decoding IMEISV: %w", err)
	}
	return &AddInfo{
		IMEISV:                   imeisv,
		SkipSubscriberDataUpdate: nullPtrToBool(w.SkipSubscriberDataUpdate),
	}, nil
}

// istSupportIndicatorFromWire decodes an IST-SupportIndicator (SendRoutingInfo
// and UpdateLocation VLR-Capability). 3GPP TS 29.002 V19.1.0 §17.7.1:
// "reception of values > 1 shall be mapped to ' istCommandSupported '". A
// negative value lies outside the rule; the type is extensible, so it is
// kept (§17.1.4).
func istSupportIndicatorFromWire(w gsm_map.ISTSupportIndicator) ISTSupportIndicator {
	if w > gsm_map.ISTSupportIndicatorIstCommandSupported {
		return gsm_map.ISTSupportIndicatorIstCommandSupported
	}
	return w
}

// --- SRI nested SEQUENCE helpers ---

func convertForwardingDataToWire(f *ForwardingData) (*gsm_map.ForwardingData, error) {
	out := &gsm_map.ForwardingData{}
	if f.ForwardedToNumber != "" {
		enc, err := encodeAddressField(f.ForwardedToNumber, f.ForwardedToNumberNature, f.ForwardedToNumberPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding ForwardedToNumber: %w", err)
		}
		as := enc
		out.ForwardedToNumber = &as
	}
	if len(f.ForwardedToSubaddress) > 0 {
		if err := validateISDNSubaddressToWire(f.ForwardedToSubaddress); err != nil {
			return nil, fmt.Errorf("ForwardedToSubaddress: %w", err)
		}
		sa := gsm_map.ISDNSubaddressString(f.ForwardedToSubaddress)
		out.ForwardedToSubaddress = &sa
	}
	if len(f.ForwardingOptions) > 0 {
		if err := validateForwardingOptionsToWire(f.ForwardingOptions); err != nil {
			return nil, fmt.Errorf("ForwardingOptions: %w", err)
		}
		fo := gsm_map.ForwardingOptions(f.ForwardingOptions)
		out.ForwardingOptions = &fo
	}
	if f.LongForwardedToNumber != "" {
		enc, err := encodeAddressField(f.LongForwardedToNumber, f.LongForwardedToNumberNature, f.LongForwardedToNumberPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding LongForwardedToNumber: %w", err)
		}
		ln := enc
		out.LongForwardedToNumber = &ln
	}
	return out, nil
}

func convertWireToForwardingData(w *gsm_map.ForwardingData) (*ForwardingData, error) {
	out := &ForwardingData{}
	if w.ForwardedToNumber != nil {
		digits, nat, pl, err := decodeAddressWithDigits(*w.ForwardedToNumber, ErrForwardingDataForwardedToNumberDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding ForwardedToNumber: %w", err)
		}
		out.ForwardedToNumber = digits
		out.ForwardedToNumberNature = nat
		out.ForwardedToNumberPlan = pl
	}
	if w.ForwardedToSubaddress != nil {
		out.ForwardedToSubaddress = HexBytes(*w.ForwardedToSubaddress)
	}
	if w.ForwardingOptions != nil {
		out.ForwardingOptions = HexBytes(*w.ForwardingOptions)
	}
	if w.LongForwardedToNumber != nil {
		digits, nat, pl, err := decodeAddressWithDigits(*w.LongForwardedToNumber, ErrForwardingDataLongForwardedToNumberDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding LongForwardedToNumber: %w", err)
		}
		out.LongForwardedToNumber = digits
		out.LongForwardedToNumberNature = nat
		out.LongForwardedToNumberPlan = pl
	}
	return out, nil
}

func convertCcbsIndicatorsToWire(c *CcbsIndicators) *gsm_map.CCBSIndicators {
	return &gsm_map.CCBSIndicators{
		CcbsPossible:          boolToNullPtr(c.CcbsPossible),
		KeepCCBSCallIndicator: boolToNullPtr(c.KeepCCBSCallIndicator),
	}
}

func convertWireToCcbsIndicators(w *gsm_map.CCBSIndicators) *CcbsIndicators {
	return &CcbsIndicators{
		CcbsPossible:          nullPtrToBool(w.CcbsPossible),
		KeepCCBSCallIndicator: nullPtrToBool(w.KeepCCBSCallIndicator),
	}
}

func convertCugCheckInfoToWire(c *CugCheckInfo) *gsm_map.CUGCheckInfo {
	return &gsm_map.CUGCheckInfo{
		CugInterlock:      gsm_map.CUGInterlock(c.CugInterlock),
		CugOutgoingAccess: boolToNullPtr(c.CugOutgoingAccess),
	}
}

func convertWireToCugCheckInfo(w *gsm_map.CUGCheckInfo) *CugCheckInfo {
	return &CugCheckInfo{
		CugInterlock:      HexBytes(w.CugInterlock),
		CugOutgoingAccess: nullPtrToBool(w.CugOutgoingAccess),
	}
}

// --- SRI CHOICE helpers ---

func convertExtBasicServiceCodeToWire(e *ExtBasicServiceCode, operation senderOperation) (*gsm_map.ExtBasicServiceCode, error) {
	hasBearer := len(e.ExtBearerService) > 0
	hasTele := len(e.ExtTeleservice) > 0
	switch {
	case hasBearer && hasTele:
		return nil, ErrExtBasicServiceCodeMultipleAlternatives
	case hasBearer:
		if err := validateExtBearerServiceCodeToWire(e.ExtBearerService, operation); err != nil {
			return nil, err
		}
		v := gsm_map.NewExtBasicServiceCodeExtBearerService(gsm_map.ExtBearerServiceCode(e.ExtBearerService))
		return &v, nil
	case hasTele:
		if err := validateExtTeleserviceCodeToWire(e.ExtTeleservice, operation); err != nil {
			return nil, err
		}
		v := gsm_map.NewExtBasicServiceCodeExtTeleservice(gsm_map.ExtTeleserviceCode(e.ExtTeleservice))
		return &v, nil
	default:
		return nil, ErrExtBasicServiceCodeNoAlternative
	}
}

func convertWireToExtBasicServiceCode(w *gsm_map.ExtBasicServiceCode) (*ExtBasicServiceCode, error) {
	switch w.Choice {
	case gsm_map.ExtBasicServiceCodeChoiceExtBearerService:
		return &ExtBasicServiceCode{ExtBearerService: HexBytes(*w.ExtBearerService)}, nil
	case gsm_map.ExtBasicServiceCodeChoiceExtTeleservice:
		return &ExtBasicServiceCode{ExtTeleservice: HexBytes(*w.ExtTeleservice)}, nil
	default:
		return nil, ErrExtBasicServiceCodeUnknownAlternative
	}
}

func convertRoutingInfoToWire(r *RoutingInfo) (*gsm_map.RoutingInfo, error) {
	hasRoaming := r.RoamingNumber != ""
	hasFwd := r.ForwardingData != nil
	switch {
	case hasRoaming && hasFwd:
		return nil, ErrRoutingInfoMultipleAlternatives
	case hasRoaming:
		enc, err := encodeAddressField(r.RoamingNumber, r.RoamingNumberNature, r.RoamingNumberPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding RoamingNumber: %w", err)
		}
		v := gsm_map.NewRoutingInfoRoamingNumber(enc)
		return &v, nil
	case hasFwd:
		fw, err := convertForwardingDataToWire(r.ForwardingData)
		if err != nil {
			return nil, err
		}
		v := gsm_map.NewRoutingInfoForwardingData(*fw)
		return &v, nil
	default:
		return nil, ErrRoutingInfoNoAlternative
	}
}

func convertWireToRoutingInfo(w *gsm_map.RoutingInfo) (*RoutingInfo, error) {
	switch w.Choice {
	case gsm_map.RoutingInfoChoiceRoamingNumber:
		digits, nat, pl, err := decodeAddressWithDigits(*w.RoamingNumber, ErrRoutingInfoRoamingNumberDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding RoamingNumber: %w", err)
		}
		return &RoutingInfo{RoamingNumber: digits, RoamingNumberNature: nat, RoamingNumberPlan: pl}, nil
	case gsm_map.RoutingInfoChoiceForwardingData:
		fd, err := convertWireToForwardingData(w.ForwardingData)
		if err != nil {
			return nil, err
		}
		return &RoutingInfo{ForwardingData: fd}, nil
	default:
		return nil, ErrRoutingInfoUnknownAlternative
	}
}

func convertExtendedRoutingInfoToWire(e *ExtendedRoutingInfo) (*gsm_map.ExtendedRoutingInfo, error) {
	hasRI := e.RoutingInfo != nil
	hasCamel := e.CamelRoutingInfo != nil
	switch {
	case hasRI && hasCamel:
		return nil, ErrExtendedRoutingInfoMultipleAlternatives
	case hasRI:
		ri, err := convertRoutingInfoToWire(e.RoutingInfo)
		if err != nil {
			return nil, err
		}
		v := gsm_map.NewExtendedRoutingInfoRoutingInfo(*ri)
		return &v, nil
	case hasCamel:
		cri, err := convertCamelRoutingInfoToWire(e.CamelRoutingInfo)
		if err != nil {
			return nil, err
		}
		v := gsm_map.NewExtendedRoutingInfoCamelRoutingInfo(*cri)
		return &v, nil
	default:
		return nil, ErrExtendedRoutingInfoNoAlternative
	}
}

func convertWireToExtendedRoutingInfo(w *gsm_map.ExtendedRoutingInfo) (*ExtendedRoutingInfo, error) {
	switch w.Choice {
	case gsm_map.ExtendedRoutingInfoChoiceRoutingInfo:
		ri, err := convertWireToRoutingInfo(w.RoutingInfo)
		if err != nil {
			return nil, err
		}
		return &ExtendedRoutingInfo{RoutingInfo: ri}, nil
	case gsm_map.ExtendedRoutingInfoChoiceCamelRoutingInfo:
		cri, err := convertWireToCamelRoutingInfo(w.CamelRoutingInfo)
		if err != nil {
			return nil, err
		}
		return &ExtendedRoutingInfo{CamelRoutingInfo: cri}, nil
	default:
		return nil, ErrExtendedRoutingInfoUnknownAlternative
	}
}

func convertCamelRoutingInfoToWire(c *CamelRoutingInfo) (*gsm_map.CamelRoutingInfo, error) {
	gi, err := convertGmscCamelSubInfoToWire(&c.GmscCamelSubscriptionInfo)
	if err != nil {
		return nil, fmt.Errorf("GmscCamelSubscriptionInfo: %w", err)
	}
	out := &gsm_map.CamelRoutingInfo{GmscCamelSubscriptionInfo: gi}
	if c.ForwardingData != nil {
		fd, err := convertForwardingDataToWire(c.ForwardingData)
		if err != nil {
			return nil, err
		}
		out.ForwardingData = fd
	}
	return out, nil
}

func convertWireToCamelRoutingInfo(w *gsm_map.CamelRoutingInfo) (*CamelRoutingInfo, error) {
	gi, err := convertWireToGmscCamelSubInfo(&w.GmscCamelSubscriptionInfo)
	if err != nil {
		return nil, fmt.Errorf("GmscCamelSubscriptionInfo: %w", err)
	}
	out := &CamelRoutingInfo{GmscCamelSubscriptionInfo: gi}
	if w.ForwardingData != nil {
		fd, err := convertWireToForwardingData(w.ForwardingData)
		if err != nil {
			return nil, err
		}
		out.ForwardingData = fd
	}
	return out, nil
}

// --- SRI remaining helpers ---

// convertExternalSignalInfoToWire rejects gsm-BSSMAP (3), a sender restriction
// of 3GPP TS 29.002 V19.1.0 §17.7.8 ProtocolId: "Value 3 is reserved
// and must not be used".
func convertExternalSignalInfoToWire(e *ExternalSignalInfo) (*gsm_map.ExternalSignalInfo, error) {
	id := e.ProtocolID
	if id == gsm_map.ProtocolIdGsmBSSMAP {
		return nil, fmt.Errorf("ProtocolID=%d: %w", e.ProtocolID, ErrProtocolIDReserved)
	}
	return &gsm_map.ExternalSignalInfo{
		ProtocolId: id,
		SignalInfo: gsm_map.SignalInfo(e.SignalInfo),
	}, nil
}

// convertWireToExternalSignalInfo keeps a received gsm-BSSMAP (3), a listed
// value; 3GPP TS 29.002 V19.1.0 §17.7.8: "Value 3 is reserved and must not
// be used", so Marshal does not send it.
func convertWireToExternalSignalInfo(w *gsm_map.ExternalSignalInfo) *ExternalSignalInfo {
	return &ExternalSignalInfo{
		ProtocolID: w.ProtocolId,
		SignalInfo: HexBytes(w.SignalInfo),
	}
}

func convertExtExternalSignalInfoToWire(e *ExtExternalSignalInfo) (*gsm_map.ExtExternalSignalInfo, error) {
	if e.ExtProtocolID != gsm_map.ExtProtocolIdEts300356 {
		return nil, fmt.Errorf("%w (got %d)", ErrExtProtocolIDInvalid, e.ExtProtocolID)
	}
	return &gsm_map.ExtExternalSignalInfo{
		ExtProtocolId: gsm_map.ExtProtocolIdEts300356,
		SignalInfo:    gsm_map.SignalInfo(e.SignalInfo),
	}, nil
}

// convertWireToExtExternalSignalInfo decodes an Ext-ExternalSignalInfo. 3GPP
// TS 29.002 V19.1.0 §17.7.8 Ext-ProtocolId: "For Ext-ExternalSignalInfo
// sequences containing this parameter with any other value than the ones
// listed the receiver shall ignore the whole Ext-ExternalSignalInfo
// sequence." It returns nil for such a sequence.
func convertWireToExtExternalSignalInfo(w *gsm_map.ExtExternalSignalInfo) *ExtExternalSignalInfo {
	if w.ExtProtocolId != gsm_map.ExtProtocolIdEts300356 {
		return nil
	}
	return &ExtExternalSignalInfo{
		ExtProtocolID: w.ExtProtocolId,
		SignalInfo:    HexBytes(w.SignalInfo),
	}
}

func convertSriCamelInfoToWire(c *SriCamelInfo) (*gsm_map.CamelInfo, error) {
	bits, err := convertCamelPhasesToBitString(&c.SupportedCamelPhases)
	if err != nil {
		return nil, fmt.Errorf("encoding SupportedCamelPhases: %w", err)
	}
	out := &gsm_map.CamelInfo{
		SupportedCamelPhases: bits,
		SuppressTCSI:         boolToNullPtr(c.SuppressTCSI),
	}
	if c.OfferedCamel4CSIs != nil {
		bs, err := convertOfferedCamel4CSIsToBitString(c.OfferedCamel4CSIs)
		if err != nil {
			return nil, fmt.Errorf("encoding OfferedCamel4CSIs: %w", err)
		}
		out.OfferedCamel4CSIs = &bs
	}
	return out, nil
}

func convertWireToSriCamelInfo(w *gsm_map.CamelInfo) *SriCamelInfo {
	out := &SriCamelInfo{
		SupportedCamelPhases: *convertBitStringToCamelPhases(w.SupportedCamelPhases),
		SuppressTCSI:         nullPtrToBool(w.SuppressTCSI),
	}
	if w.OfferedCamel4CSIs != nil {
		out.OfferedCamel4CSIs = convertBitStringToOfferedCamel4CSIs(*w.OfferedCamel4CSIs)
	}
	return out
}

func convertNaeaPreferredCIToWire(n *NaeaPreferredCI) *gsm_map.NAEAPreferredCI {
	return &gsm_map.NAEAPreferredCI{NaeaPreferredCIC: gsm_map.NAEACIC(n.NaeaPreferredCIC)}
}

func convertWireToNaeaPreferredCI(w *gsm_map.NAEAPreferredCI) *NaeaPreferredCI {
	return &NaeaPreferredCI{NaeaPreferredCIC: HexBytes(w.NaeaPreferredCIC)}
}
