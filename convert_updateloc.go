package gsmmap

import (
	"fmt"

	"github.com/gomaja/go-asn1-gsmmap/gsn"
	gsm_map "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
)

// --- UpdateLocation ---

func convertUpdateLocationToArg(u *UpdateLocation) (*gsm_map.UpdateLocationArg, error) {
	if u == nil {
		return nil, ErrNilArgument
	}
	// imsi, msc-Number and vlr-Number are mandatory in UpdateLocationArg
	// (3GPP TS 29.002 V19.1.0 §17.7.1). An empty IMSI fails in
	// encodeIdentityDigits with identity.ErrEmpty.
	if u.MscNumber == "" {
		return nil, ErrUpdateLocationMissingMscNumber
	}
	if u.VlrNumber == "" {
		return nil, ErrUpdateLocationMissingVlrNumber
	}

	imsiBytes, err := encodeIdentityDigits(identityIMSI, u.IMSI)
	if err != nil {
		return nil, fmt.Errorf(errEncodingIMSI, err)
	}

	mscNumber, err := encodeAddressField(u.MscNumber, u.MscNumberNature, u.MscNumberPlan)
	if err != nil {
		return nil, fmt.Errorf("encoding MscNumber: %w", err)
	}

	vlrNumber, err := encodeAddressField(u.VlrNumber, u.VlrNumberNature, u.VlrNumberPlan)
	if err != nil {
		return nil, fmt.Errorf("encoding VlrNumber: %w", err)
	}

	arg := &gsm_map.UpdateLocationArg{
		Imsi:      imsiBytes,
		MscNumber: mscNumber,
		VlrNumber: vlrNumber,
	}

	if u.VlrCapability != nil {
		vlrCap := &gsm_map.VLRCapability{}

		if u.VlrCapability.SupportedCamelPhases != nil {
			bs, err := convertCamelPhasesToBitString(u.VlrCapability.SupportedCamelPhases)
			if err != nil {
				return nil, fmt.Errorf("encoding SupportedCamelPhases: %w", err)
			}
			vlrCap.SupportedCamelPhases = &bs
		}

		if u.VlrCapability.SupportedLCSCapabilitySets != nil {
			bs, err := convertLCSCapsToBitString(u.VlrCapability.SupportedLCSCapabilitySets)
			if err != nil {
				return nil, fmt.Errorf("encoding SupportedLCSCapabilitySets: %w", err)
			}
			vlrCap.SupportedLCSCapabilitySets = &bs
		}

		vlrCap.SolsaSupportIndicator = boolToNullPtr(u.VlrCapability.SolsaSupportIndicator)

		if u.VlrCapability.IstSupportIndicator != nil {
			// Sender accepts defined values; receivers map values above 1 to istCommandSupported (3GPP TS 29.002 V19.1.0 §17.7.1).
			if *u.VlrCapability.IstSupportIndicator < ISTSupportIndicatorBasicISTSupported || *u.VlrCapability.IstSupportIndicator > ISTSupportIndicatorIstCommandSupported {
				return nil, fmt.Errorf("VlrCapability.IstSupportIndicator: %w (got %d)", ErrISTSupportIndicatorInvalid, *u.VlrCapability.IstSupportIndicator)
			}
			v := *u.VlrCapability.IstSupportIndicator
			vlrCap.IstSupportIndicator = &v
		}

		if u.VlrCapability.SuperChargerSupportedInServingNetworkEntity != nil {
			sc, err := convertSuperChargerInfoToWire(u.VlrCapability.SuperChargerSupportedInServingNetworkEntity)
			if err != nil {
				return nil, fmt.Errorf("SuperChargerInfo: %w", err)
			}
			vlrCap.SuperChargerSupportedInServingNetworkEntity = sc
		}

		vlrCap.LongFTNSupported = boolToNullPtr(u.VlrCapability.LongFTNSupported)

		if u.VlrCapability.OfferedCamel4CSIs != nil {
			bs, err := convertOfferedCamel4CSIsToBitString(u.VlrCapability.OfferedCamel4CSIs)
			if err != nil {
				return nil, fmt.Errorf("encoding OfferedCamel4CSIs: %w", err)
			}
			vlrCap.OfferedCamel4CSIs = &bs
		}

		if u.VlrCapability.SupportedRATTypesIndicator != nil {
			bs, err := convertSupportedRATTypesToBitString(u.VlrCapability.SupportedRATTypesIndicator)
			if err != nil {
				return nil, fmt.Errorf("encoding SupportedRATTypes: %w", err)
			}
			vlrCap.SupportedRATTypesIndicator = &bs
		}

		vlrCap.LongGroupIDSupported = boolToNullPtr(u.VlrCapability.LongGroupIDSupported)
		vlrCap.MtRoamingForwardingSupported = boolToNullPtr(u.VlrCapability.MtRoamingForwardingSupported)
		vlrCap.MsisdnLessOperationSupported = boolToNullPtr(u.VlrCapability.MsisdnLessOperationSupported)
		vlrCap.ResetIdsSupported = boolToNullPtr(u.VlrCapability.ResetIdsSupported)

		arg.VlrCapability = vlrCap
	}

	// Optional fields.
	if len(u.LMSI) > 0 {
		v := gsm_map.LMSI(u.LMSI)
		arg.Lmsi = &v
	}

	arg.InformPreviousNetworkEntity = boolToNullPtr(u.InformPreviousNetworkEntity)
	arg.CsLCSNotSupportedByUE = boolToNullPtr(u.CsLCSNotSupportedByUE)

	if u.VGmlcAddress != "" {
		gsnAddr, err := gsn.Build(u.VGmlcAddress)
		if err != nil {
			return nil, fmt.Errorf("encoding VGmlcAddress: %w", err)
		}
		v := gsnAddr
		arg.VGmlcAddress = &v
	}

	if u.AddInfo != nil {
		ai, err := convertAddInfoToWire(u.AddInfo)
		if err != nil {
			return nil, fmt.Errorf("AddInfo: %w", err)
		}
		arg.AddInfo = ai
	}

	if len(u.PagingArea) > 0 {
		pa := gsm_map.PagingArea{Values: make([]gsm_map.LocationArea, len(u.PagingArea))}
		for i, raw := range u.PagingArea {
			// Each entry is a LocationArea CHOICE. Decode enforces
			// 3GPP TS 29.002 V19.1.0 §17.1.1; Marshal freshly encodes it.
			la := &pa.Values[i]
			err := la.UnmarshalBER(raw)
			if err != nil {
				return nil, fmt.Errorf("PagingArea[%d]: %w", i, err)
			}
			if la.Choice == gsm_map.LocationAreaChoiceLaiFixedLength && la.LaiFixedLength != nil {
				if err := validatePLMNIdentityDigits(*la.LaiFixedLength, fmt.Sprintf("UpdateLocation.PagingArea[%d].LAI", i)); err != nil {
					return nil, err
				}
			}
		}
		arg.PagingArea = &pa
	}

	arg.SkipSubscriberDataUpdate = boolToNullPtr(u.SkipSubscriberDataUpdate)
	arg.RestorationIndicator = boolToNullPtr(u.RestorationIndicator)

	if u.EplmnList != nil {
		list := gsm_map.EPLMNList{Values: make([]gsm_map.PLMNId, len(u.EplmnList))}
		for i, raw := range u.EplmnList {
			if err := validatePLMNIdentityDigits(raw, fmt.Sprintf("UpdateLocation.EplmnList[%d]", i)); err != nil {
				return nil, err
			}
			list.Values[i] = gsm_map.PLMNId(raw)
		}
		arg.EplmnList = &list
	}

	if u.MmeDiameterAddress != nil {
		node, err := convertNetworkNodeDiameterAddressToWire(u.MmeDiameterAddress)
		if err != nil {
			return nil, fmt.Errorf("UpdateLocation.MmeDiameterAddress: %w", err)
		}
		arg.MmeDiameterAddress = node
	}

	return arg, nil
}

func convertArgToUpdateLocation(arg *gsm_map.UpdateLocationArg) (*UpdateLocation, error) {
	imsi, err := decodeIdentityDigits(identityIMSI, arg.Imsi)
	if err != nil {
		return nil, fmt.Errorf("decoding IMSI: %w", err)
	}

	msc, mscNature, mscPlan, err := decodeAddressWithDigits(arg.MscNumber, ErrUpdateLocationMissingMscNumber)
	if err != nil {
		return nil, fmt.Errorf("decoding MscNumber: %w", err)
	}

	vlr, vlrNature, vlrPlan, err := decodeAddressWithDigits(arg.VlrNumber, ErrUpdateLocationMissingVlrNumber)
	if err != nil {
		return nil, fmt.Errorf("decoding VlrNumber: %w", err)
	}

	u := &UpdateLocation{
		IMSI:            imsi,
		MscNumber:       msc,
		MscNumberNature: mscNature,
		MscNumberPlan:   mscPlan,
		VlrNumber:       vlr,
		VlrNumberNature: vlrNature,
		VlrNumberPlan:   vlrPlan,
	}

	if arg.VlrCapability != nil {
		vlrCap := &VlrCapability{}

		if arg.VlrCapability.SupportedCamelPhases != nil {
			vlrCap.SupportedCamelPhases = convertBitStringToCamelPhases(*arg.VlrCapability.SupportedCamelPhases)
		}

		if arg.VlrCapability.SupportedLCSCapabilitySets != nil {
			vlrCap.SupportedLCSCapabilitySets = convertBitStringToLCSCaps(*arg.VlrCapability.SupportedLCSCapabilitySets)
		}

		vlrCap.SolsaSupportIndicator = nullPtrToBool(arg.VlrCapability.SolsaSupportIndicator)

		if arg.VlrCapability.IstSupportIndicator != nil {
			v := istSupportIndicatorFromWire(*arg.VlrCapability.IstSupportIndicator)
			vlrCap.IstSupportIndicator = &v
		}

		if arg.VlrCapability.SuperChargerSupportedInServingNetworkEntity != nil {
			sc, err := convertWireToSuperChargerInfo(arg.VlrCapability.SuperChargerSupportedInServingNetworkEntity)
			if err != nil {
				return nil, fmt.Errorf("SuperChargerInfo: %w", err)
			}
			vlrCap.SuperChargerSupportedInServingNetworkEntity = sc
		}

		vlrCap.LongFTNSupported = nullPtrToBool(arg.VlrCapability.LongFTNSupported)

		if arg.VlrCapability.OfferedCamel4CSIs != nil {
			vlrCap.OfferedCamel4CSIs = convertBitStringToOfferedCamel4CSIs(*arg.VlrCapability.OfferedCamel4CSIs)
		}

		if arg.VlrCapability.SupportedRATTypesIndicator != nil {
			vlrCap.SupportedRATTypesIndicator = convertBitStringToSupportedRATTypes(*arg.VlrCapability.SupportedRATTypesIndicator)
		}

		vlrCap.LongGroupIDSupported = nullPtrToBool(arg.VlrCapability.LongGroupIDSupported)
		vlrCap.MtRoamingForwardingSupported = nullPtrToBool(arg.VlrCapability.MtRoamingForwardingSupported)
		vlrCap.MsisdnLessOperationSupported = nullPtrToBool(arg.VlrCapability.MsisdnLessOperationSupported)
		vlrCap.ResetIdsSupported = nullPtrToBool(arg.VlrCapability.ResetIdsSupported)

		u.VlrCapability = vlrCap
	}

	// Optional fields.
	if arg.Lmsi != nil {
		u.LMSI = HexBytes(*arg.Lmsi)
	}

	u.InformPreviousNetworkEntity = nullPtrToBool(arg.InformPreviousNetworkEntity)
	u.CsLCSNotSupportedByUE = nullPtrToBool(arg.CsLCSNotSupportedByUE)

	if arg.VGmlcAddress != nil {
		addr, err := gsn.Parse(*arg.VGmlcAddress)
		if err != nil {
			return nil, fmt.Errorf("decoding VGmlcAddress: %w", err)
		}
		u.VGmlcAddress = addr
	}

	if arg.AddInfo != nil {
		ai, err := convertWireToAddInfo(arg.AddInfo)
		if err != nil {
			return nil, fmt.Errorf("AddInfo: %w", err)
		}
		u.AddInfo = ai
	}

	if arg.PagingArea != nil && len(arg.PagingArea.Values) > 0 {
		pa := make([]HexBytes, len(arg.PagingArea.Values))
		for i := range arg.PagingArea.Values {
			encoded, err := arg.PagingArea.Values[i].MarshalBER()
			if err != nil {
				return nil, fmt.Errorf("PagingArea[%d]: %w", i, err)
			}
			pa[i] = HexBytes(encoded)
		}
		u.PagingArea = pa
	}

	u.SkipSubscriberDataUpdate = nullPtrToBool(arg.SkipSubscriberDataUpdate)
	u.RestorationIndicator = nullPtrToBool(arg.RestorationIndicator)

	if arg.EplmnList != nil && len(arg.EplmnList.Values) > 0 {
		list := make([]HexBytes, len(arg.EplmnList.Values))
		for i, plmn := range arg.EplmnList.Values {
			list[i] = HexBytes(plmn)
		}
		u.EplmnList = list
	}

	if arg.MmeDiameterAddress != nil {
		u.MmeDiameterAddress = convertWireToNetworkNodeDiameterAddress(arg.MmeDiameterAddress)
	}

	return u, nil
}

// --- UpdateLocationRes ---

func convertUpdateLocationResToRes(u *UpdateLocationRes) (*gsm_map.UpdateLocationRes, error) {
	if u.HlrNumber == "" {
		return nil, ErrUpdateLocationResMissingHlrNumber
	}
	hlr, err := encodeAddressField(u.HlrNumber, u.HlrNumberNature, u.HlrNumberPlan)
	if err != nil {
		return nil, fmt.Errorf("encoding HlrNumber: %w", err)
	}

	res := &gsm_map.UpdateLocationRes{
		HlrNumber:            hlr,
		AddCapability:        boolToNullPtr(u.AddCapability),
		PagingAreaCapability: boolToNullPtr(u.PagingAreaCapability),
	}
	return res, nil
}

func convertResToUpdateLocationRes(res *gsm_map.UpdateLocationRes) (*UpdateLocationRes, error) {
	hlr, nature, plan, err := decodeAddressWithDigits(res.HlrNumber, ErrUpdateLocationResMissingHlrNumber)
	if err != nil {
		return nil, fmt.Errorf("decoding HlrNumber: %w", err)
	}

	return &UpdateLocationRes{
		HlrNumber:            hlr,
		HlrNumberNature:      nature,
		HlrNumberPlan:        plan,
		AddCapability:        nullPtrToBool(res.AddCapability),
		PagingAreaCapability: nullPtrToBool(res.PagingAreaCapability),
	}, nil
}
