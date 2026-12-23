// Test cases ported from go-gsmmap/parse_test.go.
// These use real network captures and labelled derived vectors to validate
// BER parse/marshal round-trips against the original library.

package gsmmap

import (
	"encoding/hex"
	"errors"
	"testing"

	"github.com/gomaja/go-sms/encoding/tpdu"
	"github.com/google/go-cmp/cmp"
)

func TestParseSriSmCapturedOverlengthMSISDN(t *testing.T) {
	// Original non-DER capture. The last MSISDN octet 82 carries two digits.
	wire := mustHex(t, "30188009915282051447720982810101820891328490001015f8")
	got, err := ParseSriSm(wire)
	if err != nil || got.MSISDN != "2528504174279028" {
		t.Fatalf("ParseSriSm: %+v, %v", got, err)
	}
	if data, err := got.Marshal(); data != nil || !errors.Is(err, ErrMSISDNInvalid) {
		t.Fatalf("Marshal: %x, %v", data, err)
	}
}

func TestParseSriSm(t *testing.T) {
	tests := []struct {
		name                string
		hexString           string
		expectError         bool
		matchMarshaledBytes bool
	}{
		{
			name:                "Valid SRI SM",
			hexString:           "301380069122608538188101ff8206912260909899",
			expectError:         false,
			matchMarshaledBytes: true,
		},
		{
			name: "Derived 15-digit SRI SM - nonDER",
			// Derived from the capture above by replacing 82 with f2 (filler).
			// msisdn is ISDN-AddressString SIZE (1..9), TS 29.002 §17.7.8; sm-RP-PRI TRUE=0x01 is non-DER.
			hexString:           "301880099152820514477209f2810101820891328490001015f8",
			expectError:         false,
			matchMarshaledBytes: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			originalBytes, err := hex.DecodeString(tc.hexString)
			if err != nil {
				t.Fatalf("Failed to decode hex string: %v", err)
			}

			sriSm, err := ParseSriSm(originalBytes)
			if err != nil {
				t.Fatalf("Failed to parse SriSm: %v", err)
			}

			marshaledBytes, err := sriSm.Marshal()
			if (err != nil) != tc.expectError {
				t.Fatalf("Unexpected error status: got %v, expected error: %v", err, tc.expectError)
			}

			if err == nil && tc.matchMarshaledBytes {
				if diff := cmp.Diff(originalBytes, marshaledBytes); diff != "" {
					t.Errorf("Marshaled bytes don't match original (-original +marshaled):\n%s", diff)
				}
			}
		})
	}
}

func TestParseSriSmRes(t *testing.T) {
	tests := []struct {
		name        string
		hexString   string
		expectError bool
	}{
		{
			name:        "Valid SRI SM Response",
			hexString:   "3015040882131068584836f3a0098107917394950862f6",
			expectError: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			originalBytes, err := hex.DecodeString(tc.hexString)
			if err != nil {
				t.Fatalf("Failed to decode hex string: %v", err)
			}

			sriSmRes, err := ParseSriSmRes(originalBytes)
			if err != nil {
				t.Fatalf("Failed to parse SriSmRes: %v", err)
			}

			marshaledBytes, err := sriSmRes.Marshal()
			if (err != nil) != tc.expectError {
				t.Fatalf("Unexpected error status: got %v, expected error: %v", err, tc.expectError)
			}

			if err == nil {
				if diff := cmp.Diff(originalBytes, marshaledBytes); diff != "" {
					t.Errorf("Marshaled bytes don't match original (-original +marshaled):\n%s", diff)
				}
			}
		})
	}
}

func TestParseMtFsm(t *testing.T) {
	tests := []struct {
		name        string
		hexString   string
		expectError bool
	}{
		{
			name:        "Valid MT FSM",
			hexString:   "3077800832140080803138f684069169318488880463040b916971101174f40000422182612464805bd2e2b1252d467ff6de6c47efd96eb6a1d056cb0d69b49a10269c098537586e96931965b260d15613da72c29b91261bde72c6a1ad2623d682b5996d58331271375a0d1733eee4bd98ec768bd966b41c0d",
			expectError: false,
		},
		{
			name:        "Valid MT FSM Concatenated (part 1)",
			hexString:   "3081b7800826610011829761f6840891328490000005f704819e4009d047f6dbfe06000042217251400000a00500035f020190e53c0b947fd741e8b0bd0c9abfdb6510bcec26a7dd67d09c5e86cf41693728ffaecb41f2f2393da7cbc3f4f4db0d82cbdfe3f27cee0241d9e5f0bc0c32bfd9ecf71d44479741ecb47b0da2bf41e3771bce2ed3cb203abadc0685dd64d09c1e96d341e4323b6d2fcbd3ee33888e96bfeb6734e8c87edbdf2190bc3c96d7d3f476d94d77d5e70500",
			expectError: false,
		},
		{
			name:        "Valid MT FSM Concatenated (part 2)",
			hexString:   "3042800826610011829761f6840891328490000005f7042c4409d047f6dbfe060000422172514000001d0500035f0202cae8ba5c9e2ecb5de377fb157ea9d1b0d93b1e06",
			expectError: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			originalBytes, err := hex.DecodeString(tc.hexString)
			if err != nil {
				t.Fatalf("Failed to decode hex string: %v", err)
			}

			mtFsm, err := ParseMtFsm(originalBytes)
			if err != nil {
				t.Fatalf("Failed to parse MtFsm: %v", err)
			}

			marshaledBytes, err := mtFsm.Marshal()
			if (err != nil) != tc.expectError {
				t.Fatalf("Unexpected error status: got %v, expected error: %v", err, tc.expectError)
			}

			if err == nil {
				if diff := cmp.Diff(originalBytes, marshaledBytes); diff != "" {
					t.Errorf("Marshaled bytes don't match original (-original +marshaled):\n%s", diff)
				}
			}
		})
	}
}

func TestParseMoFsm(t *testing.T) {
	tests := []struct {
		name        string
		hexString   string
		expectError bool
		wantErr     error
	}{
		{
			name:        "Valid MO FSM",
			hexString:   "302d84069122609098998206912260539128041b01510a912260716622000011d972180d4a82eee13928cc7ebbcb20",
			expectError: false,
		},
		{
			name:        "Valid MO FSM Concatenated (part 1)",
			hexString:   "3081ab84069122609098998206912260532023048198413f0a9122600650150000a0050003020201a8e8f41c949e83c220f6db7d06b5cbf379f85cd6819a61f93deca6a2d373507a0e0a83d86ff719d42ecfe7e17359076a86e5f7b09b8a4ecf41e939280c62bfdd6750bb3c9f87cf651da81996dfc36e2a3a3d07a5e7a03088fd769f41edf27c1e3e9775a066587e0fbba9e8f41c949e83c220f6db7d06b5cbf379f85cd6819a61f93deca6a2d3",
			expectError: false,
		},
		{
			name:        "Valid MO FSM Concatenated (part 2)",
			hexString:   "303c84069122609098998206912260532023042a41400a912260065015000022050003020202e6a0f41c1406b1dfee33a85d9ecfc3e7b20ed40ccbef6137",
			expectError: false,
		},
		{
			name:        "Invalid Packet for MO FSM 1",
			hexString:   "301380069122608538188101ff8206912260909899",
			expectError: true,
		},
		{
			name:        "Reject MT FSM with IMSI DA and SCA OA",
			hexString:   "3081b7800826610011829761f6840891328490000005f704819e4009d047f6dbfe06000042217251400000a00500035f020190e53c0b947fd741e8b0bd0c9abfdb6510bcec26a7dd67d09c5e86cf41693728ffaecb41f2f2393da7cbc3f4f4db0d82cbdfe3f27cee0241d9e5f0bc0c32bfd9ecf71d44479741ecb47b0da2bf41e3771bce2ed3cb203abadc0685dd64d09c1e96d341e4323b6d2fcbd3ee33888e96bfeb6734e8c87edbdf2190bc3c96d7d3f476d94d77d5e70500",
			expectError: true,
			wantErr:     ErrMoFsmUnexpectedTPDUType,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			originalBytes, err := hex.DecodeString(tc.hexString)
			if err != nil {
				t.Fatalf("Failed to decode hex string: %v", err)
			}

			moFsm, err := ParseMoFsm(originalBytes)
			if (err != nil) != tc.expectError {
				t.Fatalf("Unexpected error status during parsing: got %v, expected error: %v", err, tc.expectError)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("Unexpected parsing error: got %v, want %v", err, tc.wantErr)
			}

			if tc.expectError && err != nil {
				t.Logf("Expected error occurred in test case '%s': %v", tc.name, err)
				return
			}

			marshaledBytes, err := moFsm.Marshal()
			if err != nil {
				t.Fatalf("Failed to marshal MoFsm: %v", err)
			}

			if diff := cmp.Diff(originalBytes, marshaledBytes); diff != "" {
				t.Errorf("Marshaled bytes don't match original (-original +marshaled):\n%s", diff)
			}
		})
	}
}

func TestParseMoFsmRejectsCapturedMtForwardSMV2(t *testing.T) {
	// Captured from temp_wireshark/issue-2.pcapng frame 33:
	// TCAP forwardSM(46) in shortMsgMT-RelayContext-v2 carries
	// MT-ForwardSM-Arg with an SMS-DELIVER TPDU. Per 3GPP TS 29.002
	// V19.1.0 §17.7.6, MO-ForwardSM-Arg and MT-ForwardSM-Arg
	// share the same leading fields; TS 23.040 V20.0.0 clause 9.2.2
	// makes the TPDU direction the discriminator here.
	data, err := hex.DecodeString("3056800822589172230006f7840891328490000033f00440040d91328471112898f3000062805011948422324f2228e90c42a153500c34a3e1643010cd06a2c570391cc8268bd960a0a213548bc16020015990a6cb62b61a")
	if err != nil {
		t.Fatalf("hex decode: %v", err)
	}

	mtFsm, err := ParseMtFsm(data)
	if err != nil {
		t.Fatalf("ParseMtFsm: %v", err)
	}
	if mtFsm.SmRpDa.IMSI != "228519273200607" {
		t.Errorf("SmRpDa.IMSI: got %q, want %q", mtFsm.SmRpDa.IMSI, "228519273200607")
	}
	if mtFsm.SmRpOa.ServiceCentreAddressOA != "2348090000330" {
		t.Errorf("SmRpOa.ServiceCentreAddressOA: got %q, want %q", mtFsm.SmRpOa.ServiceCentreAddressOA, "2348090000330")
	}

	if _, err := ParseMoFsm(data); !errors.Is(err, ErrMoFsmUnexpectedTPDUType) {
		t.Fatalf("ParseMoFsm error: got %v, want ErrMoFsmUnexpectedTPDUType", err)
	}
}

func TestParseMtFsmAcceptsNoSmRpDaNoSmRpOaFromIssue3(t *testing.T) {
	// Captured from temp_wireshark/issue-3.pcapng frame 3:
	// TCAP forwardSM(46) in shortMsgMT-RelayContext-v2 carries an
	// MT-ForwardSM-Arg with noSM-RP-DA, noSM-RP-OA, and an SMS-DELIVER
	// TPDU. These RP address CHOICEs are defined by 3GPP TS 29.002 v19.1.0
	// clause 17.7.6 and used for subsequent MT transfers per clause 12.9.3;
	// they must not make the wrapper reject the message before TPDU direction
	// validation per 3GPP TS 23.040 V20.0.0 clause 9.2.2.
	data, err := hex.DecodeString("3067850085000461040b916971101911f900006280517153902159d2e2b1252d467ff6de6c47efd18c38980d27ac1589b9a1d02814d26cb1d92d17a40983311aee560bde6ec39b8d4623da8a4623cd188bc18a441b4c981b0e6d4259ac3814eee4bd5b4d26c3cd6c36")
	if err != nil {
		t.Fatalf("hex decode: %v", err)
	}

	mtFsm, err := ParseMtFsm(data)
	if err != nil {
		t.Fatalf("ParseMtFsm: %v", err)
	}
	if !mtFsm.SmRpDa.NoSmRpDa {
		t.Fatalf("SmRpDa: got %#v, want NoSmRpDa", mtFsm.SmRpDa)
	}
	if !mtFsm.SmRpOa.NoSmRpOa {
		t.Fatalf("SmRpOa: got %#v, want NoSmRpOa", mtFsm.SmRpOa)
	}
	if mtFsm.TPDU.SmsType() != tpdu.SmsDeliver {
		t.Fatalf("TPDU type: got %v, want %v", mtFsm.TPDU.SmsType(), tpdu.SmsDeliver)
	}

	marshaled, err := mtFsm.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if diff := cmp.Diff(data, marshaled); diff != "" {
		t.Fatalf("marshaled bytes mismatch (-want +got):\n%s", diff)
	}

	if _, err := ParseMoFsm(data); !errors.Is(err, ErrMoFsmUnexpectedTPDUType) {
		t.Fatalf("ParseMoFsm error: got %v, want ErrMoFsmUnexpectedTPDUType", err)
	}
}

func TestParseUpdateGprsLocation(t *testing.T) {
	tests := []struct {
		name                   string
		hexString              string
		expectError            bool
		expectedIMSI           string
		expectedSGSNNumber     string
		expectedSGSNAddress    string
		expectedGprsEnhSupport bool
		expectedLCSCapSets     *SupportedLCSCapabilitySets
	}{
		{
			name:                   "Valid UpdateGprsLocation (IPv4) With SGSNCapability",
			hexString:              "3022040862006630020000f20407911487390120f3040504d5378647a006830085020640",
			expectError:            false,
			expectedIMSI:           "260066032000002",
			expectedSGSNNumber:     "41789310023",
			expectedSGSNAddress:    "213.55.134.71",
			expectedGprsEnhSupport: true,
			expectedLCSCapSets:     &SupportedLCSCapabilitySets{LcsCapabilitySet2: true},
		},
		{
			name:                   "Valid UpdateGprsLocation with SGSNCapability",
			hexString:              "301e040821436587092143f5040791261806630000040504c0a80101a0028300",
			expectError:            false,
			expectedIMSI:           "123456789012345",
			expectedSGSNNumber:     "628160360000",
			expectedSGSNAddress:    "192.168.1.1",
			expectedGprsEnhSupport: true,
			expectedLCSCapSets:     nil,
		},
		{
			name:                   "Valid UpdateGprsLocation with SGSNCapability and LCS",
			hexString:              "3022040821436587092143f5040791261806630000040504c0a80101a0068300850206c0",
			expectError:            false,
			expectedIMSI:           "123456789012345",
			expectedSGSNNumber:     "628160360000",
			expectedSGSNAddress:    "192.168.1.1",
			expectedGprsEnhSupport: true,
			expectedLCSCapSets: &SupportedLCSCapabilitySets{
				LcsCapabilitySet1: true,
				LcsCapabilitySet2: true,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			originalBytes, err := hex.DecodeString(tc.hexString)
			if err != nil {
				t.Fatalf("Failed to decode hex string: %v", err)
			}

			updGprsLoc, err := ParseUpdateGprsLocation(originalBytes)
			if (err != nil) != tc.expectError {
				t.Fatalf("Unexpected error status during parsing: got %v, expected error: %v", err, tc.expectError)
			}

			if tc.expectError && err != nil {
				t.Logf("Expected error occurred in test case '%s': %v", tc.name, err)
				return
			}

			if updGprsLoc.IMSI != tc.expectedIMSI {
				t.Errorf("IMSI mismatch: got %s, expected %s", updGprsLoc.IMSI, tc.expectedIMSI)
			}
			if updGprsLoc.SgsnNumber != tc.expectedSGSNNumber {
				t.Errorf("SgsnNumber mismatch: got %s, expected %s", updGprsLoc.SgsnNumber, tc.expectedSGSNNumber)
			}
			if updGprsLoc.SGSNAddress != tc.expectedSGSNAddress {
				t.Errorf("SGSNAddress mismatch: got %s, expected %s", updGprsLoc.SGSNAddress, tc.expectedSGSNAddress)
			}

			if tc.expectedGprsEnhSupport {
				if updGprsLoc.SGSNCapability == nil {
					t.Error("Expected SGSNCapability but got nil")
				} else if !updGprsLoc.SGSNCapability.GprsEnhancementsSupportIndicator {
					t.Error("Expected GprsEnhancementsSupportIndicator to be true")
				}
			}

			if tc.expectedLCSCapSets != nil {
				if updGprsLoc.SGSNCapability == nil || updGprsLoc.SGSNCapability.SupportedLCSCapabilitySets == nil {
					t.Error("Expected SupportedLCSCapabilitySets but got nil")
				} else {
					if diff := cmp.Diff(tc.expectedLCSCapSets, updGprsLoc.SGSNCapability.SupportedLCSCapabilitySets); diff != "" {
						t.Errorf("SupportedLCSCapabilitySets mismatch (-expected +got):\n%s", diff)
					}
				}
			}

			marshaledBytes, err := updGprsLoc.Marshal()
			// TS 29.002 V19.1.0 §17.7.1 forbids SGSN LCS capability set1 on sending.
			if tc.expectedLCSCapSets != nil && tc.expectedLCSCapSets.LcsCapabilitySet1 {
				if !errors.Is(err, ErrSGSNCapabilityLCSSet1NotAllowed) {
					t.Fatalf("Marshal: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Failed to marshal UpdateGprsLocation: %v", err)
			}

			updGprsLoc2, err := ParseUpdateGprsLocation(marshaledBytes)
			if err != nil {
				t.Fatalf("Failed to re-parse marshaled UpdateGprsLocation: %v", err)
			}

			if diff := cmp.Diff(updGprsLoc, updGprsLoc2); diff != "" {
				t.Errorf("Round-trip semantic mismatch (-first +second):\n%s", diff)
			}
		})
	}
}

func TestParseUpdateLocationRes(t *testing.T) {
	tests := []struct {
		name              string
		hexString         string
		expectError       bool
		expectedHLRNumber string
	}{
		{
			name:              "Valid UpdateLocationRes",
			hexString:         "300704059126180663",
			expectError:       false,
			expectedHLRNumber: "62816036",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			originalBytes, err := hex.DecodeString(tc.hexString)
			if err != nil {
				t.Fatalf("Failed to decode hex string: %v", err)
			}

			updLocRes, err := ParseUpdateLocationRes(originalBytes)
			if (err != nil) != tc.expectError {
				t.Fatalf("Unexpected error status during parsing: got %v, expected error: %v", err, tc.expectError)
			}

			if tc.expectError && err != nil {
				t.Logf("Expected error occurred in test case '%s': %v", tc.name, err)
				return
			}

			if updLocRes.HlrNumber != tc.expectedHLRNumber {
				t.Errorf("HlrNumber mismatch: got %s, expected %s", updLocRes.HlrNumber, tc.expectedHLRNumber)
			}

			marshaledBytes, err := updLocRes.Marshal()
			if err != nil {
				t.Fatalf("Failed to marshal UpdateLocationRes: %v", err)
			}

			updLocRes2, err := ParseUpdateLocationRes(marshaledBytes)
			if err != nil {
				t.Fatalf("Failed to re-parse marshaled UpdateLocationRes: %v", err)
			}

			if diff := cmp.Diff(updLocRes, updLocRes2); diff != "" {
				t.Errorf("Round-trip semantic mismatch (-first +second):\n%s", diff)
			}
		})
	}
}

func TestParseUpdateGprsLocationRes(t *testing.T) {
	tests := []struct {
		name              string
		hexString         string
		expectError       bool
		expectedHLRNumber string
	}{
		{
			name:              "Valid UpdateGprsLocationRes",
			hexString:         "300704059126180663",
			expectError:       false,
			expectedHLRNumber: "62816036",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			originalBytes, err := hex.DecodeString(tc.hexString)
			if err != nil {
				t.Fatalf("Failed to decode hex string: %v", err)
			}

			updGprsLocRes, err := ParseUpdateGprsLocationRes(originalBytes)
			if (err != nil) != tc.expectError {
				t.Fatalf("Unexpected error status during parsing: got %v, expected error: %v", err, tc.expectError)
			}

			if tc.expectError && err != nil {
				t.Logf("Expected error occurred in test case '%s': %v", tc.name, err)
				return
			}

			if updGprsLocRes.HlrNumber != tc.expectedHLRNumber {
				t.Errorf("HlrNumber mismatch: got %s, expected %s", updGprsLocRes.HlrNumber, tc.expectedHLRNumber)
			}

			marshaledBytes, err := updGprsLocRes.Marshal()
			if err != nil {
				t.Fatalf("Failed to marshal UpdateGprsLocationRes: %v", err)
			}

			updGprsLocRes2, err := ParseUpdateGprsLocationRes(marshaledBytes)
			if err != nil {
				t.Fatalf("Failed to re-parse marshaled UpdateGprsLocationRes: %v", err)
			}

			if diff := cmp.Diff(updGprsLocRes, updGprsLocRes2); diff != "" {
				t.Errorf("Round-trip semantic mismatch (-first +second):\n%s", diff)
			}
		})
	}
}

func TestParseAnyTimeInterrogation(t *testing.T) {
	tests := []struct {
		name      string
		hexString string
	}{
		{
			name:      "MSISDN IMEI only",
			hexString: "301aa00a810891881047245232f9a1028600830891889006040000f8",
		},
		{
			name:      "MSISDN LocationInfo SubscriberState CurrentLocation PsDomain IMEI MsClassmark MnpRequestedInfo",
			hexString: "3027a00a810891881086450541f4a10f800081008300840101860085008700830891889006040000f4",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			originalBytes, err := hex.DecodeString(tc.hexString)
			if err != nil {
				t.Fatalf("Failed to decode hex string: %v", err)
			}

			parsed, err := ParseAnyTimeInterrogation(originalBytes)
			if err != nil {
				t.Fatalf("Failed to parse AnyTimeInterrogation: %v", err)
			}

			marshaledBytes, err := parsed.Marshal()
			if err != nil {
				t.Fatalf("Failed to marshal AnyTimeInterrogation: %v", err)
			}

			if diff := cmp.Diff(originalBytes, marshaledBytes); diff != "" {
				t.Errorf("Round-trip bytes mismatch (-original +marshaled):\n%s", diff)
			}
		})
	}
}

func TestParseUpdateLocation(t *testing.T) {
	tests := []struct {
		name                string
		hexString           string
		expectError         bool
		expectedIMSI        string
		expectedMSCNumber   string
		expectedVLRNumber   string
		expectedCamelPhases *SupportedCamelPhases
		expectedLCSCapSets  *SupportedLCSCapabilitySets
	}{
		{
			name:              "Valid UpdateLocation with VlrCapability (SupportedCamelPhases only)",
			hexString:         "3022040806076300938555f6810791261806630000040791261806630000a604800204c0",
			expectError:       false,
			expectedIMSI:      "607036003958556",
			expectedMSCNumber: "628160360000",
			expectedVLRNumber: "628160360000",
			expectedCamelPhases: &SupportedCamelPhases{
				Phase1: true,
				Phase2: true,
			},
			expectedLCSCapSets: nil,
		},
		{
			name:              "Valid UpdateLocation with VlrCapability (both SupportedCamelPhases and SupportedLCSCapabilitySets)",
			hexString:         "3026040832547090975937f2810791997627854900040791997627854900a608800205e0850206c0",
			expectError:       false,
			expectedIMSI:      "234507097995732",
			expectedMSCNumber: "996772589400",
			expectedVLRNumber: "996772589400",
			expectedCamelPhases: &SupportedCamelPhases{
				Phase1: true,
				Phase2: true,
				Phase3: true,
			},
			expectedLCSCapSets: &SupportedLCSCapabilitySets{
				LcsCapabilitySet1: true,
				LcsCapabilitySet2: true,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			originalBytes, err := hex.DecodeString(tc.hexString)
			if err != nil {
				t.Fatalf("Failed to decode hex string: %v", err)
			}

			updLoc, err := ParseUpdateLocation(originalBytes)
			if (err != nil) != tc.expectError {
				t.Fatalf("Unexpected error status during parsing: got %v, expected error: %v", err, tc.expectError)
			}

			if tc.expectError && err != nil {
				t.Logf("Expected error occurred in test case '%s': %v", tc.name, err)
				return
			}

			if updLoc.IMSI != tc.expectedIMSI {
				t.Errorf("IMSI mismatch: got %s, expected %s", updLoc.IMSI, tc.expectedIMSI)
			}
			if updLoc.MscNumber != tc.expectedMSCNumber {
				t.Errorf("MscNumber mismatch: got %s, expected %s", updLoc.MscNumber, tc.expectedMSCNumber)
			}
			if updLoc.VlrNumber != tc.expectedVLRNumber {
				t.Errorf("VlrNumber mismatch: got %s, expected %s", updLoc.VlrNumber, tc.expectedVLRNumber)
			}

			if tc.expectedCamelPhases != nil {
				if updLoc.VlrCapability == nil || updLoc.VlrCapability.SupportedCamelPhases == nil {
					t.Error("Expected SupportedCamelPhases but got nil")
				} else {
					if diff := cmp.Diff(tc.expectedCamelPhases, updLoc.VlrCapability.SupportedCamelPhases); diff != "" {
						t.Errorf("SupportedCamelPhases mismatch (-expected +got):\n%s", diff)
					}
				}
			}

			if tc.expectedLCSCapSets != nil {
				if updLoc.VlrCapability == nil || updLoc.VlrCapability.SupportedLCSCapabilitySets == nil {
					t.Error("Expected SupportedLCSCapabilitySets but got nil")
				} else {
					if diff := cmp.Diff(tc.expectedLCSCapSets, updLoc.VlrCapability.SupportedLCSCapabilitySets); diff != "" {
						t.Errorf("SupportedLCSCapabilitySets mismatch (-expected +got):\n%s", diff)
					}
				}
			}

			marshaledBytes, err := updLoc.Marshal()
			if err != nil {
				t.Fatalf("Failed to marshal UpdateLocation: %v", err)
			}

			updLoc2, err := ParseUpdateLocation(marshaledBytes)
			if err != nil {
				t.Fatalf("Failed to re-parse marshaled UpdateLocation: %v", err)
			}

			if diff := cmp.Diff(updLoc, updLoc2); diff != "" {
				t.Errorf("Round-trip semantic mismatch (-first +second):\n%s", diff)
			}
		})
	}
}
