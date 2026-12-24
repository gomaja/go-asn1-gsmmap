package gsmmap

import (
	"encoding/hex"
	"testing"

	"github.com/gomaja/go-tbcd"
)

type operationCase struct {
	name    string
	context OID
	op      int64
	message marshaler
	parse   func([]byte) (marshaler, error)
}

// Use the same arguments for high-level conversions and component dispatch.
// TS 29.002 V19.1.0 §§17.3.3, 17.5 define the contexts and operation codes.
func operationCases(tb testing.TB) []operationCase {
	tb.Helper()
	const imsi = "001010123456789"
	const number = "441234567890"
	info := RequestedInfo{LocationInformation: true, SubscriberState: true}
	forward := func(index int, parse func([]byte) (marshaler, error)) marshaler {
		raw, err := hex.DecodeString(forwardSMFuzzSeeds[index])
		if err != nil {
			tb.Fatal(err)
		}
		msg, err := parse(raw)
		if err != nil {
			tb.Fatal(err)
		}
		return msg
	}
	mt, mo := asParser(withoutParseOptions(ParseMtFsm)), asParser(withoutParseOptions(ParseMoFsm))
	payload, err := USSDDataCodingSchemeGSM7.Encode("*123#")
	if err != nil {
		tb.Fatal(err)
	}
	ussd := &USSDArg{DataCodingScheme: USSDDataCodingSchemeGSM7, USSDString: payload}
	return []operationCase{
		{"SRI-SM", "0.4.0.0.1.0.20.3", 45, &SriSm{MSISDN: number, ServiceCentreAddress: "44111222333"}, asParser(withoutParseOptions(ParseSriSm))},
		{"MT-ForwardSM", "0.4.0.0.1.0.25.3", 44, forward(2, mt), mt},
		{"MO-ForwardSM", "0.4.0.0.1.0.21.3", 46, forward(0, mo), mo},
		{"SendAuthenticationInfo", "0.4.0.0.1.0.14.3", 56, &SendAuthenticationInfo{IMSI: imsi, NumberOfRequestedVectors: 3}, asParser(ParseSendAuthenticationInfo)},
		{"UpdateLocation", "0.4.0.0.1.0.1.3", 2, &UpdateLocation{IMSI: imsi, MscNumber: number, VlrNumber: "44111222333"}, asParser(ParseUpdateLocation)},
		{"UpdateGprsLocation", "0.4.0.0.1.0.32.3", 23, &UpdateGprsLocation{IMSI: imsi, SgsnNumber: number, SGSNAddress: "192.0.2.1"}, asParser(ParseUpdateGprsLocation)},
		{"ProcessUnstructuredSS", "0.4.0.0.1.0.19.2", 59, ussd, asParser(ParseUSSDArg)},
		{"UnstructuredSS", "0.4.0.0.1.0.19.2", 60, ussd, asParser(ParseUSSDArg)},
		{"ATI", "0.4.0.0.1.0.29.3", 71, &AnyTimeInterrogation{SubscriberIdentity: SubscriberIdentity{IMSI: imsi}, GsmSCFAddress: number, RequestedInfo: info}, asParser(ParseAnyTimeInterrogation)},
		{"PSI", "0.4.0.0.1.0.28.3", 70, &ProvideSubscriberInfo{IMSI: imsi, RequestedInfo: info}, asParser(ParseProvideSubscriberInfo)},
	}
}

func BenchmarkOperation(b *testing.B) {
	for _, tc := range operationCases(b) {
		b.Run(tc.name, func(b *testing.B) {
			data, err := tc.message.Marshal()
			if err != nil {
				b.Fatal(err)
			}
			b.Run("Marshal", func(b *testing.B) {
				for b.Loop() {
					if _, err := tc.message.Marshal(); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Parse", func(b *testing.B) {
				for b.Loop() {
					if _, err := tc.parse(data); err != nil {
						b.Fatal(err)
					}
				}
			})
			codec, err := ComponentCodecFor(tc.context)
			if err != nil {
				b.Fatal(err)
			}
			b.Run("ComponentRoundTrip", func(b *testing.B) {
				for b.Loop() {
					value, err := codec.ParseArgument(tc.op, data)
					if err != nil {
						b.Fatal(err)
					}
					if _, err := codec.MarshalArgument(tc.op, value); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}

func BenchmarkHelpers(b *testing.B) {
	const digits = "001010123456789"
	wire, err := tbcd.Encode(digits)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("ISDNEncode", func(b *testing.B) {
		for b.Loop() {
			if _, err := encodeMSISDN(digits, 0x10, 1); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("IMSIEncode", func(b *testing.B) {
		for b.Loop() {
			if _, err := encodeIdentityDigits(identityIMSI, digits); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("IMSIDecode", func(b *testing.B) {
		for b.Loop() {
			if _, err := decodeIdentityDigits(identityIMSI, wire); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("TBCDEncode", func(b *testing.B) {
		for b.Loop() {
			if _, err := tbcd.Encode(digits); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("TBCDDecode", func(b *testing.B) {
		for b.Loop() {
			if _, err := tbcd.Decode(wire); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Context", func(b *testing.B) {
		for b.Loop() {
			if _, err := ComponentCodecFor("0.4.0.0.1.0.19.2"); err != nil {
				b.Fatal(err)
			}
		}
	})
}
