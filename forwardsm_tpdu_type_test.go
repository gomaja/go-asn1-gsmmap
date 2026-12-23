package gsmmap

import (
	"bytes"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/gomaja/go-sms/encoding/tpdu"
)

func TestMoFsmMarshalRejectsMtTPDU(t *testing.T) {
	mtData, err := hex.DecodeString("3056800822589172230006f7840891328490000033f00440040d91328471112898f3000062805011948422324f2228e90c42a153500c34a3e1643010cd06a2c570391cc8268bd960a0a213548bc16020015990a6cb62b61a")
	if err != nil {
		t.Fatalf("hex decode MT fixture: %v", err)
	}
	mtFsm, err := ParseMtFsm(mtData)
	if err != nil {
		t.Fatalf("ParseMtFsm: %v", err)
	}

	msg := &MoFsm{
		SmRpDa: SmRpDa{ServiceCentreAddressDA: "2348090000330"},
		SmRpOa: SmRpOa{MSISDN: "2348171182893"},
		TPDU:   mtFsm.TPDU,
	}

	if _, err := msg.Marshal(); !errors.Is(err, ErrMoFsmUnexpectedTPDUType) {
		t.Fatalf("Marshal error: got %v, want ErrMoFsmUnexpectedTPDUType", err)
	}
}

func TestMtFsmMarshalRejectsMoTPDU(t *testing.T) {
	moData, err := hex.DecodeString("302d84069122609098998206912260539128041b01510a912260716622000011d972180d4a82eee13928cc7ebbcb20")
	if err != nil {
		t.Fatalf("hex decode MO fixture: %v", err)
	}
	moFsm, err := ParseMoFsm(moData)
	if err != nil {
		t.Fatalf("ParseMoFsm: %v", err)
	}

	msg := &MtFsm{
		SmRpDa: SmRpDa{IMSI: "228519273200607"},
		SmRpOa: SmRpOa{ServiceCentreAddressOA: "2348090000330"},
		TPDU:   moFsm.TPDU,
	}

	if _, err := msg.Marshal(); !errors.Is(err, ErrMtFsmUnexpectedTPDUType) {
		t.Fatalf("Marshal error: got %v, want ErrMtFsmUnexpectedTPDUType", err)
	}
}

func TestMtFsmRejectsSubmitReportTPDU(t *testing.T) {
	for _, tc := range []struct {
		name string
		rp   tpdu.RPMessage
		fcs  byte
	}{
		{"RP-ACK", tpdu.RPAck, 0}, {"RP-ERROR", tpdu.RPError, 0xff},
	} {
		t.Run(tc.name, func(t *testing.T) {
			msg := knownMtFsm(t)
			arg, err := convertMtFsmToArg(msg)
			if err != nil {
				t.Fatal(err)
			}
			msg.TPDU = tpdu.TPDU{
				Direction: tpdu.MT, RPMessage: tc.rp, FCS: tc.fcs, FirstOctet: 1,
				SCTS: tpdu.Timestamp{Time: time.Date(2015, time.May, 17, 23, 2, 50, 0, time.UTC)},
			}
			arg.SmRPUI, err = msg.TPDU.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			wire, err := arg.MarshalBER()
			if err != nil {
				t.Fatal(err)
			}
			if data, err := msg.Marshal(); data != nil || !errors.Is(err, ErrMtFsmUnexpectedTPDUType) {
				t.Errorf("Marshal: %x %v", data, err)
			}
			if got, err := ParseMtFsm(wire); got != nil || !errors.Is(err, ErrMtFsmUnexpectedTPDUType) {
				t.Errorf("ParseMtFsm: %v %v", got, err)
			}
		})
	}
}

// TS 23.040 V19.0.0 §9.2.3.1. Build the inbound argument independently
// of MtFsm.Marshal so that reserved and acknowledgement MTIs reach Parse.
func TestMtFsmRawMTI(t *testing.T) {
	for _, tc := range []struct {
		name string
		mti  tpdu.FirstOctet
	}{
		{"00 deliver", 0}, {"01 submit report", 1}, {"10 status report", 2}, {"11 reserved", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := knownMtFsm(t)
			arg, err := convertMtFsmToArg(m)
			if err != nil {
				t.Fatal(err)
			}
			ts := tpdu.Timestamp{Time: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)}
			switch tc.mti {
			case 1:
				m.TPDU = tpdu.TPDU{Direction: tpdu.MT, FirstOctet: 1, RPMessage: tpdu.RPAck, SCTS: ts}
			case 2:
				m.TPDU = tpdu.TPDU{Direction: tpdu.MT, FirstOctet: 2, RA: tpdu.Address{Addr: "12345"}, SCTS: ts, DT: ts}
			default:
				m.TPDU.FirstOctet = m.TPDU.FirstOctet&^3 | tc.mti
			}
			arg.SmRPUI, err = m.TPDU.MarshalBinary()
			if err != nil || tpdu.FirstOctet(arg.SmRPUI[0])&3 != tc.mti {
				t.Fatalf("fixture %x, %v", arg.SmRPUI, err)
			}
			wire, err := arg.MarshalBER()
			if err != nil {
				t.Fatal(err)
			}
			sent, err := m.Marshal()
			if tc.mti == 1 || tc.mti == 3 {
				if sent != nil || !errors.Is(err, ErrMtFsmUnexpectedTPDUType) {
					t.Errorf("Marshal: %x, %v", sent, err)
				}
			} else if err != nil || !bytes.Equal(sent, wire) {
				t.Errorf("Marshal: %x, %v, want %x", sent, err, wire)
			}
			got, err := ParseMtFsm(wire)
			if tc.mti == 1 {
				if got != nil || !errors.Is(err, ErrMtFsmUnexpectedTPDUType) {
					t.Fatalf("ParseMtFsm: %v, %v", got, err)
				}
				return
			}
			want := tpdu.SmsDeliver
			if tc.mti == 2 {
				want = tpdu.SmsStatusReport
			}
			if err != nil || got.TPDU.SmsType() != want || got.TPDU.FirstOctet != m.TPDU.FirstOctet {
				t.Fatalf("ParseMtFsm: %v, %v", got, err)
			}
		})
	}
}
