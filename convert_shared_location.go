package gsmmap

import (
	"fmt"

	gsm_map "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
)

// --- CS Location conversion ---

func convertCSLocationToAsn1(loc *CSLocationInformation) (*gsm_map.LocationInformation, error) {
	// TS 29.002 V19.1.0 §17.7.1: these shall be absent beside
	// locationInformationEPS.
	if loc.LocationInformationEPS != nil && (len(loc.CellGlobalId) > 0 || len(loc.LAI) > 0 ||
		loc.AgeOfLocationInformation != nil || loc.GeographicalInformation != nil ||
		loc.GeodeticInformation != nil || loc.CurrentLocationRetrieved) {
		return nil, ErrCSLocationInformationEPSConflictingFields
	}

	li := &gsm_map.LocationInformation{}

	if loc.AgeOfLocationInformation != nil {
		age := gsm_map.AgeOfLocationInformation(*loc.AgeOfLocationInformation)
		li.AgeOfLocationInformation = &age
	}

	if loc.VlrNumber != "" {
		vlr, err := encodeAddressField(loc.VlrNumber, loc.VlrNumberNature, loc.VlrNumberPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding VlrNumber: %w", err)
		}
		vlrAddr := vlr
		li.VlrNumber = &vlrAddr
	}

	if loc.MscNumber != "" {
		msc, err := encodeAddressField(loc.MscNumber, loc.MscNumberNature, loc.MscNumberPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding MscNumber: %w", err)
		}
		mscAddr := msc
		li.MscNumber = &mscAddr
	}

	if loc.GeographicalInformation != nil {
		if err := validateSenderGeographicalInformation(loc.GeographicalInformation); err != nil {
			return nil, err
		}
		gi := gsm_map.GeographicalInformation(loc.GeographicalInformation)
		li.GeographicalInformation = &gi
	}

	if loc.GeodeticInformation != nil {
		if err := validateSenderGeodeticInformation(loc.GeodeticInformation); err != nil {
			return nil, err
		}
		gd := gsm_map.GeodeticInformation(loc.GeodeticInformation)
		li.GeodeticInformation = &gd
	}

	cell, err := convertCellIdOrSaiToWire(loc.CellGlobalId, loc.LAI, loc.SAIPresent)
	if err != nil {
		return nil, fmt.Errorf("CellGlobalIdOrServiceAreaIdOrLAI: %w", err)
	}
	li.CellGlobalIdOrServiceAreaIdOrLAI = cell

	if loc.LocationNumber != nil {
		ln := gsm_map.LocationNumber(loc.LocationNumber)
		li.LocationNumber = &ln
	}

	if loc.SelectedLSAId != nil {
		lsa := gsm_map.LSAIdentity(loc.SelectedLSAId)
		li.SelectedLSAId = &lsa
	}

	if loc.LocationInformationEPS != nil {
		eps, err := convertEPSLocationToAsn1(loc.LocationInformationEPS)
		if err != nil {
			return nil, fmt.Errorf("LocationInformationEPS: %w", err)
		}
		li.LocationInformationEPS = eps
	}

	if loc.UserCSGInformation != nil {
		csg := convertUserCSGInformationToWire(loc.UserCSGInformation)
		li.UserCSGInformation = csg
	}

	if loc.CurrentLocationRetrieved {
		li.CurrentLocationRetrieved = &struct{}{}
	}

	if loc.SAIPresent {
		li.SaiPresent = &struct{}{}
	}

	return li, nil
}

func convertAsn1ToCSLocation(li *gsm_map.LocationInformation) (*CSLocationInformation, error) {
	loc := &CSLocationInformation{}

	if li.AgeOfLocationInformation != nil {
		v := int(*li.AgeOfLocationInformation)
		loc.AgeOfLocationInformation = &v
	}

	if li.VlrNumber != nil {
		vlr, nature, plan, err := decodeAddressWithDigits(*li.VlrNumber, ErrLocationInformationVlrNumberDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding VlrNumber: %w", err)
		}
		loc.VlrNumber = vlr
		loc.VlrNumberNature = nature
		loc.VlrNumberPlan = plan
	}

	if li.MscNumber != nil {
		msc, nature, plan, err := decodeAddressWithDigits(*li.MscNumber, ErrLocationInformationMscNumberDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding MscNumber: %w", err)
		}
		loc.MscNumber = msc
		loc.MscNumberNature = nature
		loc.MscNumberPlan = plan
	}

	if li.GeographicalInformation != nil {
		loc.GeographicalInformation = *li.GeographicalInformation
	}

	if li.GeodeticInformation != nil {
		loc.GeodeticInformation = *li.GeodeticInformation
	}

	if li.CellGlobalIdOrServiceAreaIdOrLAI != nil {
		choice := li.CellGlobalIdOrServiceAreaIdOrLAI
		switch choice.Choice {
		case gsm_map.CellGlobalIdOrServiceAreaIdOrLAIChoiceCellGlobalIdOrServiceAreaIdFixedLength:
			b := *choice.CellGlobalIdOrServiceAreaIdFixedLength

			loc.CellGlobalId = b
		case gsm_map.CellGlobalIdOrServiceAreaIdOrLAIChoiceLaiFixedLength:
			b := *choice.LaiFixedLength

			loc.LAI = b
		default:
			return nil, fmt.Errorf("%w: CellGlobalIdOrServiceAreaIdOrLAI: unknown CHOICE %d", ErrCellGlobalIdOrServiceAreaIdOrLAIUnknownAlternative, choice.Choice)
		}
	}

	if li.LocationNumber != nil {
		loc.LocationNumber = *li.LocationNumber
	}

	if li.SelectedLSAId != nil {
		loc.SelectedLSAId = *li.SelectedLSAId
	}

	if li.LocationInformationEPS != nil {
		eps, err := convertAsn1ToEPSLocation(li.LocationInformationEPS)
		if err != nil {
			return nil, fmt.Errorf("LocationInformationEPS: %w", err)
		}
		loc.LocationInformationEPS = eps
	}

	if li.UserCSGInformation != nil {
		loc.UserCSGInformation = convertWireToUserCSGInformation(li.UserCSGInformation)
	}

	loc.CurrentLocationRetrieved = li.CurrentLocationRetrieved != nil
	loc.SAIPresent = li.SaiPresent != nil

	return loc, nil
}

// --- SubscriberState conversion ---

// convertSubscriberStateToAsn1 encodes the public SubscriberStateInfo into
// a wire SubscriberState CHOICE. Unknown State values return an error so
// an out-of-spec caller can't silently produce a zero-valued wire value
// that re-decodes as assumedIdle.
func convertSubscriberStateToAsn1(ss *SubscriberStateInfo) (*gsm_map.SubscriberState, error) {
	var s gsm_map.SubscriberState
	switch ss.State {
	case StateAssumedIdle:
		s = gsm_map.NewSubscriberStateAssumedIdle(struct{}{})
	case StateCamelBusy:
		s = gsm_map.NewSubscriberStateCamelBusy(struct{}{})
	case StateNetDetNotReachable:
		// NotReachableReason is mandatory when this alternative is chosen;
		// reject nil rather than silently encoding msPurged(0).
		if ss.NotReachableReason == nil {
			return nil, fmt.Errorf("%w: SubscriberState: StateNetDetNotReachable requires a non-nil NotReachableReason", ErrSubscriberStateNotReachableReasonMissing)
		}
		s = gsm_map.NewSubscriberStateNetDetNotReachable(*ss.NotReachableReason)
	case StateNotProvidedFromVLR:
		s = gsm_map.NewSubscriberStateNotProvidedFromVLR(struct{}{})
	default:
		return nil, fmt.Errorf("%w: SubscriberState: unknown State %d", ErrSubscriberStateInvalid, ss.State)
	}
	return &s, nil
}

// convertAsn1ToSubscriberState decodes the wire SubscriberState CHOICE into
// the public type, rejecting unknown CHOICE values rather than silently
// emitting a zero-valued state.
func convertAsn1ToSubscriberState(ss *gsm_map.SubscriberState) (*SubscriberStateInfo, error) {
	info := &SubscriberStateInfo{}
	switch ss.Choice {
	case gsm_map.SubscriberStateChoiceAssumedIdle:
		info.State = StateAssumedIdle
	case gsm_map.SubscriberStateChoiceCamelBusy:
		info.State = StateCamelBusy
	case gsm_map.SubscriberStateChoiceNetDetNotReachable:
		info.State = StateNetDetNotReachable
		reason := *ss.NetDetNotReachable
		info.NotReachableReason = &reason
	case gsm_map.SubscriberStateChoiceNotProvidedFromVLR:
		info.State = StateNotProvidedFromVLR
	default:
		return nil, fmt.Errorf("%w: SubscriberState: unknown CHOICE %d", ErrSubscriberStateUnknownAlternative, ss.Choice)
	}
	return info, nil
}

// --- EPS Location conversion ---

func convertEPSLocationToAsn1(loc *EPSLocationInformation) (*gsm_map.LocationInformationEPS, error) {
	li := &gsm_map.LocationInformationEPS{}

	if loc.AgeOfLocationInformation != nil {
		age := gsm_map.AgeOfLocationInformation(*loc.AgeOfLocationInformation)
		li.AgeOfLocationInformation = &age
	}

	if loc.EUtranCellGlobalIdentity != nil {
		if err := validatePLMNIdentityDigits(loc.EUtranCellGlobalIdentity, "EPSLocationInformation.EUtranCellGlobalIdentity"); err != nil {
			return nil, err
		}
		cgi := gsm_map.EUTRANCGI(loc.EUtranCellGlobalIdentity)
		li.EUtranCellGlobalIdentity = &cgi
	}

	if loc.TrackingAreaIdentity != nil {
		if err := validatePLMNIdentityDigits(loc.TrackingAreaIdentity, "EPSLocationInformation.TrackingAreaIdentity"); err != nil {
			return nil, err
		}
		ta := gsm_map.TAId(loc.TrackingAreaIdentity)
		li.TrackingAreaIdentity = &ta
	}

	if loc.GeographicalInformation != nil {
		if err := validateSenderGeographicalInformation(loc.GeographicalInformation); err != nil {
			return nil, err
		}
		gi := gsm_map.GeographicalInformation(loc.GeographicalInformation)
		li.GeographicalInformation = &gi
	}

	if loc.GeodeticInformation != nil {
		if err := validateSenderGeodeticInformation(loc.GeodeticInformation); err != nil {
			return nil, err
		}
		gd := gsm_map.GeodeticInformation(loc.GeodeticInformation)
		li.GeodeticInformation = &gd
	}

	if loc.CurrentLocationRetrieved {
		li.CurrentLocationRetrieved = &struct{}{}
	}

	if loc.MmeName != nil {
		if err := validateDiameterIdentityASCII(loc.MmeName, "EPSLocationInformation.MmeName"); err != nil {
			return nil, err
		}
		mm := gsm_map.DiameterIdentity(loc.MmeName)
		li.MmeName = &mm
	}

	return li, nil
}

func convertAsn1ToEPSLocation(li *gsm_map.LocationInformationEPS) (*EPSLocationInformation, error) {
	loc := &EPSLocationInformation{}

	if li.AgeOfLocationInformation != nil {
		v := int(*li.AgeOfLocationInformation)
		loc.AgeOfLocationInformation = &v
	}

	if li.EUtranCellGlobalIdentity != nil {
		b := *li.EUtranCellGlobalIdentity

		loc.EUtranCellGlobalIdentity = b
	}

	if li.TrackingAreaIdentity != nil {
		b := *li.TrackingAreaIdentity

		loc.TrackingAreaIdentity = b
	}

	if li.GeographicalInformation != nil {
		loc.GeographicalInformation = *li.GeographicalInformation
	}

	if li.GeodeticInformation != nil {
		loc.GeodeticInformation = *li.GeodeticInformation
	}

	loc.CurrentLocationRetrieved = li.CurrentLocationRetrieved != nil

	if li.MmeName != nil {
		loc.MmeName = *li.MmeName
	}

	return loc, nil
}

// --- GPRS Location conversion ---

func convertGPRSLocationToAsn1(loc *GPRSLocationInformation) (*gsm_map.LocationInformationGPRS, error) {
	li := &gsm_map.LocationInformationGPRS{}

	if loc.AgeOfLocationInformation != nil {
		age := gsm_map.AgeOfLocationInformation(*loc.AgeOfLocationInformation)
		li.AgeOfLocationInformation = &age
	}

	cell, err := convertCellIdOrSaiToWire(loc.CellGlobalId, loc.LAI, loc.SAIPresent)
	if err != nil {
		return nil, fmt.Errorf("CellGlobalIdOrServiceAreaIdOrLAI: %w", err)
	}
	li.CellGlobalIdOrServiceAreaIdOrLAI = cell

	if loc.RouteingAreaIdentity != nil {
		if err := validatePLMNIdentityDigits(loc.RouteingAreaIdentity, "GPRSLocationInformation.RouteingAreaIdentity"); err != nil {
			return nil, err
		}
		ra := gsm_map.RAIdentity(loc.RouteingAreaIdentity)
		li.RouteingAreaIdentity = &ra
	}

	if loc.GeographicalInformation != nil {
		if err := validateSenderGeographicalInformation(loc.GeographicalInformation); err != nil {
			return nil, err
		}
		gi := gsm_map.GeographicalInformation(loc.GeographicalInformation)
		li.GeographicalInformation = &gi
	}

	if loc.GeodeticInformation != nil {
		if err := validateSenderGeodeticInformation(loc.GeodeticInformation); err != nil {
			return nil, err
		}
		gd := gsm_map.GeodeticInformation(loc.GeodeticInformation)
		li.GeodeticInformation = &gd
	}

	if loc.SgsnNumber != "" {
		sgsn, err := encodeAddressField(loc.SgsnNumber, loc.SgsnNumberNature, loc.SgsnNumberPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding SgsnNumber: %w", err)
		}
		sgsnAddr := sgsn
		li.SgsnNumber = &sgsnAddr
	}

	if loc.SelectedLSAIdentity != nil {
		lsa := gsm_map.LSAIdentity(loc.SelectedLSAIdentity)
		li.SelectedLSAIdentity = &lsa
	}

	if loc.UserCSGInformation != nil {
		csg := convertUserCSGInformationToWire(loc.UserCSGInformation)
		li.UserCSGInformation = csg
	}

	if loc.CurrentLocationRetrieved {
		li.CurrentLocationRetrieved = &struct{}{}
	}

	if loc.SAIPresent {
		li.SaiPresent = &struct{}{}
	}

	return li, nil
}

func convertAsn1ToGPRSLocation(li *gsm_map.LocationInformationGPRS) (*GPRSLocationInformation, error) {
	loc := &GPRSLocationInformation{}

	if li.AgeOfLocationInformation != nil {
		v := int(*li.AgeOfLocationInformation)
		loc.AgeOfLocationInformation = &v
	}

	if li.CellGlobalIdOrServiceAreaIdOrLAI != nil {
		choice := li.CellGlobalIdOrServiceAreaIdOrLAI
		switch choice.Choice {
		case gsm_map.CellGlobalIdOrServiceAreaIdOrLAIChoiceCellGlobalIdOrServiceAreaIdFixedLength:
			b := *choice.CellGlobalIdOrServiceAreaIdFixedLength

			loc.CellGlobalId = b
		case gsm_map.CellGlobalIdOrServiceAreaIdOrLAIChoiceLaiFixedLength:
			b := *choice.LaiFixedLength

			loc.LAI = b
		default:
			return nil, fmt.Errorf("%w: CellGlobalIdOrServiceAreaIdOrLAI: unknown CHOICE %d", ErrCellGlobalIdOrServiceAreaIdOrLAIUnknownAlternative, choice.Choice)
		}
	}

	if li.RouteingAreaIdentity != nil {
		b := *li.RouteingAreaIdentity

		loc.RouteingAreaIdentity = b
	}

	if li.GeographicalInformation != nil {
		loc.GeographicalInformation = *li.GeographicalInformation
	}

	if li.GeodeticInformation != nil {
		loc.GeodeticInformation = *li.GeodeticInformation
	}

	if li.SgsnNumber != nil {
		sgsn, nature, plan, err := decodeAddressWithDigits(*li.SgsnNumber, ErrLocationInformationGPRSSgsnNumberDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding SgsnNumber: %w", err)
		}
		loc.SgsnNumber = sgsn
		loc.SgsnNumberNature = nature
		loc.SgsnNumberPlan = plan
	}

	if li.SelectedLSAIdentity != nil {
		loc.SelectedLSAIdentity = *li.SelectedLSAIdentity
	}

	if li.UserCSGInformation != nil {
		loc.UserCSGInformation = convertWireToUserCSGInformation(li.UserCSGInformation)
	}

	loc.CurrentLocationRetrieved = li.CurrentLocationRetrieved != nil
	loc.SAIPresent = li.SaiPresent != nil

	return loc, nil
}
