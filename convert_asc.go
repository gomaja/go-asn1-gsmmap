package gsmmap

import (
	"fmt"

	gsm_map "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
)

// --- AlertServiceCentre (opCode 64) ---

// convertAlertServiceCentreToArg converts the public AlertServiceCentre into
// the wire-level gsm_map.AlertServiceCentreArg. The response carries no
// parameters so there is no matching -ToRes helper.
func convertAlertServiceCentreToArg(a *AlertServiceCentre) (*gsm_map.AlertServiceCentreArg, error) {
	if a == nil {
		return nil, ErrNilArgument
	}
	if a.MSISDN == "" {
		return nil, ErrAscMissingMSISDN
	}
	if a.ServiceCentreAddress == "" {
		return nil, ErrAscMissingServiceCentreAddress
	}

	msisdn, err := encodeMSISDN(a.MSISDN, a.MSISDNNature, a.MSISDNPlan)
	if err != nil {
		return nil, fmt.Errorf("encoding MSISDN: %w", err)
	}
	sca, err := encodeAddressField(a.ServiceCentreAddress, a.ServiceCentreAddressNature, a.ServiceCentreAddressPlan)
	if err != nil {
		return nil, fmt.Errorf("encoding ServiceCentreAddress: %w", err)
	}

	arg := &gsm_map.AlertServiceCentreArg{
		Msisdn:               msisdn,
		ServiceCentreAddress: sca,
	}

	if a.IMSI != "" {
		imsiBytes, err := encodeIdentityDigits(identityIMSI, a.IMSI)
		if err != nil {
			return nil, fmt.Errorf(errEncodingIMSI, err)
		}
		v := imsiBytes
		arg.Imsi = &v
	}

	// TS 29.002 V19.1.0 §12.5.3 excludes these two groups of fields
	// from the opposite interface, even when the alert event is absent.
	hlr := a.CorrelationID != nil || len(a.MaximumUeAvailabilityTime) != 0
	servingNode := a.SmsGmscAlertEvent != nil || a.SmsGmscDiameterAddress != nil ||
		a.NewSGSNNumber != "" || a.NewSGSNDiameterAddress != nil ||
		a.NewMMENumber != "" || a.NewMMEDiameterAddress != nil || a.NewMSCNumber != ""
	if hlr && servingNode {
		return nil, ErrAscConflictingInterfaces
	}

	if a.CorrelationID != nil {
		cid, err := convertDestinationCorrelationID(a.CorrelationID, a.MSISDN)
		if err != nil {
			return nil, fmt.Errorf("CorrelationID: %w", err)
		}
		arg.CorrelationID = cid
	}

	if len(a.MaximumUeAvailabilityTime) > 0 {
		v := gsm_map.Time(a.MaximumUeAvailabilityTime)
		arg.MaximumUeAvailabilityTime = &v
	}

	if a.SmsGmscAlertEvent != nil {
		ev := *a.SmsGmscAlertEvent
		v := ev
		arg.SmsGmscAlertEvent = &v
	}

	if a.SmsGmscDiameterAddress != nil {
		node, err := convertNetworkNodeDiameterAddressToWire(a.SmsGmscDiameterAddress)
		if err != nil {
			return nil, fmt.Errorf("AlertServiceCentre.SmsGmscDiameterAddress: %w", err)
		}
		arg.SmsGmscDiameterAddress = node
	}

	if a.NewSGSNNumber != "" {
		encoded, err := encodeAddressField(a.NewSGSNNumber, a.NewSGSNNumberNature, a.NewSGSNNumberPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding NewSGSNNumber: %w", err)
		}
		v := encoded
		arg.NewSGSNNumber = &v
	}

	if a.NewSGSNDiameterAddress != nil {
		node, err := convertNetworkNodeDiameterAddressToWire(a.NewSGSNDiameterAddress)
		if err != nil {
			return nil, fmt.Errorf("AlertServiceCentre.NewSGSNDiameterAddress: %w", err)
		}
		arg.NewSGSNDiameterAddress = node
	}

	if a.NewMMENumber != "" {
		encoded, err := encodeAddressField(a.NewMMENumber, a.NewMMENumberNature, a.NewMMENumberPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding NewMMENumber: %w", err)
		}
		v := encoded
		arg.NewMMENumber = &v
	}

	if a.NewMMEDiameterAddress != nil {
		node, err := convertNetworkNodeDiameterAddressToWire(a.NewMMEDiameterAddress)
		if err != nil {
			return nil, fmt.Errorf("AlertServiceCentre.NewMMEDiameterAddress: %w", err)
		}
		arg.NewMMEDiameterAddress = node
	}

	if a.NewMSCNumber != "" {
		encoded, err := encodeAddressField(a.NewMSCNumber, a.NewMSCNumberNature, a.NewMSCNumberPlan)
		if err != nil {
			return nil, fmt.Errorf("encoding NewMSCNumber: %w", err)
		}
		v := encoded
		arg.NewMSCNumber = &v
	}

	return arg, nil
}

// convertArgToAlertServiceCentre converts a wire-level
// gsm_map.AlertServiceCentreArg back into the public AlertServiceCentre type.
func convertArgToAlertServiceCentre(arg *gsm_map.AlertServiceCentreArg) (*AlertServiceCentre, error) {
	msisdn, msisdnNature, msisdnPlan, err := decodeAddressWithDigits(arg.Msisdn, ErrAscMissingMSISDN)
	if err != nil {
		return nil, fmt.Errorf("decoding MSISDN: %w", err)
	}
	sca, scaNature, scaPlan, err := decodeAddressWithDigits(arg.ServiceCentreAddress, ErrAscMissingServiceCentreAddress)
	if err != nil {
		return nil, fmt.Errorf("decoding ServiceCentreAddress: %w", err)
	}

	out := &AlertServiceCentre{
		MSISDN:                     msisdn,
		MSISDNNature:               msisdnNature,
		MSISDNPlan:                 msisdnPlan,
		ServiceCentreAddress:       sca,
		ServiceCentreAddressNature: scaNature,
		ServiceCentreAddressPlan:   scaPlan,
	}

	if arg.Imsi != nil {
		imsi, err := decodeIdentityDigits(identityIMSI, *arg.Imsi)
		if err != nil {
			return nil, fmt.Errorf("decoding optional IMSI: %w", err)
		}
		out.IMSI = imsi
	}

	if arg.CorrelationID != nil {
		cid, err := convertWireToCorrelationID(arg.CorrelationID)
		if err != nil {
			return nil, fmt.Errorf("decoding CorrelationID: %w", err)
		}
		out.CorrelationID = cid
	}

	if arg.MaximumUeAvailabilityTime != nil {
		out.MaximumUeAvailabilityTime = HexBytes(*arg.MaximumUeAvailabilityTime)
	}

	if arg.SmsGmscAlertEvent != nil {
		ev := *arg.SmsGmscAlertEvent
		out.SmsGmscAlertEvent = &ev
	}

	if arg.SmsGmscDiameterAddress != nil {
		out.SmsGmscDiameterAddress = convertWireToNetworkNodeDiameterAddress(arg.SmsGmscDiameterAddress)
	}

	if arg.NewSGSNNumber != nil {
		digits, nature, plan, err := decodeAddressWithDigits(*arg.NewSGSNNumber, ErrAscNewSGSNNumberDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding NewSGSNNumber: %w", err)
		}
		out.NewSGSNNumber = digits
		out.NewSGSNNumberNature = nature
		out.NewSGSNNumberPlan = plan
	}

	if arg.NewSGSNDiameterAddress != nil {
		out.NewSGSNDiameterAddress = convertWireToNetworkNodeDiameterAddress(arg.NewSGSNDiameterAddress)
	}

	if arg.NewMMENumber != nil {
		digits, nature, plan, err := decodeAddressWithDigits(*arg.NewMMENumber, ErrAscNewMMENumberDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding NewMMENumber: %w", err)
		}
		out.NewMMENumber = digits
		out.NewMMENumberNature = nature
		out.NewMMENumberPlan = plan
	}

	if arg.NewMMEDiameterAddress != nil {
		out.NewMMEDiameterAddress = convertWireToNetworkNodeDiameterAddress(arg.NewMMEDiameterAddress)
	}

	if arg.NewMSCNumber != nil {
		digits, nature, plan, err := decodeAddressWithDigits(*arg.NewMSCNumber, ErrAscNewMSCNumberDecodedEmpty)
		if err != nil {
			return nil, fmt.Errorf("decoding NewMSCNumber: %w", err)
		}
		out.NewMSCNumber = digits
		out.NewMSCNumberNature = nature
		out.NewMSCNumberPlan = plan
	}

	return out, nil
}
