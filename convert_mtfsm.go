package gsmmap

import (
	"fmt"

	gsm_map "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
	sms "github.com/gomaja/go-sms"
	"github.com/gomaja/go-sms/encoding/tpdu"
)

// --- MT-ForwardSM ---

func convertMtFsmToArg(m *MtFsm) (*gsm_map.MTForwardSMArg, error) {
	if m == nil {
		return nil, ErrNilArgument
	}
	// sm-RP-DA and sm-RP-OA are non-OPTIONAL CHOICEs in MT-ForwardSM-Arg
	// per 3GPP TS 29.002 v19.1.0 clause 17.7.6.
	smRpDa, err := convertSmRpDaToWire(&m.SmRpDa)
	if err != nil {
		return nil, err
	}
	smRpOa, err := convertSmRpOaToWire(&m.SmRpOa)
	if err != nil {
		return nil, err
	}

	// TS 29.002 V19.1.0 §12.9.3. Subsequent transfers omit both addresses.
	if m.SmRpDa.ServiceCentreAddressDA != "" || m.SmRpOa.MSISDN != "" || m.SmRpDa.NoSmRpDa != m.SmRpOa.NoSmRpOa {
		return nil, ErrMtFsmAddresses
	}
	// TS 23.040 V19.0.0 §9.2.3.1 reserves 11. Only receivers interpret
	// it as SMS-DELIVER, so check the raw bits before SmsType maps them.
	if m.TPDU.FirstOctet&0x03 == 0x03 {
		return nil, fmt.Errorf("%w: reserved TP-MTI 11", ErrMtFsmUnexpectedTPDUType)
	}
	if err := validateMtForwardSMArgTPDU(m.TPDU); err != nil {
		return nil, err
	}
	tpduBytes, err := m.TPDU.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("marshaling TPDU: %w", err)
	}

	arg := &gsm_map.MTForwardSMArg{
		SmRPDA: smRpDa,
		SmRPOA: smRpOa,
		SmRPUI: tpduBytes,
	}

	arg.MoreMessagesToSend = boolToNullPtr(m.MoreMessagesToSend)

	// Optional fields (post-extension marker).
	if m.SmDeliveryTimer != nil {
		v := *m.SmDeliveryTimer

		val := gsm_map.SMDeliveryTimerValue(v)
		arg.SmDeliveryTimer = &val
	}
	if len(m.SmDeliveryStartTime) > 0 {
		v := gsm_map.Time(m.SmDeliveryStartTime)
		arg.SmDeliveryStartTime = &v
	}
	arg.SmsOverIPOnlyIndicator = boolToNullPtr(m.SmsOverIPOnlyIndicator)
	if m.CorrelationID != nil {
		// TS 29.002 V19.1.0 §12.9.3 carries the HLR-ID in SM RP DA's IMSI.
		if m.CorrelationID.HlrID != "" || m.SmRpDa.IMSI == "" || len(m.CorrelationID.SipUriA) == 0 {
			return nil, ErrCorrelationIDFields
		}
		cid, err := convertCorrelationIDToWire(m.CorrelationID)
		if err != nil {
			return nil, fmt.Errorf("encoding CorrelationID: %w", err)
		}
		arg.CorrelationID = cid
	}
	if len(m.MaximumRetransmissionTime) > 0 {
		// TS 29.002 V19.1.0 §12.9.3, SMS-GMSC Address.
		if m.SmsGmscAddress == "" {
			return nil, ErrMtFsmMissingSmsGmscAddress
		}
		v := gsm_map.Time(m.MaximumRetransmissionTime)
		arg.MaximumRetransmissionTime = &v
	}
	if m.SmsGmscAddress != "" {
		// TS 29.002 V19.1.0 §12.9.3 applies whenever the address is sent.
		if !validE164Digits(m.SmsGmscAddress) {
			return nil, ErrMtFsmInvalidSmsGmscAddress
		}
		encoded, err := encodeAddressField(m.SmsGmscAddress, m.SmsGmscAddressNature, m.SmsGmscAddressPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding SmsGmscAddress: %w", err)
		}
		v := encoded
		arg.SmsGmscAddress = &v
	}
	if m.SmsGmscDiameterAddress != nil {
		node, err := convertNetworkNodeDiameterAddressToWire(m.SmsGmscDiameterAddress)
		if err != nil {
			return nil, fmt.Errorf("MtFsm.SmsGmscDiameterAddress: %w", err)
		}
		arg.SmsGmscDiameterAddress = node
	}

	return arg, nil
}

func convertArgToMtFsm(arg *gsm_map.MTForwardSMArg) (*MtFsm, error) {
	var mtFsm MtFsm

	da, err := convertWireToSmRpDa(&arg.SmRPDA)
	if err != nil {
		return nil, err
	}
	mtFsm.SmRpDa = *da
	oa, err := convertWireToSmRpOa(&arg.SmRPOA)
	if err != nil {
		return nil, err
	}
	mtFsm.SmRpOa = *oa

	// Check TP-MTI before the decoder would have to guess the RP-ACK
	// versus RP-ERROR layout of an inadmissible SMS-SUBMIT-REPORT.
	if len(arg.SmRPUI) != 0 {
		if err := validateMtForwardSMArgTPDU(tpdu.TPDU{Direction: tpdu.MT, FirstOctet: tpdu.FirstOctet(arg.SmRPUI[0])}); err != nil {
			return nil, err
		}
	}
	tpduResult, tpduErr := sms.Unmarshal(arg.SmRPUI, sms.AsMT)
	if tpduErr != nil {
		return nil, fmt.Errorf("unmarshaling TPDU: %w", tpduErr)
	}
	if tpduResult == nil {
		return nil, fmt.Errorf("%w: unmarshaling TPDU: nil result", ErrTPDUDecodedNil)
	}
	mtFsm.TPDU = *tpduResult

	// MoreMessagesToSend
	mtFsm.MoreMessagesToSend = nullPtrToBool(arg.MoreMessagesToSend)

	// Optional fields (post-extension marker).
	if arg.SmDeliveryTimer != nil {
		v := int(*arg.SmDeliveryTimer)
		if int64(v) != *arg.SmDeliveryTimer {
			return nil, fmt.Errorf("decoding SmDeliveryTimer: %w: %d", ErrIntOverflow, *arg.SmDeliveryTimer)
		}
		mtFsm.SmDeliveryTimer = &v
	}
	// Time has SIZE (4) (3GPP TS 29.002 V19.1.0 §17.7.8); an empty one, which
	// only a tolerant Parse admits, reads as absent.
	if arg.SmDeliveryStartTime != nil && len(*arg.SmDeliveryStartTime) > 0 {
		mtFsm.SmDeliveryStartTime = HexBytes(*arg.SmDeliveryStartTime)
	}
	mtFsm.SmsOverIPOnlyIndicator = nullPtrToBool(arg.SmsOverIPOnlyIndicator)
	if arg.CorrelationID != nil {
		cid, err := convertWireToCorrelationID(arg.CorrelationID)
		if err != nil {
			return nil, fmt.Errorf("decoding CorrelationID: %w", err)
		}
		mtFsm.CorrelationID = cid
	}
	if arg.MaximumRetransmissionTime != nil && len(*arg.MaximumRetransmissionTime) > 0 {
		mtFsm.MaximumRetransmissionTime = HexBytes(*arg.MaximumRetransmissionTime)
	}
	if arg.SmsGmscAddress != nil {
		addr, nature, plan, err := decodeAddressWithDigits(*arg.SmsGmscAddress, ErrMtFsmSmsGmscAddressDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding SmsGmscAddress: %w", err)
		}
		mtFsm.SmsGmscAddress = addr
		mtFsm.SmsGmscAddressNature = nature
		mtFsm.SmsGmscAddressPlan = plan
	}
	if arg.SmsGmscDiameterAddress != nil {
		mtFsm.SmsGmscDiameterAddress = convertWireToNetworkNodeDiameterAddress(arg.SmsGmscDiameterAddress)
	}

	return &mtFsm, nil
}

// --- MT-ForwardSM Response ---

func convertMtFsmResToRes(r *MtFsmRes) *gsm_map.MTForwardSMRes {
	out := &gsm_map.MTForwardSMRes{}
	if len(r.SmRpUI) > 0 {
		v := gsm_map.SignalInfo(r.SmRpUI)
		out.SmRPUI = &v
	}
	return out
}

func convertResToMtFsmRes(res *gsm_map.MTForwardSMRes) *MtFsmRes {
	out := &MtFsmRes{}
	if res.SmRPUI != nil {
		out.SmRpUI = HexBytes(*res.SmRPUI)
	}
	return out
}
