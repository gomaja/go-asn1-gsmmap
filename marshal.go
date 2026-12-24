package gsmmap

import (
	"fmt"

	phase2 "github.com/gomaja/go-asn1/telecom/ss7/gsm_map/gsm0902_v4_19_1"
	"github.com/gomaja/go-asn1/telecom/ss7/gsm_map/runtime/ber"
)

// Every Marshal encodes its current typed value with ber.WithoutBERReplay, so
// no received form is replayed and the output uses definite lengths throughout.
// TS 29.002 values meet 3GPP TS 29.002 V19.1.0 §17.1.1; SendAuthenticationInfoV2
// and its result use GSM 09.02 V4.19.1 §14.1.1. Both profiles require primitive
// OCTET STRING and BIT STRING values, short-form definite lengths below 128
// octets, and long-form lengths using the fewest octets. go-asn1 enforces the
// source profile on decode, including opaque entries supplied by the caller.
// Indefinite lengths remain allowed on decode (ITU-T X.690 (02/2021)
// §8.1.3.6; GSM 09.02 V4.19.1 §14.1.1).

// Marshal encodes SriSm into BER-encoded bytes.
func (s *SriSm) Marshal() ([]byte, error) {
	arg, err := convertSriSmToArg(s)
	if err != nil {
		return nil, fmt.Errorf("converting SriSm: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding RoutingInfoForSMArg: %w", err)
	}
	return data, nil
}

// Marshal encodes SriSmRes into BER-encoded bytes.
func (s *SriSmRes) Marshal() ([]byte, error) {
	if s == nil {
		return nil, ErrNilArgument
	}
	res, err := convertSriSmResToRes(s)
	if err != nil {
		return nil, fmt.Errorf("converting SriSmRes: %w", err)
	}
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding RoutingInfoForSMRes: %w", err)
	}
	return data, nil
}

// Marshal encodes MtFsm into BER-encoded bytes.
func (m *MtFsm) Marshal() ([]byte, error) {
	arg, err := convertMtFsmToArg(m)
	if err != nil {
		return nil, fmt.Errorf("converting MtFsm: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding MTForwardSMArg: %w", err)
	}
	return data, nil
}

// Marshal encodes MtFsmRes into BER-encoded bytes.
func (r *MtFsmRes) Marshal() ([]byte, error) {
	if r == nil {
		return nil, ErrNilArgument
	}
	res := convertMtFsmResToRes(r)
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding MTForwardSMRes: %w", err)
	}
	return data, nil
}

// Marshal encodes MoFsm into BER-encoded bytes.
func (m *MoFsm) Marshal() ([]byte, error) {
	arg, err := convertMoFsmToArg(m)
	if err != nil {
		return nil, fmt.Errorf("converting MoFsm: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding MOForwardSMArg: %w", err)
	}
	return data, nil
}

// Marshal encodes MoFsmRes into BER-encoded bytes.
func (r *MoFsmRes) Marshal() ([]byte, error) {
	if r == nil {
		return nil, ErrNilArgument
	}
	res := convertMoFsmResToRes(r)
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding MOForwardSMRes: %w", err)
	}
	return data, nil
}

// Marshal encodes UpdateLocation into BER-encoded bytes.
func (u *UpdateLocation) Marshal() ([]byte, error) {
	arg, err := convertUpdateLocationToArg(u)
	if err != nil {
		return nil, fmt.Errorf("converting UpdateLocation: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding UpdateLocationArg: %w", err)
	}
	return data, nil
}

// Marshal encodes UpdateLocationRes into BER-encoded bytes.
func (u *UpdateLocationRes) Marshal() ([]byte, error) {
	if u == nil {
		return nil, ErrNilArgument
	}
	res, err := convertUpdateLocationResToRes(u)
	if err != nil {
		return nil, fmt.Errorf("converting UpdateLocationRes: %w", err)
	}
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding UpdateLocationRes: %w", err)
	}
	return data, nil
}

// Marshal encodes UpdateGprsLocation into BER-encoded bytes.
func (u *UpdateGprsLocation) Marshal() ([]byte, error) {
	arg, err := convertUpdateGprsLocationToArg(u)
	if err != nil {
		return nil, fmt.Errorf("converting UpdateGprsLocation: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding UpdateGprsLocationArg: %w", err)
	}
	return data, nil
}

// Marshal encodes UpdateGprsLocationRes into BER-encoded bytes.
func (u *UpdateGprsLocationRes) Marshal() ([]byte, error) {
	if u == nil {
		return nil, ErrNilArgument
	}
	res, err := convertUpdateGprsLocationResToRes(u)
	if err != nil {
		return nil, fmt.Errorf("converting UpdateGprsLocationRes: %w", err)
	}
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding UpdateGprsLocationRes: %w", err)
	}
	return data, nil
}

// Marshal encodes AnyTimeInterrogation into BER-encoded bytes.
func (a *AnyTimeInterrogation) Marshal() ([]byte, error) {
	arg, err := convertATIToArg(a)
	if err != nil {
		return nil, fmt.Errorf("converting AnyTimeInterrogation: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding AnyTimeInterrogationArg: %w", err)
	}
	return data, nil
}

// Marshal encodes AnyTimeInterrogationRes into BER-encoded bytes.
func (a *AnyTimeInterrogationRes) Marshal() ([]byte, error) {
	if a == nil {
		return nil, ErrNilArgument
	}
	res, err := convertATIResToRes(a)
	if err != nil {
		return nil, fmt.Errorf("converting AnyTimeInterrogationRes: %w", err)
	}
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding AnyTimeInterrogationRes: %w", err)
	}
	return data, nil
}

// Marshal encodes ProvideSubscriberInfo (opCode 70) into BER-encoded bytes.
func (p *ProvideSubscriberInfo) Marshal() ([]byte, error) {
	arg, err := convertProvideSubscriberInfoToArg(p)
	if err != nil {
		return nil, fmt.Errorf("converting ProvideSubscriberInfo: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding ProvideSubscriberInfoArg: %w", err)
	}
	return data, nil
}

// Marshal encodes ProvideSubscriberInfoRes (opCode 70) into BER-encoded bytes.
func (p *ProvideSubscriberInfoRes) Marshal() ([]byte, error) {
	if p == nil {
		return nil, ErrNilArgument
	}
	res, err := convertProvideSubscriberInfoResToRes(p)
	if err != nil {
		return nil, fmt.Errorf("converting ProvideSubscriberInfoRes: %w", err)
	}
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding ProvideSubscriberInfoRes: %w", err)
	}
	return data, nil
}

// Marshal encodes SriRes into BER-encoded bytes.
func (s *SriRes) Marshal() ([]byte, error) {
	if s == nil {
		return nil, ErrNilArgument
	}
	res, err := convertSriResToRes(s)
	if err != nil {
		return nil, fmt.Errorf("converting SriRes: %w", err)
	}
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding SendRoutingInfoRes: %w", err)
	}
	return data, nil
}

// Marshal encodes Sri into BER-encoded bytes.
func (s *Sri) Marshal() ([]byte, error) {
	arg, err := convertSriToArg(s)
	if err != nil {
		return nil, fmt.Errorf("converting Sri: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding SendRoutingInfoArg: %w", err)
	}
	return data, nil
}

// Marshal encodes InformServiceCentre into BER-encoded bytes.
// InformServiceCentre (opCode 63) is a one-way MAP operation; no response is
// defined in 3GPP TS 29.002.
func (i *InformServiceCentre) Marshal() ([]byte, error) {
	arg, err := convertInformServiceCentreToArg(i)
	if err != nil {
		return nil, fmt.Errorf("converting InformServiceCentre: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding InformServiceCentreArg: %w", err)
	}
	return data, nil
}

// Marshal encodes AlertServiceCentre into BER-encoded bytes.
// AlertServiceCentre (opCode 64) per 3GPP TS 29.002: Invoke carries the
// arg; the response is an empty RETURN RESULT (no parameters), so no
// response Marshal is defined on the public API.
func (a *AlertServiceCentre) Marshal() ([]byte, error) {
	arg, err := convertAlertServiceCentreToArg(a)
	if err != nil {
		return nil, fmt.Errorf("converting AlertServiceCentre: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding AlertServiceCentreArg: %w", err)
	}
	return data, nil
}

// Marshal encodes PurgeMS (opCode 67) into BER-encoded bytes.
func (p *PurgeMS) Marshal() ([]byte, error) {
	arg, err := convertPurgeMSToArg(p)
	if err != nil {
		return nil, fmt.Errorf("converting PurgeMS: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding PurgeMSArg: %w", err)
	}
	return data, nil
}

// Marshal encodes PurgeMSRes (opCode 67) into BER-encoded bytes.
func (r *PurgeMSRes) Marshal() ([]byte, error) {
	if r == nil {
		return nil, ErrNilArgument
	}
	res := convertPurgeMSResToWire(r)
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding PurgeMSRes: %w", err)
	}
	return data, nil
}

// Marshal encodes SendAuthenticationInfo (opCode 56) into BER-encoded bytes.
func (s *SendAuthenticationInfo) Marshal() ([]byte, error) {
	arg, err := convertSendAuthenticationInfoToArg(s)
	if err != nil {
		return nil, fmt.Errorf("converting SendAuthenticationInfo: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding SendAuthenticationInfoArg: %w", err)
	}
	return data, nil
}

// Marshal encodes SendAuthenticationInfoRes (opCode 56) into BER-encoded bytes.
func (s *SendAuthenticationInfoRes) Marshal() ([]byte, error) {
	if s == nil {
		return nil, ErrNilArgument
	}
	res, err := convertSendAuthenticationInfoResToRes(s)
	if err != nil {
		return nil, fmt.Errorf("converting SendAuthenticationInfoRes: %w", err)
	}
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding SendAuthenticationInfoRes: %w", err)
	}
	return data, nil
}

// Marshal encodes the v2 bare IMSI argument (GSM 09.02 V4.19.1 §14.7.1)
// using the source edition's BER profile (§14.1.1).
func (s *SendAuthenticationInfoV2) Marshal() ([]byte, error) {
	arg, err := convertSendAuthenticationInfoV2ToArg(s)
	if err != nil {
		return nil, fmt.Errorf("converting SendAuthenticationInfoV2: %w", err)
	}
	data, err := phase2.MarshalBERSendAuthenticationInfoArg(arg, ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding SendAuthenticationInfoV2: %w", err)
	}
	return data, nil
}

// Marshal encodes the v2 AuthenticationSetList (GSM 09.02 V4.19.1 §14.7.1)
// using the source edition's BER profile (§14.1.1).
func (s *SendAuthenticationInfoV2Res) Marshal() ([]byte, error) {
	if s == nil {
		return nil, ErrNilArgument
	}
	list := convertSendAuthenticationInfoV2ResToRes(s)
	data, err := phase2.MarshalBERSendAuthenticationInfoRes(list, ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding SendAuthenticationInfoV2Res: %w", err)
	}
	return data, nil
}

// Marshal encodes CancelLocation (opCode 3) into BER-encoded bytes.
func (c *CancelLocation) Marshal() ([]byte, error) {
	arg, err := convertCancelLocationToArg(c)
	if err != nil {
		return nil, fmt.Errorf("converting CancelLocation: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding CancelLocationArg: %w", err)
	}
	return data, nil
}

// Marshal encodes CancelLocationRes (opCode 3) into BER-encoded bytes.
func (r *CancelLocationRes) Marshal() ([]byte, error) {
	if r == nil {
		return nil, ErrNilArgument
	}
	res := convertCancelLocationResToWire(r)
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding CancelLocationRes: %w", err)
	}
	return data, nil
}

// Marshal encodes InsertSubscriberDataArg (opCode 7) into BER-encoded bytes.
func (a *InsertSubscriberDataArg) Marshal() ([]byte, error) {
	arg, err := convertInsertSubscriberDataArgToWire(a)
	if err != nil {
		return nil, fmt.Errorf("converting InsertSubscriberDataArg: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding InsertSubscriberDataArg: %w", err)
	}
	return data, nil
}

// Marshal encodes InsertSubscriberDataRes (opCode 7) into BER-encoded bytes.
func (r *InsertSubscriberDataRes) Marshal() ([]byte, error) {
	res, err := convertInsertSubscriberDataResToWire(r)
	if err != nil {
		return nil, fmt.Errorf("converting InsertSubscriberDataRes: %w", err)
	}
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding InsertSubscriberDataRes: %w", err)
	}
	return data, nil
}

// Marshal encodes ProvideSubscriberLocationArg (opCode 83) into
// BER-encoded bytes.
func (a *ProvideSubscriberLocationArg) Marshal() ([]byte, error) {
	arg, err := convertProvideSubscriberLocationArgToWire(a)
	if err != nil {
		return nil, fmt.Errorf("converting ProvideSubscriberLocationArg: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding ProvideSubscriberLocationArg: %w", err)
	}
	return data, nil
}

// Marshal encodes ProvideSubscriberLocationRes (opCode 83) into
// BER-encoded bytes.
func (r *ProvideSubscriberLocationRes) Marshal() ([]byte, error) {
	res, err := convertProvideSubscriberLocationResToWire(r)
	if err != nil {
		return nil, fmt.Errorf("converting ProvideSubscriberLocationRes: %w", err)
	}
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding ProvideSubscriberLocationRes: %w", err)
	}
	return data, nil
}

// Marshal encodes SubscriberLocationReportArg (opCode 86) into
// BER-encoded bytes.
func (a *SubscriberLocationReportArg) Marshal() ([]byte, error) {
	arg, err := convertSubscriberLocationReportArgToWire(a)
	if err != nil {
		return nil, fmt.Errorf("converting SubscriberLocationReportArg: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding SubscriberLocationReportArg: %w", err)
	}
	return data, nil
}

// Marshal encodes SubscriberLocationReportRes (opCode 86) into
// BER-encoded bytes.
func (r *SubscriberLocationReportRes) Marshal() ([]byte, error) {
	res, err := convertSubscriberLocationReportResToWire(r)
	if err != nil {
		return nil, fmt.Errorf("converting SubscriberLocationReportRes: %w", err)
	}
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding SubscriberLocationReportRes: %w", err)
	}
	return data, nil
}

// Marshal encodes SendRoutingInfoForLCS-Arg (opCode 85) into
// BER-encoded bytes.
func (s *SriLcs) Marshal() ([]byte, error) {
	arg, err := convertSriLcsToArg(s)
	if err != nil {
		return nil, fmt.Errorf("converting SriLcs: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding RoutingInfoForLCSArg: %w", err)
	}
	return data, nil
}

// Marshal encodes SendRoutingInfoForLCS-Res (opCode 85) into
// BER-encoded bytes.
func (s *SriLcsRes) Marshal() ([]byte, error) {
	res, err := convertSriLcsResToRes(s)
	if err != nil {
		return nil, fmt.Errorf("converting SriLcsRes: %w", err)
	}
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding RoutingInfoForLCSRes: %w", err)
	}
	return data, nil
}

// Marshal encodes ReportSMDeliveryStatus-Arg (opCode 47) into
// BER-encoded bytes.
func (r *ReportSMDeliveryStatus) Marshal() ([]byte, error) {
	arg, err := convertReportSMDeliveryStatusToArg(r)
	if err != nil {
		return nil, fmt.Errorf("converting ReportSMDeliveryStatus: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding ReportSMDeliveryStatusArg: %w", err)
	}
	return data, nil
}

// Marshal encodes ReportSMDeliveryStatus-Res (opCode 47) into
// BER-encoded bytes.
func (r *ReportSMDeliveryStatusRes) Marshal() ([]byte, error) {
	res, err := convertReportSMDeliveryStatusResToRes(r)
	if err != nil {
		return nil, fmt.Errorf("converting ReportSMDeliveryStatusRes: %w", err)
	}
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding ReportSMDeliveryStatusRes: %w", err)
	}
	return data, nil
}

// Marshal encodes USSD-Arg (opCode 59, 60 or 61) into BER-encoded bytes.
func (a *USSDArg) Marshal() ([]byte, error) {
	arg, err := convertUSSDArgToWire(a)
	if err != nil {
		return nil, fmt.Errorf("converting USSDArg: %w", err)
	}
	data, err := arg.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding USSDArg: %w", err)
	}
	return data, nil
}

// Marshal encodes USSD-Res (opCode 59 or 60) into BER-encoded bytes.
func (r *USSDRes) Marshal() ([]byte, error) {
	res, err := convertUSSDResToWire(r)
	if err != nil {
		return nil, fmt.Errorf("converting USSDRes: %w", err)
	}
	data, err := res.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding USSDRes: %w", err)
	}
	return data, nil
}

// Marshal encodes DeleteSubscriberDataArg into BER-encoded bytes.
func (v *DeleteSubscriberDataArg) Marshal() ([]byte, error) {
	wire, err := convertDeleteSubscriberDataArgToWire(v)
	if err != nil {
		return nil, fmt.Errorf("converting DeleteSubscriberDataArg: %w", err)
	}
	data, err := wire.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding DeleteSubscriberDataArg: %w", err)
	}
	return data, nil
}

// Marshal encodes DeleteSubscriberDataRes into BER-encoded bytes.
func (v *DeleteSubscriberDataRes) Marshal() ([]byte, error) {
	wire, err := convertDeleteSubscriberDataResToWire(v)
	if err != nil {
		return nil, fmt.Errorf("converting DeleteSubscriberDataRes: %w", err)
	}
	data, err := wire.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding DeleteSubscriberDataRes: %w", err)
	}
	return data, nil
}

// Marshal encodes ResetArg into BER-encoded bytes.
func (v *ResetArg) Marshal() ([]byte, error) {
	wire, err := convertResetArgToWire(v)
	if err != nil {
		return nil, fmt.Errorf("converting ResetArg: %w", err)
	}
	data, err := wire.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding ResetArg: %w", err)
	}
	return data, nil
}

// Marshal encodes CheckIMEIArg into BER-encoded bytes.
func (v *CheckIMEIArg) Marshal() ([]byte, error) {
	wire, err := convertCheckIMEIArgToWire(v)
	if err != nil {
		return nil, fmt.Errorf("converting CheckIMEIArg: %w", err)
	}
	data, err := wire.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding CheckIMEIArg: %w", err)
	}
	return data, nil
}

// Marshal encodes CheckIMEIRes into BER-encoded bytes.
func (v *CheckIMEIRes) Marshal() ([]byte, error) {
	wire, err := convertCheckIMEIResToWire(v)
	if err != nil {
		return nil, fmt.Errorf("converting CheckIMEIRes: %w", err)
	}
	data, err := wire.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding CheckIMEIRes: %w", err)
	}
	return data, nil
}

// Marshal encodes ReadyForSMArg into BER-encoded bytes.
func (v *ReadyForSMArg) Marshal() ([]byte, error) {
	wire, err := convertReadyForSMArgToWire(v)
	if err != nil {
		return nil, fmt.Errorf("converting ReadyForSMArg: %w", err)
	}
	data, err := wire.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding ReadyForSMArg: %w", err)
	}
	return data, nil
}

// Marshal encodes ReadyForSMRes into BER-encoded bytes.
func (v *ReadyForSMRes) Marshal() ([]byte, error) {
	wire, err := convertReadyForSMResToWire(v)
	if err != nil {
		return nil, fmt.Errorf("converting ReadyForSMRes: %w", err)
	}
	data, err := wire.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding ReadyForSMRes: %w", err)
	}
	return data, nil
}

// Marshal encodes ActivateTraceModeArg (opCode 50) into BER.
func (v *ActivateTraceModeArg) Marshal() ([]byte, error) {
	w, err := convertActivateTraceModeArgToWire(v)
	if err != nil {
		return nil, fmt.Errorf("converting ActivateTraceModeArg: %w", err)
	}
	b, err := w.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding ActivateTraceModeArg: %w", err)
	}
	return b, nil
}

// Marshal encodes ActivateTraceModeRes (opCode 50) into BER.
func (v *ActivateTraceModeRes) Marshal() ([]byte, error) {
	w, err := convertActivateTraceModeResToWire(v)
	if err != nil {
		return nil, fmt.Errorf("converting ActivateTraceModeRes: %w", err)
	}
	b, err := w.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding ActivateTraceModeRes: %w", err)
	}
	return b, nil
}

// Marshal encodes DeactivateTraceModeArg (opCode 51) into BER.
func (v *DeactivateTraceModeArg) Marshal() ([]byte, error) {
	w, err := convertDeactivateTraceModeArgToWire(v)
	if err != nil {
		return nil, fmt.Errorf("converting DeactivateTraceModeArg: %w", err)
	}
	b, err := w.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding DeactivateTraceModeArg: %w", err)
	}
	return b, nil
}

// Marshal encodes DeactivateTraceModeRes (opCode 51) into BER.
func (v *DeactivateTraceModeRes) Marshal() ([]byte, error) {
	w, err := convertDeactivateTraceModeResToWire(v)
	if err != nil {
		return nil, fmt.Errorf("converting DeactivateTraceModeRes: %w", err)
	}
	b, err := w.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding DeactivateTraceModeRes: %w", err)
	}
	return b, nil
}

// Marshal encodes MAP-DialoguePDU (TS 29.002 V19.1.0 §17.4) with minimal
// definite lengths (§17.1.1), omitting extension containers and additions.
func (p *DialoguePDU) Marshal() ([]byte, error) {
	wire, err := convertDialoguePDUToWire(p)
	if err != nil {
		return nil, fmt.Errorf("converting DialoguePDU: %w", err)
	}
	data, err := wire.MarshalBER(ber.WithoutBERReplay())
	if err != nil {
		return nil, fmt.Errorf("encoding MAPDialoguePDU: %w", err)
	}
	return data, nil
}
