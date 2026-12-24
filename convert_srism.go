package gsmmap

import (
	"fmt"

	gsm_map "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
	"github.com/gomaja/go-sms/encoding/tpdu"
	"github.com/gomaja/go-tbcd"
)

// --- SRI-SM ---

// isDefinedSmRpMti reports whether v is an SM-RP-MTI value 3GPP TS 29.002
// V19.1.0 §17.7.6 defines: 0 (SMS Deliver) or 1 (SMS Status Report). The
// other values of INTEGER (0..10) are reserved; the encoder rejects them and
// the decoder discards them.
func isDefinedSmRpMti(v gsm_map.SMRPMTI) bool {
	return v == 0 || v == 1
}

// TS 29.002 V19.1.0 §§7.6.8.17, 17.7.6 carry one complete TS 23.040
// V20.1.0 §9.1.2.5 address. The length counts useful semi-octets, excluding
// the TOA and any extended TOA. Parse preserves the received octets.
func validateSMRPAddress(raw []byte) error {
	if len(raw) < 2 {
		return ErrSriSmInvalidSmRpSmea
	}
	digits := int(raw[0])
	ton := tpdu.TypeOfNumber(raw[1] >> 4 & 7)
	header := 2
	if ton == tpdu.TonExtension {
		header++
	}
	if len(raw) != header+(digits+1)/2 {
		return ErrSriSmInvalidSmRpSmea
	}
	if ton == tpdu.TonAlphanumeric {
		// An integral number of septets, rounded up to semi-octets.
		septets := digits * 4 / 7
		if raw[1]&0x0f != 0 || (septets*7+3)/4 != digits {
			return ErrSriSmInvalidSmRpSmea
		}
		return nil
	}
	// §9.1.2.3 requires 1111 in the unused half-octet only.
	value := raw[header:]
	filler := len(value) > 0 && value[len(value)-1]>>4 == 0xf
	if filler != (digits%2 != 0) {
		return ErrSriSmInvalidSmRpSmea
	}
	if err := tbcd.ValidateCanonical(value); err != nil {
		return fmt.Errorf("%w: %w", ErrSriSmInvalidSmRpSmea, err)
	}
	return nil
}

func convertSriSmToArg(s *SriSm) (*gsm_map.RoutingInfoForSMArg, error) {
	if s == nil {
		return nil, ErrNilArgument
	}
	// msisdn and serviceCentreAddress are non-OPTIONAL in
	// RoutingInfoForSM-Arg per 3GPP TS 29.002 V19.1.0 §17.7.6.
	if s.MSISDN == "" {
		return nil, ErrSriSmMissingMSISDN
	}
	if s.ServiceCentreAddress == "" {
		return nil, ErrSriSmMissingServiceCentreAddress
	}

	msisdn, err := encodeMSISDN(s.MSISDN, s.MSISDNNature, s.MSISDNPlan)
	if err != nil {
		return nil, fmt.Errorf("encoding MSISDN: %w", err)
	}

	sca, err := encodeAddressField(s.ServiceCentreAddress, s.ServiceCentreAddressNature, s.ServiceCentreAddressPlan)
	if err != nil {
		return nil, fmt.Errorf("encoding ServiceCentreAddress: %w", err)
	}

	arg := &gsm_map.RoutingInfoForSMArg{
		Msisdn:               msisdn,
		SmRPPRI:              s.SmRpPri,
		ServiceCentreAddress: sca,
	}

	// Optional fields (post-extension marker).
	arg.GprsSupportIndicator = boolToNullPtr(s.GprsSupportIndicator)

	if s.SmRpMti != nil {
		v := gsm_map.SMRPMTI(*s.SmRpMti)
		if !isDefinedSmRpMti(v) {
			return nil, fmt.Errorf("%w (got %d)", ErrSriSmInvalidSmRpMti, *s.SmRpMti)
		}
		arg.SmRPMTI = &v
	}

	if len(s.SmRpSmea) > 0 {
		if len(s.SmRpSmea) <= 12 {
			if err := validateSMRPAddress(s.SmRpSmea); err != nil {
				return nil, err
			}
		}
		v := gsm_map.SMRPSMEA(s.SmRpSmea)
		arg.SmRPSMEA = &v
	}

	if s.SmDeliveryNotIntended != nil {
		v := *s.SmDeliveryNotIntended
		// SM-DeliveryNotIntended is extensible: only a listed value is sent;
		// the decoder keeps any other (3GPP TS 29.002 V19.1.0 §17.1.4).
		if v != SmDeliveryOnlyIMSIRequested && v != SmDeliveryOnlyMCCMNCRequested {
			return nil, fmt.Errorf("SmDeliveryNotIntended=%d: %w", v, ErrSMDeliveryNotIntendedInvalid)
		}
		arg.SmDeliveryNotIntended = &v
	}

	arg.IpSmGwGuidanceIndicator = boolToNullPtr(s.IpSmGwGuidanceIndicator)

	arg.Imsi, err = encodeSMDestinationIMSI(s.MSISDN, s.IMSI)
	if err != nil {
		return nil, fmt.Errorf("encoding IMSI: %w", err)
	}

	arg.SingleAttemptDelivery = boolToNullPtr(s.SingleAttemptDelivery)
	arg.T4TriggerIndicator = boolToNullPtr(s.T4TriggerIndicator)

	if s.CorrelationID != nil {
		cid, err := convertDestinationCorrelationID(s.CorrelationID, s.MSISDN)
		if err != nil {
			return nil, fmt.Errorf("CorrelationID: %w", err)
		}
		arg.CorrelationID = cid
	}

	arg.SmsfSupportIndicator = boolToNullPtr(s.SmsfSupportIndicator)

	return arg, nil
}

func convertArgToSriSm(arg *gsm_map.RoutingInfoForSMArg) (*SriSm, error) {
	msisdn, msisdnNature, msisdnPlan, err := decodeAddressWithDigits(arg.Msisdn, ErrSriSmMissingMSISDN)
	if err != nil {
		return nil, fmt.Errorf("decoding MSISDN: %w", err)
	}

	sca, scaNature, scaPlan, err := decodeAddressWithDigits(arg.ServiceCentreAddress, ErrSriSmMissingServiceCentreAddress)
	if err != nil {
		return nil, fmt.Errorf("decoding ServiceCentreAddress: %w", err)
	}

	s := &SriSm{
		MSISDN:                     msisdn,
		MSISDNNature:               msisdnNature,
		MSISDNPlan:                 msisdnPlan,
		SmRpPri:                    arg.SmRPPRI,
		ServiceCentreAddress:       sca,
		ServiceCentreAddressNature: scaNature,
		ServiceCentreAddressPlan:   scaPlan,
	}

	// Optional fields (post-extension marker).
	s.GprsSupportIndicator = nullPtrToBool(arg.GprsSupportIndicator)

	// SM-RP-MTI, 3GPP TS 29.002 V19.1.0 §17.7.6: values other than 0 (SMS
	// Deliver) and 1 (SMS Status Report) "are reserved for future use and
	// shall be discarded if received". The parameter is OPTIONAL, so a
	// discarded one decodes as absent.
	if arg.SmRPMTI != nil && isDefinedSmRpMti(*arg.SmRPMTI) {
		v := int(*arg.SmRPMTI)
		s.SmRpMti = &v
	}

	// SM-RP-SMEA has SIZE (1..12) (3GPP TS 29.002 V19.1.0 §17.7.6); an empty
	// one, which only a tolerant Parse admits, reads as absent.
	if arg.SmRPSMEA != nil && len(*arg.SmRPSMEA) > 0 {
		s.SmRpSmea = HexBytes(*arg.SmRPSMEA)
	}

	if arg.SmDeliveryNotIntended != nil {
		v := *arg.SmDeliveryNotIntended
		s.SmDeliveryNotIntended = &v
	}

	s.IpSmGwGuidanceIndicator = nullPtrToBool(arg.IpSmGwGuidanceIndicator)

	if arg.Imsi != nil {
		imsi, err := decodeIdentityDigits(identityIMSI, *arg.Imsi)
		if err != nil {
			return nil, fmt.Errorf("decoding optional IMSI: %w", err)
		}
		s.IMSI = imsi
	}

	s.SingleAttemptDelivery = nullPtrToBool(arg.SingleAttemptDelivery)
	s.T4TriggerIndicator = nullPtrToBool(arg.T4TriggerIndicator)

	if arg.CorrelationID != nil {
		cid, err := convertWireToCorrelationID(arg.CorrelationID)
		if err != nil {
			return nil, fmt.Errorf("decoding CorrelationID: %w", err)
		}
		s.CorrelationID = cid
	}

	s.SmsfSupportIndicator = nullPtrToBool(arg.SmsfSupportIndicator)

	return s, nil
}

// --- SRI-SM Response ---

func convertSriSmResToRes(s *SriSmRes) (*gsm_map.RoutingInfoForSMRes, error) {
	// TS 29.002 V19.1.0 §17.7.6: at most one network node indicator is sent.
	l := &s.LocationInfoWithLMSI
	indicators := 0
	for _, present := range []bool{l.GprsNodeIndicator, l.ImsNodeIndicator, l.Smsf3gppAddressIndicator, l.SmsfNon3gppAddressIndicator} {
		if present {
			indicators++
		}
	}
	if indicators > 1 {
		return nil, ErrSriSmResNodeIndicatorsMutuallyExclusive
	}
	if s.LocationInfoWithLMSI.NetworkNodeNumber == "" {
		return nil, ErrSriSmResMissingNetworkNodeNumber
	}
	imsiBytes, err := encodeIdentityDigits(identityIMSI, s.IMSI)
	if err != nil {
		return nil, fmt.Errorf(errEncodingIMSI, err)
	}

	nnn, err := encodeAddressField(
		s.LocationInfoWithLMSI.NetworkNodeNumber,
		s.LocationInfoWithLMSI.NetworkNodeNumberNature,
		s.LocationInfoWithLMSI.NetworkNodeNumberPlan,
	)
	if err != nil {
		return nil, fmt.Errorf("encoding NetworkNodeNumber: %w", err)
	}

	li := gsm_map.LocationInfoWithLMSI{
		NetworkNodeNumber: nnn,
	}

	// LMSI must be exactly 4 octets when present (3GPP TS 29.002).
	if len(s.LocationInfoWithLMSI.LMSI) > 0 {
		v := gsm_map.LMSI(s.LocationInfoWithLMSI.LMSI)
		li.Lmsi = &v
	}

	// GprsNodeIndicator
	li.GprsNodeIndicator = boolToNullPtr(s.LocationInfoWithLMSI.GprsNodeIndicator)

	// AdditionalNumber
	if s.LocationInfoWithLMSI.AdditionalNumber != nil {
		an, err := convertAdditionalNumberToWire(s.LocationInfoWithLMSI.AdditionalNumber)
		if err != nil {
			return nil, fmt.Errorf("encoding AdditionalNumber: %w", err)
		}
		li.AdditionalNumber = an
	}

	// NetworkNodeDiameterAddress
	if s.LocationInfoWithLMSI.NetworkNodeDiameterAddress != nil {
		node, err := convertNetworkNodeDiameterAddressToWire(s.LocationInfoWithLMSI.NetworkNodeDiameterAddress)
		if err != nil {
			return nil, fmt.Errorf("LocationInfoWithLMSI.NetworkNodeDiameterAddress: %w", err)
		}
		li.NetworkNodeDiameterAddress = node
	}

	// AdditionalNetworkNodeDiameterAddress
	if s.LocationInfoWithLMSI.AdditionalNetworkNodeDiameterAddress != nil {
		node, err := convertNetworkNodeDiameterAddressToWire(s.LocationInfoWithLMSI.AdditionalNetworkNodeDiameterAddress)
		if err != nil {
			return nil, fmt.Errorf("LocationInfoWithLMSI.AdditionalNetworkNodeDiameterAddress: %w", err)
		}
		li.AdditionalNetworkNodeDiameterAddress = node
	}

	// ThirdNumber
	if s.LocationInfoWithLMSI.ThirdNumber != nil {
		tn, err := convertAdditionalNumberToWire(s.LocationInfoWithLMSI.ThirdNumber)
		if err != nil {
			return nil, fmt.Errorf("encoding ThirdNumber: %w", err)
		}
		li.ThirdNumber = tn
	}

	// TS 29.002 V19.1.0 §17.7.6: additional and third numbers have different CHOICE types.
	if li.AdditionalNumber != nil && li.ThirdNumber != nil && li.AdditionalNumber.Choice == li.ThirdNumber.Choice {
		return nil, ErrSriSmResAdditionalNumbersSameType
	}

	// ThirdNetworkNodeDiameterAddress
	if s.LocationInfoWithLMSI.ThirdNetworkNodeDiameterAddress != nil {
		node, err := convertNetworkNodeDiameterAddressToWire(s.LocationInfoWithLMSI.ThirdNetworkNodeDiameterAddress)
		if err != nil {
			return nil, fmt.Errorf("LocationInfoWithLMSI.ThirdNetworkNodeDiameterAddress: %w", err)
		}
		li.ThirdNetworkNodeDiameterAddress = node
	}

	// ImsNodeIndicator
	li.ImsNodeIndicator = boolToNullPtr(s.LocationInfoWithLMSI.ImsNodeIndicator)

	// Smsf3gppNumber
	if s.LocationInfoWithLMSI.Smsf3gppNumber != "" {
		encoded, err := encodeAddressField(s.LocationInfoWithLMSI.Smsf3gppNumber, s.LocationInfoWithLMSI.Smsf3gppNumberNature, s.LocationInfoWithLMSI.Smsf3gppNumberPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding Smsf3gppNumber: %w", err)
		}
		v := encoded
		li.Smsf3gppNumber = &v
	}

	// Smsf3gppDiameterAddress
	if s.LocationInfoWithLMSI.Smsf3gppDiameterAddress != nil {
		node, err := convertNetworkNodeDiameterAddressToWire(s.LocationInfoWithLMSI.Smsf3gppDiameterAddress)
		if err != nil {
			return nil, fmt.Errorf("LocationInfoWithLMSI.Smsf3gppDiameterAddress: %w", err)
		}
		li.Smsf3gppDiameterAddress = node
	}

	// SmsfNon3gppNumber
	if s.LocationInfoWithLMSI.SmsfNon3gppNumber != "" {
		encoded, err := encodeAddressField(s.LocationInfoWithLMSI.SmsfNon3gppNumber, s.LocationInfoWithLMSI.SmsfNon3gppNumberNature, s.LocationInfoWithLMSI.SmsfNon3gppNumberPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding SmsfNon3gppNumber: %w", err)
		}
		v := encoded
		li.SmsfNon3gppNumber = &v
	}

	// SmsfNon3gppDiameterAddress
	if s.LocationInfoWithLMSI.SmsfNon3gppDiameterAddress != nil {
		node, err := convertNetworkNodeDiameterAddressToWire(s.LocationInfoWithLMSI.SmsfNon3gppDiameterAddress)
		if err != nil {
			return nil, fmt.Errorf("LocationInfoWithLMSI.SmsfNon3gppDiameterAddress: %w", err)
		}
		li.SmsfNon3gppDiameterAddress = node
	}

	// Smsf3gppAddressIndicator
	li.Smsf3gppAddressIndicator = boolToNullPtr(s.LocationInfoWithLMSI.Smsf3gppAddressIndicator)

	// SmsfNon3gppAddressIndicator
	li.SmsfNon3gppAddressIndicator = boolToNullPtr(s.LocationInfoWithLMSI.SmsfNon3gppAddressIndicator)

	out := &gsm_map.RoutingInfoForSMRes{
		Imsi:                 imsiBytes,
		LocationInfoWithLMSI: li,
	}

	// IpSmGwGuidance
	if s.IpSmGwGuidance != nil {
		gw, err := convertIpSmGwGuidanceToWire(s.IpSmGwGuidance)
		if err != nil {
			return nil, fmt.Errorf("IpSmGwGuidance: %w", err)
		}
		out.IpSmGwGuidance = gw
	}

	return out, nil
}

func convertResToSriSmRes(res *gsm_map.RoutingInfoForSMRes) (*SriSmRes, error) {
	imsi, err := decodeIdentityDigits(identityIMSI, res.Imsi)
	if err != nil {
		return nil, fmt.Errorf("decoding IMSI: %w", err)
	}

	nnn, nnnNature, nnnPlan, err := decodeAddressWithDigits(res.LocationInfoWithLMSI.NetworkNodeNumber, ErrSriSmResMissingNetworkNodeNumber)
	if err != nil {
		return nil, fmt.Errorf("decoding NetworkNodeNumber: %w", err)
	}

	li := LocationInfoWithLMSI{
		NetworkNodeNumber:       nnn,
		NetworkNodeNumberNature: nnnNature,
		NetworkNodeNumberPlan:   nnnPlan,
	}

	// LMSI
	if res.LocationInfoWithLMSI.Lmsi != nil {
		li.LMSI = HexBytes(*res.LocationInfoWithLMSI.Lmsi)
	}

	// GprsNodeIndicator
	li.GprsNodeIndicator = nullPtrToBool(res.LocationInfoWithLMSI.GprsNodeIndicator)

	// AdditionalNumber
	if res.LocationInfoWithLMSI.AdditionalNumber != nil {
		an, err := convertWireToAdditionalNumber(res.LocationInfoWithLMSI.AdditionalNumber)
		if err != nil {
			return nil, fmt.Errorf("decoding AdditionalNumber: %w", err)
		}
		li.AdditionalNumber = an
	}

	// NetworkNodeDiameterAddress
	if res.LocationInfoWithLMSI.NetworkNodeDiameterAddress != nil {
		li.NetworkNodeDiameterAddress = convertWireToNetworkNodeDiameterAddress(res.LocationInfoWithLMSI.NetworkNodeDiameterAddress)
	}

	// AdditionalNetworkNodeDiameterAddress
	if res.LocationInfoWithLMSI.AdditionalNetworkNodeDiameterAddress != nil {
		li.AdditionalNetworkNodeDiameterAddress = convertWireToNetworkNodeDiameterAddress(res.LocationInfoWithLMSI.AdditionalNetworkNodeDiameterAddress)
	}

	// ThirdNumber
	if res.LocationInfoWithLMSI.ThirdNumber != nil {
		tn, err := convertWireToAdditionalNumber(res.LocationInfoWithLMSI.ThirdNumber)
		if err != nil {
			return nil, fmt.Errorf("decoding ThirdNumber: %w", err)
		}
		li.ThirdNumber = tn
	}

	// ThirdNetworkNodeDiameterAddress
	if res.LocationInfoWithLMSI.ThirdNetworkNodeDiameterAddress != nil {
		li.ThirdNetworkNodeDiameterAddress = convertWireToNetworkNodeDiameterAddress(res.LocationInfoWithLMSI.ThirdNetworkNodeDiameterAddress)
	}

	// ImsNodeIndicator
	li.ImsNodeIndicator = nullPtrToBool(res.LocationInfoWithLMSI.ImsNodeIndicator)

	// Smsf3gppNumber
	if res.LocationInfoWithLMSI.Smsf3gppNumber != nil {
		num, nature, plan, err := decodeAddressWithDigits(*res.LocationInfoWithLMSI.Smsf3gppNumber, ErrSriSmResSmsf3gppNumberDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding Smsf3gppNumber: %w", err)
		}
		li.Smsf3gppNumber = num
		li.Smsf3gppNumberNature = nature
		li.Smsf3gppNumberPlan = plan
	}

	// Smsf3gppDiameterAddress
	if res.LocationInfoWithLMSI.Smsf3gppDiameterAddress != nil {
		li.Smsf3gppDiameterAddress = convertWireToNetworkNodeDiameterAddress(res.LocationInfoWithLMSI.Smsf3gppDiameterAddress)
	}

	// SmsfNon3gppNumber
	if res.LocationInfoWithLMSI.SmsfNon3gppNumber != nil {
		num, nature, plan, err := decodeAddressWithDigits(*res.LocationInfoWithLMSI.SmsfNon3gppNumber, ErrSriSmResSmsfNon3gppNumberDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding SmsfNon3gppNumber: %w", err)
		}
		li.SmsfNon3gppNumber = num
		li.SmsfNon3gppNumberNature = nature
		li.SmsfNon3gppNumberPlan = plan
	}

	// SmsfNon3gppDiameterAddress
	if res.LocationInfoWithLMSI.SmsfNon3gppDiameterAddress != nil {
		li.SmsfNon3gppDiameterAddress = convertWireToNetworkNodeDiameterAddress(res.LocationInfoWithLMSI.SmsfNon3gppDiameterAddress)
	}

	// Smsf3gppAddressIndicator
	li.Smsf3gppAddressIndicator = nullPtrToBool(res.LocationInfoWithLMSI.Smsf3gppAddressIndicator)

	// SmsfNon3gppAddressIndicator
	li.SmsfNon3gppAddressIndicator = nullPtrToBool(res.LocationInfoWithLMSI.SmsfNon3gppAddressIndicator)

	resp := &SriSmRes{
		IMSI:                 imsi,
		LocationInfoWithLMSI: li,
	}

	// IpSmGwGuidance
	if res.IpSmGwGuidance != nil {
		gw, err := convertWireToIpSmGwGuidance(res.IpSmGwGuidance)
		if err != nil {
			return nil, fmt.Errorf("decoding IpSmGwGuidance: %w", err)
		}
		resp.IpSmGwGuidance = gw
	}

	return resp, nil
}
