package gsmmap

import (
	"fmt"

	"github.com/gomaja/go-sms/encoding/tpdu"
)

func validateMtForwardSMArgTPDU(p tpdu.TPDU) error {
	// TS 23.040 §9.2.2.2a and Annex C: SMS-SUBMIT-REPORT belongs to
	// RP-ACK or RP-ERROR, never to an MT delivery request.
	smsType := p.SmsType()
	switch smsType {
	case tpdu.SmsDeliver, tpdu.SmsStatusReport:
		return nil
	default:
		return fmt.Errorf("%w: got %s", ErrMtFsmUnexpectedTPDUType, smsType)
	}
}

func validateMoForwardSMArgTPDU(p tpdu.TPDU) error {
	// 3GPP TS 29.002 v19.1.0 §17.7.6 defines
	// MO-ForwardSM-Arg sm-RP-UI as SignalInfo. Its SMS TPDU must be
	// MS-to-SC per 3GPP TS 23.040 V20.0.0 clause 9.2.2.
	smsType := p.SmsType()
	switch smsType {
	case tpdu.SmsSubmit, tpdu.SmsCommand:
		return nil
	default:
		return fmt.Errorf("%w: got %s", ErrMoFsmUnexpectedTPDUType, smsType)
	}
}
