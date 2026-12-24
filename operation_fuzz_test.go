package gsmmap

import (
	"bytes"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"github.com/gomaja/go-asn1-gsmmap/address"
	"github.com/gomaja/go-asn1-gsmmap/gsn"
	"github.com/gomaja/go-sms/encoding/tpdu"
)

// TS 29.002 V19.1.0 §§17.3.3, 17.6.1, 17.7.1. Operation 24 is
// available through ComponentCodec, including the version 4 context.
const gprsRetrieval OID = "0.4.0.0.1.0.33.4"

func TestGPRSDispatch(t *testing.T) {
	c, err := ComponentCodecFor(gprsRetrieval)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		role componentRole
		code int64
		data []byte
	}{
		{componentArgument, 0, []byte{0x30, 9, 0x80, 3, 0x00, 0x01, 0x10, 0x82, 2, 0x91, 0x21}},
		{componentResult, 0, []byte{0x30, 7, 0x80, 5, 4, 192, 0, 2, 1}},
		{componentError, 1, []byte{0x30, 3, 0x0a, 1, 0}},
	} {
		v, err := componentParse(c, tc.role, 24, tc.code, tc.data)
		if err != nil {
			t.Fatal(err)
		}
		wire, err := componentMarshal(c, tc.role, 24, tc.code, v)
		if err != nil || !bytes.Equal(wire, tc.data) {
			t.Fatalf("role %d: %x, %v", tc.role, wire, err)
		}
	}
	if _, err := c.ParseError(24, 32, []byte{0x30, 3, 10, 1, 0}); !errors.Is(err, ErrComponentErrorNotListed) {
		t.Fatalf("sm-DeliveryFailure for operation 24: %v", err)
	}
}

// Vary the actual OID as well as the component. A codec must retain its
// negotiated edition and allow the caller to reuse the receive buffer.
func FuzzMAPDispatch(f *testing.F) {
	for _, tc := range operationCases(f) {
		wire, err := tc.message.Marshal()
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(tc.context), uint8(componentArgument), tc.op, int64(0), wire)
	}
	for _, tc := range componentWires() {
		wire, err := hex.DecodeString(tc.wire)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(tc.acn), uint8(tc.role), tc.op, tc.errorCode, wire)
	}
	f.Add(string(gprsRetrieval), uint8(componentResult), int64(24), int64(0), []byte{0x30, 7, 0x80, 5, 4, 192, 0, 2, 1})
	f.Add("0.4.0.0.1.0.25.3", uint8(componentError), int64(44), int64(32), []byte{0x30, 3, 10, 1, 0})
	f.Add("0.4.0.0.1.0.1.9223372036854775808", uint8(0), int64(2), int64(0), []byte{})
	f.Fuzz(func(t *testing.T, name string, r uint8, op, code int64, raw []byte) {
		codec, err := ComponentCodecFor(OID(name))
		if err != nil {
			return
		}
		if name == "" {
			if codec.Edition() != EditionPhase1 || codec.Version() != 1 {
				t.Fatal("missing context must select phase 1")
			}
		} else if v, e := ApplicationContextVersion(OID(name)); e != nil || v != codec.Version() {
			t.Fatalf("version mismatch: %d, %v", v, e)
		}
		role := componentRole(r % 3)
		input := bytes.Clone(raw)
		value, err := componentParse(codec, role, op, code, input)
		if !bytes.Equal(input, raw) {
			t.Fatal("modified received parameter")
		}
		if err != nil || value == nil {
			return
		}
		first, err := componentMarshal(codec, role, op, code, value)
		if err != nil {
			return
		} // FuzzComponentCodec checks sender refusals.
		clear(input)
		second, err := componentMarshal(codec, role, op, code, value)
		if err != nil || !bytes.Equal(first, second) {
			t.Fatalf("receive buffer reuse changed encoding: %x, %x, %v", first, second, err)
		}
		again, err := componentParse(codec, role, op, code, second)
		if err != nil || again == nil {
			t.Fatalf("cannot parse fresh %T: %v", value, err)
		}
	})
}

func FuzzAddressIdentity(f *testing.F) {
	for _, digits := range []string{"", "00101", "001010", "123456789012340", "1234567890123456", "*#abc", "12F3"} {
		f.Add(digits, uint8(0x91))
	}
	f.Fuzz(func(t *testing.T, digits string, h byte) {
		if len(digits) > 64 {
			return
		}
		for _, id := range []identityField{identityIMSI, identityIMEI, identityIMEISV} {
			wire, err := encodeIdentityDigits(id, digits)
			if err != nil {
				continue
			}
			got, err := decodeIdentityDigits(id, wire)
			if err != nil || got != digits {
				t.Fatalf("identity %q: %x => %q, %v", digits, wire, got, err)
			}
		}
		nature, plan := h&0x70, h&0xf
		if msisdn, err := encodeMSISDN(digits, nature, plan); err == nil {
			got, _, _, err := decodeAddressField(msisdn)
			if err != nil || got != digits || len(digits) == 0 || len(digits) > 15 || strings.Trim(digits, "0123456789") != "" {
				t.Fatalf("MSISDN %q => %x => %q, %v", digits, msisdn, got, err)
			}
		}
		data, err := encodeAddressField(digits, nature, plan)
		if err != nil {
			return
		}
		got, n, p, err := decodeAddressField(data)
		if err != nil || got != digits || n != nature || p != plan || data[0] != h|0x80 {
			t.Fatalf("%q %02x: %x => %q %x %x, %v", digits, h, data, got, n, p, err)
		}
		ext, n, p, bcd := address.Decode(data)
		if !bytes.Equal(address.Encode(ext, n, p, bcd), data) {
			t.Fatal("address round trip")
		}
		for i := range data {
			data[i] ^= 0xff
		}
		if check, _, _, e := decodeAddressField(address.Encode(ext, n, p, bcd)); e != nil || check != digits {
			t.Fatal("address aliases wire")
		}
	})
}

func FuzzLocationHelpers(f *testing.F) {
	for _, raw := range [][]byte{
		{4, 192, 0, 2, 1},
		{0x50, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 255, 255, 192, 0, 2, 1},
		{0, 0, 0, 0, 0, 0, 0},
		{0x10, 0, 0, 0, 0, 0, 0, 1},
		{0x30, 0, 0, 0, 0, 0, 0, 2, 1, 0, 90},
		{0x30, 0, 0, 0, 0, 0, 0, 1, 2, 0, 90},
		{0x90, 0, 0, 0, 0, 0, 0, 0, 0, 2, 1, 0, 1, 90},
		lcsRulePolygon(),
	} {
		f.Add(raw)
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 91 {
			return
		}
		if ip, err := gsn.Parse(raw); err == nil {
			data, err := gsn.Build(ip)
			if err != nil || !bytes.Equal(data, raw[:1+int(raw[0]&63)]) {
				t.Fatalf("GSN %x => %s => %x, %v", raw, ip, data, err)
			}
		}
		for _, add := range []bool{false, true} {
			msg := &ProvideSubscriberLocationRes{}
			if add {
				msg.AddLocationEstimate = AddGeographicalInformation(raw)
			} else {
				msg.LocationEstimate = ExtGeographicalInformation(raw)
			}
			data, err := msg.Marshal()
			if err != nil {
				continue
			}
			result, err := ParseProvideSubscriberLocationRes(data)
			if err != nil {
				t.Fatal(err)
			}
			clear(data)
			got := []byte(result.LocationEstimate)
			if add {
				got = result.AddLocationEstimate
			}
			if !bytes.Equal(got, raw) {
				t.Fatalf("add=%t: %x => %x", add, raw, got)
			}
		}
	})
}

func FuzzUSSDText(f *testing.F) {
	for _, text := range []string{"*123#", "ABCDEFG\r", "£€", "مرحبا", strings.Repeat("A", 182), strings.Repeat("A", 183), "\xff"} {
		f.Add(text)
	}
	f.Fuzz(func(t *testing.T, text string) {
		if len(text) > 640 {
			return
		}
		for _, dcs := range []USSDDataCodingScheme{USSDDataCodingSchemeGSM7, USSDDataCodingSchemeUCS2} {
			wire, err := dcs.Encode(text)
			if err != nil {
				continue
			}
			if len(wire) < 1 || len(wire) > 160 {
				t.Fatalf("USSD length %d", len(wire))
			}
			got, err := dcs.Decode(wire)
			// TS 23.038 V20.0.0 §6.1.2.3.1 doubles a trailing CR at an octet boundary.
			doubledCR := dcs == USSDDataCodingSchemeGSM7 && strings.HasSuffix(text, "\r") && got == text+"\r"
			if err != nil || got != text && !doubledCR {
				t.Fatalf("DCS %x: %q => %x => %q, %v", dcs, text, wire, got, err)
			}
		}
	})
}

func FuzzSMRPAddress(f *testing.F) {
	for _, raw := range [][]byte{{3, 0x91, 0x21, 0xf3}, {2, 0xd0, 0x41}, {1, 0x91, 0xff}, {8, 0x91, 0x13, 0x26, 0x09, 0x10}, {0}} {
		f.Add(raw)
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 32 {
			return
		}
		msg := &SriSm{MSISDN: "123", ServiceCentreAddress: "456", SmRpSmea: bytes.Clone(raw)}
		data, err := msg.Marshal()
		if !bytes.Equal(msg.SmRpSmea, raw) {
			t.Fatal("modified sender bytes")
		}
		if err != nil {
			return
		}
		if len(raw) > 0 {
			var addr tpdu.Address
			if n, err := addr.UnmarshalBinary(raw); err != nil || n != len(raw) {
				t.Fatalf("invalid TP address %x, consumed %d: %v", raw, n, err)
			}
		}
		got, err := ParseSriSm(data)
		if err != nil {
			t.Fatal(err)
		}
		clear(data)
		if !bytes.Equal(got.SmRpSmea, raw) {
			t.Fatalf("address changed: %x => %x", raw, got.SmRpSmea)
		}
	})
}

// TS 29.002 V19.1.0 §17.7.8. Both alternatives start with PLMN-Id.
// Only MNC digit 3 (the high half of octet 2) can be filler.
func FuzzCellIdentity(f *testing.F) {
	f.Add([]byte{0x00, 0xf1, 0x10, 0x12, 0x34, 0x56, 0x78}, true)
	f.Add([]byte{0x13, 0x00, 0x62, 0x12, 0x34}, false)
	f.Add([]byte{0xfa, 0x00, 0x62, 0x12, 0x34}, false)
	f.Fuzz(func(t *testing.T, raw []byte, sai bool) {
		if len(raw) != 5 && len(raw) != 7 {
			return
		}
		var cgi, lai HexBytes
		if len(raw) == 5 {
			lai = raw
		} else {
			cgi = raw
		}
		plmn := raw[0]&15 <= 9 && raw[0]>>4 <= 9 && raw[1]&15 <= 9 && (raw[1]>>4 <= 9 || raw[1]>>4 == 15) && raw[2]&15 <= 9 && raw[2]>>4 <= 9
		choice, err := convertCellIdOrSaiToWire(cgi, lai, sai)
		if (err == nil) != (plmn && (!sai || len(raw) == 7)) {
			t.Fatalf("identity %x, SAI=%t: %v", raw, sai, err)
		}
		if err != nil {
			return
		}
		cell, area, err := convertWireToCellIdOrSai(choice)
		if err != nil || !bytes.Equal(cell, cgi) || !bytes.Equal(area, lai) {
			t.Fatalf("identity %x => cell %x, LAI %x: %v", raw, cell, area, err)
		}
	})
}
