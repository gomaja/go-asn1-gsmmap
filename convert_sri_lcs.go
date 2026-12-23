// convert_sri_lcs.go
//
// Top-level converters for SendRoutingInfoForLCS (opCode 85):
// RoutingInfoForLCS-Arg and -Res. The GMLC → HLR location-routing
// query that precedes ProvideSubscriberLocation (83). Reuses the shared
// SubscriberIdentity CHOICE converter, the LCSLocationInfo converter
// (from the SubscriberLocationReport work), the ISDN-address helpers,
// and the gsn IP codec. Marshal()/Parse() entry points live in
// marshal.go / parse.go.

package gsmmap

import (
	"fmt"

	"github.com/gomaja/go-asn1/telecom/ss7/gsm_map"

	"github.com/gomaja/go-asn1-gsmmap/gsn"
)

// ============================================================================
// RoutingInfoForLCS-Arg
// ============================================================================

func convertSriLcsToArg(a *SriLcs) (*gsm_map.RoutingInfoForLCSArg, error) {
	if a == nil {
		return nil, ErrSriLcsNil
	}
	if a.MlcNumber == "" {
		return nil, ErrSriLcsMlcNumberEmpty
	}
	mlc, err := encodeAddressField(a.MlcNumber, a.MlcNumberNature, a.MlcNumberPlan)
	if err != nil {
		return nil, fmt.Errorf("encoding SriLcs.MlcNumber: %w", err)
	}
	target, err := convertSubscriberIdentityToWire(a.TargetMS)
	if err != nil {
		return nil, fmt.Errorf("SriLcs.TargetMS: %w", err)
	}
	return &gsm_map.RoutingInfoForLCSArg{
		MlcNumber: mlc,
		TargetMS:  target,
	}, nil
}

func convertArgToSriLcs(w *gsm_map.RoutingInfoForLCSArg) (*SriLcs, error) {
	if w == nil {
		return nil, ErrSriLcsNil
	}
	mlc, nature, plan, err := decodeAddressWithDigits(w.MlcNumber, ErrSriLcsMlcNumberEmpty)
	if err != nil {
		return nil, fmt.Errorf("decoding SriLcs.MlcNumber: %w", err)
	}
	target, err := convertWireToSubscriberIdentity(w.TargetMS)
	if err != nil {
		return nil, fmt.Errorf("SriLcs.TargetMS: %w", err)
	}
	return &SriLcs{
		MlcNumber:       mlc,
		MlcNumberNature: nature,
		MlcNumberPlan:   plan,
		TargetMS:        target,
	}, nil
}

// ============================================================================
// RoutingInfoForLCS-Res
// ============================================================================

func convertSriLcsResToRes(r *SriLcsRes) (*gsm_map.RoutingInfoForLCSRes, error) {
	if r == nil {
		return nil, ErrSriLcsResNil
	}
	target, err := convertSubscriberIdentityToWire(r.TargetMS)
	if err != nil {
		return nil, fmt.Errorf("SriLcsRes.TargetMS: %w", err)
	}
	locInfo, err := convertLCSLocationInfoToWire(&r.LcsLocationInfo)
	if err != nil {
		return nil, fmt.Errorf("SriLcsRes.LcsLocationInfo: %w", err)
	}

	out := &gsm_map.RoutingInfoForLCSRes{
		TargetMS:        target,
		LcsLocationInfo: *locInfo,
	}

	if err := encodeOptionalGSN(r.VGmlcAddress, "SriLcsRes.VGmlcAddress", &out.VGmlcAddress); err != nil {
		return nil, err
	}
	if err := encodeOptionalGSN(r.HGmlcAddress, "SriLcsRes.HGmlcAddress", &out.HGmlcAddress); err != nil {
		return nil, err
	}
	if err := encodeOptionalGSN(r.PprAddress, "SriLcsRes.PprAddress", &out.PprAddress); err != nil {
		return nil, err
	}
	// TS 29.002 V19.1.0 §13A.1.3 requires capability information in
	// the HLR. Only the additional number must accompany the address.
	if r.AdditionalVGmlcAddress != "" && locInfo.AdditionalNumber == nil {
		return nil, ErrLCSMissingAdditionalNumber
	}
	if err := encodeOptionalGSN(r.AdditionalVGmlcAddress, "SriLcsRes.AdditionalVGmlcAddress", &out.AdditionalVGmlcAddress); err != nil {
		return nil, err
	}
	return out, nil
}

func convertResToSriLcsRes(w *gsm_map.RoutingInfoForLCSRes) (*SriLcsRes, error) {
	if w == nil {
		return nil, ErrSriLcsResNil
	}
	target, err := convertWireToSubscriberIdentity(w.TargetMS)
	if err != nil {
		return nil, fmt.Errorf("SriLcsRes.TargetMS: %w", err)
	}
	locInfo, err := convertWireToLCSLocationInfo(&w.LcsLocationInfo)
	if err != nil {
		return nil, fmt.Errorf("SriLcsRes.LcsLocationInfo: %w", err)
	}

	out := &SriLcsRes{
		TargetMS:        target,
		LcsLocationInfo: *locInfo,
	}

	if out.VGmlcAddress, err = decodeOptionalGSN(w.VGmlcAddress, "SriLcsRes.VGmlcAddress"); err != nil {
		return nil, err
	}
	if out.HGmlcAddress, err = decodeOptionalGSN(w.HGmlcAddress, "SriLcsRes.HGmlcAddress"); err != nil {
		return nil, err
	}
	if out.PprAddress, err = decodeOptionalGSN(w.PprAddress, "SriLcsRes.PprAddress"); err != nil {
		return nil, err
	}
	if out.AdditionalVGmlcAddress, err = decodeOptionalGSN(w.AdditionalVGmlcAddress, "SriLcsRes.AdditionalVGmlcAddress"); err != nil {
		return nil, err
	}
	return out, nil
}

// encodeOptionalGSN builds an optional GSN-Address field from an IP
// string ("" = absent), assigning the wire pointer in place.
func encodeOptionalGSN(ipStr, field string, dst **gsm_map.GSNAddress) error {
	if ipStr == "" {
		return nil
	}
	b, err := gsn.Build(ipStr)
	if err != nil {
		return fmt.Errorf("encoding %s: %w", field, err)
	}
	v := b
	*dst = &v
	return nil
}

// decodeOptionalGSN parses an optional GSN-Address field to an IP string
// (nil pointer = "" absent).
func decodeOptionalGSN(src *gsm_map.GSNAddress, field string) (string, error) {
	if src == nil {
		return "", nil
	}
	s, err := gsn.Parse(*src)
	if err != nil {
		return "", fmt.Errorf("decoding %s: %w", field, err)
	}
	return s, nil
}
