package gsmmap

import "testing"

// TS 29.002 V19.1.0 §§12.2.3, 12.9.3. Only subsequent MT transfers
// omit both addresses. Each cross-direction choice is valid ASN.1.
func TestForwardSMAddressDirections(t *testing.T) {
	mo, mt := knownMoFsm(t), knownMtFsm(t)
	for _, tc := range []struct {
		name           string
		da             SmRpDa
		oa             SmRpOa
		wantMO, wantMT bool
	}{
		{"MO", mo.SmRpDa, mo.SmRpOa, true, false},
		{"MT", mt.SmRpDa, mt.SmRpOa, false, true},
		{"LMSI", SmRpDa{LMSI: HexBytes{1, 2, 3, 4}}, mt.SmRpOa, false, true},
		{"subsequent", SmRpDa{NoSmRpDa: true}, SmRpOa{NoSmRpOa: true}, false, true},
		{"service centres", mo.SmRpDa, mt.SmRpOa, false, false},
		{"subscribers", mt.SmRpDa, mo.SmRpOa, false, false},
		{"missing DA", SmRpDa{NoSmRpDa: true}, mt.SmRpOa, false, false},
		{"missing OA", mt.SmRpDa, SmRpOa{NoSmRpOa: true}, false, false},
	} {
		t.Run(tc.name+"/MO", func(t *testing.T) { checkSender(t, &MoFsm{SmRpDa: tc.da, SmRpOa: tc.oa, TPDU: mo.TPDU}, tc.wantMO) })
		t.Run(tc.name+"/MT", func(t *testing.T) { checkSender(t, &MtFsm{SmRpDa: tc.da, SmRpOa: tc.oa, TPDU: mt.TPDU}, tc.wantMT) })
	}
}
