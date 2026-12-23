package gsmmap

import (
	"bytes"
	"errors"
	"testing"

	identity "github.com/gomaja/go-3gpp-identity"
	"github.com/gomaja/go-asn1-gsmmap/address"
	"github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
)

func checkSender(t *testing.T, msg marshaler, valid bool) {
	t.Helper()
	wire, err := msg.Marshal()
	if (err == nil) != valid || (wire != nil) != valid {
		t.Fatalf("%T.Marshal returned %d octets, %v (valid=%t)", msg, len(wire), err, valid)
	}
}

func correlatedMO(t *testing.T, hlr string) *MoFsm {
	t.Helper()
	m := knownMoFsm(t)
	m.CorrelationID = &SriSmCorrelationID{HlrID: hlr, SipUriA: HexBytes("sip:a@example.com"), SipUriB: HexBytes("sip:b@example.com")}
	m.SmDeliveryOutcome = new(SmDeliveryAbsentSubscriber)
	return m
}

func TestCorrelationSenders(t *testing.T) {
	for _, tc := range []struct {
		name, hlr, a string
		valid        bool
	}{
		{"only B", "", "", true},
		{"with HLR", "204080", "", false},
		{"with A", "", "sip:a@example.com", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &SriSmCorrelationID{HlrID: tc.hlr, SipUriA: HexBytes(tc.a), SipUriB: HexBytes("sip:b@example.com")}
			for _, msg := range destinationMessages(c, "000000000000000", address.NatureInternational, address.PlanISDN) {
				checkSender(t, msg, tc.valid)
			}
		})
	}
	for _, tc := range []struct {
		name   string
		change func(*MoFsm)
	}{
		{"missing HLR", func(m *MoFsm) { m.CorrelationID.HlrID = "" }},
		{"missing A", func(m *MoFsm) { m.CorrelationID.SipUriA = nil }},
		{"missing B", func(m *MoFsm) { m.CorrelationID.SipUriB = nil }},
		{"missing outcome", func(m *MoFsm) { m.SmDeliveryOutcome = nil }},
		{"success", func(m *MoFsm) { m.SmDeliveryOutcome = new(SmDeliverySuccessfulTransfer) }},
	} {
		t.Run("MO/"+tc.name, func(t *testing.T) {
			m := correlatedMO(t, "204080")
			tc.change(m)
			checkSender(t, m, false)
		})
	}
	m := correlatedMO(t, "204080")
	checkSender(t, m, true)
	m.SmDeliveryOutcome = new(SmDeliveryMemoryCapacityExceeded)
	checkSender(t, m, true)
	mt := knownMtFsm(t)
	mt.CorrelationID = m.CorrelationID
	checkSender(t, mt, false)
	mt.CorrelationID.HlrID = ""
	checkSender(t, mt, true)
	mt.SmRpDa = SmRpDa{LMSI: HexBytes{1, 2, 3, 4}}
	checkSender(t, mt, false)
}

func destinationMessages(c *SriSmCorrelationID, digits string, nature, plan uint8) []marshaler {
	r := minimalReportSMDeliveryStatus()
	r.MSISDN, r.MSISDNNature, r.MSISDNPlan, r.CorrelationID = digits, nature, plan, c
	r.IMSI = "204080"
	return []marshaler{
		&SriSm{MSISDN: digits, MSISDNNature: nature, MSISDNPlan: plan, ServiceCentreAddress: "456", IMSI: "204080", CorrelationID: c},
		r,
		&AlertServiceCentre{MSISDN: digits, MSISDNNature: nature, MSISDNPlan: plan, ServiceCentreAddress: "456", CorrelationID: c},
	}
}

func TestDummyMSISDNRequiresIMSI(t *testing.T) {
	for _, tc := range []struct {
		name string
		cid  *SriSmCorrelationID
	}{
		{"uncorrelated", nil},
		{"correlated", &SriSmCorrelationID{SipUriB: HexBytes("sip:b@example.com")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := minimalReportSMDeliveryStatus()
			r.MSISDN, r.CorrelationID = dummyMSISDN, tc.cid
			s := &SriSm{MSISDN: dummyMSISDN, ServiceCentreAddress: "456", CorrelationID: tc.cid}
			for _, msg := range []marshaler{s, r} {
				if wire, err := msg.Marshal(); wire != nil || !errors.Is(err, identity.ErrEmpty) {
					t.Errorf("%T.Marshal = %x, %v, want nil, identity.ErrEmpty", msg, wire, err)
				}
			}
		})
	}
}

func TestCorrelatedMSISDN(t *testing.T) {
	const dummy = "000000000000000"
	c := &SriSmCorrelationID{SipUriB: HexBytes("sip:b@example.com")}
	for _, tc := range []struct {
		name, digits string
		nature, plan uint8
		valid        bool
	}{
		{"ordinary", "123", address.NatureInternational, address.PlanISDN, false},
		{"short zeros", "00000000000000", address.NatureInternational, address.PlanISDN, false},
		{"national", dummy, address.NatureNational, address.PlanISDN, false},
		{"private", dummy, address.NatureInternational, address.PlanPrivate, false},
		{"telex", dummy, address.NatureInternational, address.PlanTelex, false},
		{"default", dummy, 0, 0, true},
		{"international", dummy, address.NatureInternational, address.PlanISDN, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, msg := range destinationMessages(c, tc.digits, tc.nature, tc.plan) {
				checkSender(t, msg, tc.valid)
			}
			if tc.digits == dummy {
				got, err := encodeMSISDN(dummy, tc.nature, tc.plan)
				if tc.valid {
					if err != nil || !bytes.Equal(got, []byte{0x91, 0, 0, 0, 0, 0, 0, 0, 0xf0}) {
						t.Errorf("dummy MSISDN = %x, %v", got, err)
					}
				} else if err == nil || got != nil {
					t.Errorf("invalid metadata encoded as %x, %v", got, err)
				}
			}
		})
	}
}

func TestDummyMSISDNReceiverMetadata(t *testing.T) {
	// Received as unknown/unknown, then sent as international ISDN.
	wire := mustHex(t, "301280098000000000000000f081010082029121")
	got, err := ParseSriSm(wire)
	if err != nil || got.MSISDNNature != 0 || got.MSISDNPlan != 0 {
		t.Fatalf("ParseSriSm: %+v, %v", got, err)
	}
	got.IMSI = "204080"
	out, err := got.Marshal()
	if err != nil || out[4] != 0x91 || got.MSISDNNature != 0 || got.MSISDNPlan != 0 {
		t.Fatalf("Marshal: %x, %v, input %+v", out, err, got)
	}
}

func TestMtCorrelationURIs(t *testing.T) {
	a, b := HexBytes("sip:a@example.com"), HexBytes("sip:b@example.com")
	for _, tc := range []struct {
		name  string
		a, b  HexBytes
		valid bool
	}{
		{"missing A", nil, b, false}, {"empty A", HexBytes{}, b, false},
		{"missing B", a, nil, false}, {"empty B", a, HexBytes{}, false},
		{"both", a, b, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := knownMtFsm(t)
			m.CorrelationID = &SriSmCorrelationID{SipUriA: tc.a, SipUriB: tc.b}
			checkSender(t, m, tc.valid)
		})
	}
}

func TestAlertServiceCentreInterfaces(t *testing.T) {
	node := &NetworkNodeDiameterAddress{DiameterName: HexBytes("node.example.com"), DiameterRealm: HexBytes("example.com")}
	c := &SriSmCorrelationID{SipUriB: HexBytes("sip:b@example.com")}
	availability := HexBytes{1, 2, 3, 4}
	base := AlertServiceCentre{MSISDN: "000000000000000", MSISDNNature: address.NatureInternational, MSISDNPlan: address.PlanISDN, ServiceCentreAddress: "456"}
	hlr := base
	hlr.CorrelationID, hlr.MaximumUeAvailabilityTime = c, availability
	checkSender(t, &hlr, true)
	for name, set := range map[string]func(*AlertServiceCentre){
		"event":         func(a *AlertServiceCentre) { a.SmsGmscAlertEvent = new(SmsGmscAlertMsUnderNewServingNode) },
		"GMSC Diameter": func(a *AlertServiceCentre) { a.SmsGmscDiameterAddress = node },
		"SGSN":          func(a *AlertServiceCentre) { a.NewSGSNNumber = "123" },
		"SGSN Diameter": func(a *AlertServiceCentre) { a.NewSGSNDiameterAddress = node },
		"MME":           func(a *AlertServiceCentre) { a.NewMMENumber = "123" },
		"MME Diameter":  func(a *AlertServiceCentre) { a.NewMMEDiameterAddress = node },
		"MSC":           func(a *AlertServiceCentre) { a.NewMSCNumber = "123" },
	} {
		t.Run(name, func(t *testing.T) {
			a := base
			a.IMSI = "001010123456789"
			set(&a)
			a.CorrelationID = c
			checkSender(t, &a, false)
			a.CorrelationID = nil
			a.MaximumUeAvailabilityTime = availability
			checkSender(t, &a, false)
			a.MaximumUeAvailabilityTime = nil
			a.SmsGmscAlertEvent = new(SmsGmscAlertMsUnderNewServingNode)
			checkSender(t, &a, true)
		})
	}
}

func TestMtRetransmissionRequiresGMSC(t *testing.T) {
	m := knownMtFsm(t)
	m.MaximumRetransmissionTime = HexBytes{1, 2, 3, 4}
	checkSender(t, m, false)
	for _, tc := range []struct {
		digits string
		valid  bool
	}{
		{"*#12", false}, {"1234567890123456", false},
		{"123", true}, {"123456789012345", true},
	} {
		m.SmsGmscAddress = tc.digits
		for _, timer := range []HexBytes{nil, {1, 2, 3, 4}} {
			m.MaximumRetransmissionTime = timer
			checkSender(t, m, tc.valid)
		}
	}
}

func TestSingleAttemptOutcomes(t *testing.T) {
	for _, outcome := range []SmDeliveryOutcome{SmDeliveryAbsentSubscriber, SmDeliveryMemoryCapacityExceeded, SmDeliverySuccessfulTransfer} {
		r := minimalReportSMDeliveryStatus()
		r.SmDeliveryOutcome = outcome
		checkSender(t, r, true)
		r.SingleAttemptDelivery = true
		checkSender(t, r, outcome != SmDeliverySuccessfulTransfer)
	}
}

func TestSingleAttemptAdditionalOutcomes(t *testing.T) {
	r := minimalReportSMDeliveryStatus()
	r.SingleAttemptDelivery = true
	for _, field := range []**SmDeliveryOutcome{&r.AdditionalSMDeliveryOutcome, &r.IpSmGwSmDeliveryOutcome, &r.Smsf3gppDeliveryOutcome, &r.SmsfNon3gppDeliveryOutcome} {
		*field = new(SmDeliverySuccessfulTransfer)
		if _, err := r.Marshal(); !errors.Is(err, ErrSingleAttemptDeliveryOutcome) {
			t.Errorf("additional success: %v", err)
		}
		*field = new(SmDeliveryAbsentSubscriber)
		checkSender(t, r, true)
		*field = nil
	}
}

func TestMSISDNSenders(t *testing.T) {
	for _, n := range []string{"*#12", "12abc", "**21*4917#", "1234567890123456", "١٢", "123456789012345", "000000000000000"} {
		t.Run(n, func(t *testing.T) {
			valid := n == "123456789012345" || n == "000000000000000"
			mo := knownMoFsm(t)
			mo.SmRpOa.MSISDN = n
			psl, slr := pslArg(), minimalSLRArg()
			psl.MSISDN, slr.MSISDN = n, n
			for _, msg := range []marshaler{
				mo, psl, slr,
				&SriSm{MSISDN: n, ServiceCentreAddress: "12", IMSI: "204080"},
				&Sri{MSISDN: n, GmscOrGsmSCFAddress: "34"},
				&SriRes{MSISDN: n},
				&USSDArg{USSDString: HexBytes{1}, MSISDN: n},
				&InsertSubscriberDataArg{MSISDN: n},
				&InsertSubscriberDataArg{AdditionalMSISDN: n},
				&AnyTimeInterrogationRes{SubscriberInfo: SubscriberInfo{MnpInfoRes: &MnpInfoRes{MSISDN: n}}},
				&SriLcs{MlcNumber: "12", TargetMS: SubscriberIdentity{MSISDN: n}},
				&ReportSMDeliveryStatus{MSISDN: n, ServiceCentreAddress: "12", IMSI: "204080"},
				&AlertServiceCentre{MSISDN: n, ServiceCentreAddress: "12"},
				&InformServiceCentre{StoredMSISDN: n}, &ReportSMDeliveryStatusRes{StoredMSISDN: n},
			} {
				wire, err := msg.Marshal()
				if (err == nil) != valid || (wire != nil) != valid || (!valid && !errors.Is(err, ErrMSISDNInvalid)) {
					t.Errorf("%T.Marshal: %v", msg, err)
				}
			}
		})
	}
}

func TestAuthenticationVectorRequests(t *testing.T) {
	for _, tc := range []struct {
		name       string
		node       *RequestingNodeType
		count      int
		extra      *int
		eps, valid bool
	}{
		{"missing node", nil, 1, new(1), false, false},
		{"MME", new(RequestingNodeMme), 1, new(1), false, false},
		{"SGSN", new(RequestingNodeSgsn), 1, new(1), true, false},
		{"EPS without count", new(RequestingNodeMmeSgsn), 1, nil, true, false},
		{"combined missing count", new(RequestingNodeMmeSgsn), 1, nil, false, false},
		{"combined zero count", new(RequestingNodeMmeSgsn), 1, new(0), false, false},
		{"MME only", new(RequestingNodeMme), 1, nil, false, true},
		{"SGSN only", new(RequestingNodeSgsn), 1, nil, false, true},
		{"combined", new(RequestingNodeMmeSgsn), 5, new(2), false, true},
		{"combined EPS", new(RequestingNodeMmeSgsn), 5, new(2), true, true},
		{"BSF one", new(RequestingNodeBsf), 1, nil, false, true},
		{"BSF two", new(RequestingNodeBsf), 2, nil, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkSender(t, &SendAuthenticationInfo{IMSI: "001010123456789", NumberOfRequestedVectors: tc.count, RequestingNodeType: tc.node, NumberOfRequestedAdditionalVectors: tc.extra, AdditionalVectorsAreForEPS: tc.eps}, tc.valid)
		})
	}
}

func TestUSSDArgumentFields(t *testing.T) {
	checkSender(t, &USSDArg{USSDString: HexBytes{1}, MSISDN: "12", AlertingPattern: new(AlertingCategory3)}, false)
}

func TestUSSDComponentFields(t *testing.T) {
	codec, err := ComponentCodecFor("0.4.0.0.1.0.19.2")
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range []int64{59, 60, 61} {
		for _, msisdn := range []bool{false, true} {
			for _, alert := range []bool{false, true} {
				a := gsm_map.USSDArg{UssdDataCodingScheme: []byte{15}, UssdString: []byte{1}}
				if msisdn {
					a.Msisdn = &gsm_map.ISDNAddressString{0x91, 0x21}
				}
				if alert {
					a.AlertingPattern = &gsm_map.AlertingPattern{0}
				}
				valid := (!alert || op != 59) && (!msisdn || op == 59)
				wire, err := codec.MarshalArgument(op, a)
				if (err == nil) != valid || (wire != nil) != valid {
					t.Errorf("op %d, msisdn %t, alert %t: %v", op, msisdn, alert, err)
				}
			}
		}
	}
}

func TestAreaTypeLayout(t *testing.T) {
	for typ, size := range []int{2, 3, 5, 6, 7, 7} {
		for n := 2; n <= 7; n++ {
			a := &Area{AreaType: AreaType(typ), AreaIdentification: HexBytes{0x21, 0xf3, 0x54, 1, 2, 3, 4}[:n]}
			if _, err := convertAreaToWire(a); (err == nil) != (size == n) {
				t.Errorf("type %d, length %d: %v", typ, n, err)
			}
		}
	}
	for _, b := range []byte{0x03, 0x13, 0xe3, 0xfa} {
		if _, err := convertAreaToWire(&Area{AreaType: AreaTypeCountryCode, AreaIdentification: HexBytes{0x21, b}}); err == nil {
			t.Errorf("accepted MCC ending %02x", b)
		}
	}
}

func TestAdditionalLCSNode(t *testing.T) {
	for _, node := range []bool{false, true} {
		for _, caps := range []bool{false, true} {
			for _, addr := range []bool{false, true} {
				r := minimalSriLcsRes()
				if node {
					r.LcsLocationInfo.AdditionalNumber = &AdditionalNumber{SgsnNumber: "234"}
				}
				if caps {
					r.LcsLocationInfo.AdditionalLCSCapabilitySets = &SupportedLCSCapabilitySets{LcsCapabilitySet1: true}
				}
				if addr {
					r.AdditionalVGmlcAddress = "192.0.2.1"
				}
				valid := node || (!addr && !caps)
				if _, err := r.Marshal(); (err == nil) != valid {
					t.Errorf("node %t caps %t address %t: %v", node, caps, addr, err)
				}
			}
		}
	}
}

func TestSAIPresentRequiresCell(t *testing.T) {
	for _, tc := range []struct {
		name     string
		cgi, lai HexBytes
		valid    bool
	}{
		{"absent", nil, nil, false},
		{"LAI", nil, HexBytes{0x21, 0xf3, 0x54, 1, 2}, false},
		{"short", HexBytes{0x21, 0xf3, 0x54, 1, 2, 3}, nil, false},
		{"SAI", HexBytes{0x21, 0xf3, 0x54, 1, 2, 3, 4}, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, cs := convertCSLocationToAsn1(&CSLocationInformation{SAIPresent: true, CellGlobalId: tc.cgi, LAI: tc.lai})
			_, ps := convertGPRSLocationToAsn1(&GPRSLocationInformation{SAIPresent: true, CellGlobalId: tc.cgi, LAI: tc.lai})
			slr := minimalSLRArg()
			slr.SaiPresent, slr.CellGlobalId, slr.LAI = true, tc.cgi, tc.lai
			_, slrErr := slr.Marshal()
			_, psl := (&ProvideSubscriberLocationRes{LocationEstimate: make(HexBytes, 7), SaiPresent: true, CellGlobalId: tc.cgi, LAI: tc.lai}).Marshal()
			for name, err := range map[string]error{"CS": cs, "GPRS": ps, "PSL": psl, "SLR": slrErr} {
				if (err == nil) != tc.valid {
					t.Errorf("%s: %v", name, err)
				}
			}
		})
	}
}

func TestNilSenderArguments(t *testing.T) {
	for _, msg := range []marshaler{(*MtFsm)(nil), (*MoFsm)(nil), (*SriSm)(nil), (*AlertServiceCentre)(nil), (*SendAuthenticationInfo)(nil)} {
		if wire, err := msg.Marshal(); wire != nil || !errors.Is(err, ErrNilArgument) {
			t.Errorf("%T.Marshal returned %x, %v", msg, wire, err)
		}
	}
}
