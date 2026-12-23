package gsmmap

import (
	"encoding/hex"
	"testing"
)

func BenchmarkPhase2Component(b *testing.B) {
	codec, err := ComponentCodecFor("0.4.0.0.1.0.1.2")
	if err != nil {
		b.Fatal(err)
	}
	wire, err := hex.DecodeString("300b8002912181010082029143")
	if err != nil {
		b.Fatal(err)
	}
	value, err := codec.ParseArgument(45, wire)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("Rules", func(b *testing.B) {
		for b.Loop() {
			if err := codec.checkComponentRules(45, 0, componentArgument, value); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Parse", func(b *testing.B) {
		for b.Loop() {
			if _, err := codec.ParseArgument(45, wire); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Marshal", func(b *testing.B) {
		for b.Loop() {
			if _, err := codec.MarshalArgument(45, value); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkAddressDecode(b *testing.B) {
	wire := []byte{0x91, 0x21, 0x43, 0x65, 0x87, 0x09, 0x21, 0x43, 0xf5}
	for b.Loop() {
		if _, _, _, err := decodeAddressField(wire); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkUSSDMarshal(b *testing.B) {
	for name, msg := range map[string]marshaler{
		"Arg": &USSDArg{USSDString: make([]byte, 160)},
		"Res": &USSDRes{USSDString: make([]byte, 160)},
	} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				if _, err := msg.Marshal(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkOpaqueEntries(b *testing.B) {
	paging := &UpdateLocation{IMSI: "001010123456789", MscNumber: "123", VlrNumber: "456", PagingArea: []HexBytes{{0x81, 2, 0x12, 0x34}, {0x80, 5, 0, 0xf1, 0x10, 0x12, 0x34}}}
	pdp := &AnyTimeInterrogationRes{SubscriberInfo: SubscriberInfo{PsSubscriberState: &PsSubscriberState{PsPDPActiveReachableForPaging: []HexBytes{{0x30, 7, 0x80, 1, 1, 0x82, 2, 0xf1, 0x21}}}}}
	// TS 29.002 V19.1.0 §17.3.3, networkLocUp and anyTimeInfoEnquiry.
	// Compare the public byte slices with keeping generated entries typed.
	update, err := ComponentCodecFor("0.4.0.0.1.0.1.3")
	if err != nil {
		b.Fatal(err)
	}
	ati, err := ComponentCodecFor("0.4.0.0.1.0.29.3")
	if err != nil {
		b.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		msg    marshaler
		parse  func([]byte) (marshaler, error)
		op     int64
		decode func(int64, []byte) (any, error)
		encode func(int64, any) ([]byte, error)
	}{
		{"Paging", paging, asParser(ParseUpdateLocation), 2, update.ParseArgument, update.MarshalArgument},
		{"PDP", pdp, asParser(ParseAnyTimeInterrogationRes), 71, ati.ParseResult, ati.MarshalResult},
	} {
		data, err := tc.msg.Marshal()
		if err != nil {
			b.Fatal(err)
		}
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				value, err := tc.parse(data)
				if err != nil {
					b.Fatal(err)
				}
				if _, err := value.Marshal(); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(tc.name+"Component", func(b *testing.B) {
			for b.Loop() {
				value, err := tc.decode(tc.op, data)
				if err != nil {
					b.Fatal(err)
				}
				if _, err := tc.encode(tc.op, value); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
