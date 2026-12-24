package gsmmap

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
)

// TS 29.002 V19.1.0 §§17.6.6, 17.7.7 and 17.7.8. The parameter and
// cause are mandatory. SignalInfo, if present, has SIZE (1..200).
func TestSMDeliveryFailureDispatch(t *testing.T) {
	for cause := byte(0); cause <= 6; cause++ {
		data := []byte{0x30, 6, 0x0a, 1, cause, 4, 1, 0x42}
		input := bytes.Clone(data)
		value, err := ParseReturnErrorParameter(32, input)
		if err != nil || value == nil {
			t.Fatalf("cause %d: got %T, %v", cause, value, err)
		}
		clear(input)
		encoded, err := value.(marshaler).Marshal()
		if err != nil || !bytes.Equal(encoded, data) {
			t.Fatalf("cause %d: got %x, %v", cause, encoded, err)
		}
	}
}
func TestSMDeliveryFailureMalformed(t *testing.T) {
	if v, err := ParseReturnErrorParameter(MapErrorSMDeliveryFailure, nil); v != nil || !errors.Is(err, ErrSMDeliveryFailureParameterMissing) {
		t.Fatalf("missing parameter: %T, %v", v, err)
	}
	for _, n := range []int{0, 1, 200, 201} {
		p := &SMDeliveryFailureCause{DiagnosticInfo: make(HexBytes, n)}
		wire, err := p.Marshal()
		if (err == nil) != (n <= 200) {
			t.Errorf("length %d: %x, %v", n, wire, err)
		}
	}
	for _, cause := range []SMEnumeratedDeliveryFailureCause{-1, 7, 1 << 62} {
		if _, err := (&SMDeliveryFailureCause{Cause: cause}).Marshal(); err == nil {
			t.Errorf("sent invalid cause %d", cause)
		}
	}

	for _, wire := range [][]byte{nil, {0x30, 0}, {0x30, 3, 0x0a, 1, 7}, {0x30, 3, 0x0a, 1, 0xff}, {0x30, 5, 0x0a, 1, 1, 4, 0}} {
		if v, err := ParseReturnErrorParameter(32, wire); err == nil || v != nil {
			t.Errorf("%x: got %T, %v", wire, v, err)
		}
	}
}

// TS 29.002 V19.1.0 §§7.6.8.17, 17.7.6, TS 23.040 V20.1.0 §§9.1.2.3–5.
func TestSriSmOriginatingSME(t *testing.T) {
	for _, tc := range []struct {
		name  string
		addr  HexBytes
		valid bool
	}{
		{"absent", nil, true}, {"even", HexBytes{4, 0x91, 0x21, 0x43}, true},
		{"odd", HexBytes{3, 0x91, 0x21, 0xf3}, true},
		{"alpha", HexBytes{2, 0xd0, 0x41}, true},
		{"extended", HexBytes{3, 0xf0, 0x90, 0xa1, 0xf2}, true},
		{"maximum", HexBytes{20, 0x91, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, true},
		{"no TOA", HexBytes{0}, false}, {"missing length", HexBytes{0x91, 0x13, 0x26, 0x09, 0x10}, false},
		{"truncated", HexBytes{3, 0x91, 0x21}, false}, {"trailing", HexBytes{2, 0x91, 0x21, 0x43}, false},
		{"odd filler", HexBytes{3, 0x91, 0x21, 0x43}, false}, {"even filler", HexBytes{4, 0x91, 0x21, 0xf3}, false},
		{"interior filler", HexBytes{4, 0x91, 0xf1, 0x43}, false}, {"alpha plan", HexBytes{2, 0xd1, 0x41}, false},
		{"alpha length", HexBytes{1, 0xd0, 0x41}, false}, {"extended truncated", HexBytes{0, 0xf0}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			msg := &SriSm{MSISDN: "123", ServiceCentreAddress: "456", SmRpSmea: bytes.Clone(tc.addr)}
			wire, err := msg.Marshal()
			if !bytes.Equal(msg.SmRpSmea, tc.addr) {
				t.Fatal("modified sender address")
			}
			if !tc.valid {
				if !errors.Is(err, ErrSriSmInvalidSmRpSmea) || wire != nil {
					t.Fatalf("sent invalid address %x in %x", tc.addr, wire)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := ParseSriSm(wire)
			if err != nil {
				t.Fatal(err)
			}
			clear(wire)
			if !bytes.Equal(got.SmRpSmea, tc.addr) {
				t.Fatalf("got %x, want %x", got.SmRpSmea, tc.addr)
			}
		})
	}
}

func TestNilOperationReceivers(t *testing.T) {
	for _, arg := range []marshaler{
		(*UpdateLocation)(nil),
		(*UpdateGprsLocation)(nil),
		(*CancelLocation)(nil),
		(*PurgeMS)(nil),
		(*ProvideSubscriberInfo)(nil),
		(*SendAuthenticationInfoV2)(nil),
		(*SriSmRes)(nil),
		(*MtFsmRes)(nil),
		(*MoFsmRes)(nil),
		(*UpdateLocationRes)(nil),
		(*UpdateGprsLocationRes)(nil),
		(*SendAuthenticationInfoRes)(nil),
		(*SendAuthenticationInfoV2Res)(nil),
		(*PurgeMSRes)(nil),
		(*AnyTimeInterrogationRes)(nil),
		(*ProvideSubscriberInfoRes)(nil),
		(*Sri)(nil),
		(*SriRes)(nil),
		(*InformServiceCentre)(nil),
		(*CancelLocationRes)(nil),
	} {
		t.Run(fmt.Sprintf("%T", arg), func(t *testing.T) {
			data, err := arg.Marshal()
			if !errors.Is(err, ErrNilArgument) || data != nil {
				t.Fatalf("got %x, %v", data, err)
			}
		})
	}
}

// Share the message, negotiated codec and read-only input across goroutines.
// Each decode and encode must own its result, including the TPDU and USSD bytes.
func TestConcurrentOperationOwnership(t *testing.T) {
	for _, tc := range operationCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			codec, err := ComponentCodecFor(tc.context)
			if err != nil {
				t.Fatal(err)
			}
			data, err := tc.message.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			original := bytes.Clone(data)
			value, err := codec.ParseArgument(tc.op, data)
			if err != nil {
				t.Fatal(err)
			}
			for worker := range 8 {
				t.Run(fmt.Sprint(worker), func(t *testing.T) {
					t.Parallel()
					for range 8 {
						encoded, err := codec.MarshalArgument(tc.op, value)
						if err != nil || !bytes.Equal(encoded, original) {
							t.Fatalf("component marshal: %x %v", encoded, err)
						}
						clear(encoded)
						sent, err := tc.message.Marshal()
						if err != nil || !bytes.Equal(sent, original) {
							t.Fatalf("marshal: %x %v", sent, err)
						}
						decoded, err := tc.parse(sent)
						if err != nil {
							t.Fatal(err)
						}
						clear(sent)
						again, err := decoded.Marshal()
						if err != nil || !bytes.Equal(again, original) || !bytes.Equal(data, original) {
							t.Fatalf("wire reuse: %x %v", again, err)
						}
					}
				})
			}
		})
	}
}
