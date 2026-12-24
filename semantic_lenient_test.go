// semantic_lenient_test.go
//
// Every error FuzzParse accepts from Marshal (strictEncodeErrors) marks a
// value the package deliberately decodes but does not send. Each case below
// parses such a value and checks that Marshal reports exactly that error, so
// the allow-list holds no error a parsed value cannot produce.
package gsmmap

import (
	"encoding/hex"
	"errors"
	"fmt"
	"testing"

	identity "github.com/gomaja/go-3gpp-identity"
	gsm_map "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"

	"github.com/gomaja/go-asn1-gsmmap/address"
)

type semLenientCase struct {
	want  error
	parse func([]byte) (marshaler, error)
	// wire returns a valid wire message with the lenient value set.
	wire func(t *testing.T) semWire
}

// semMust returns v; a fixture that fails to build is a broken test.
func semMust[T any](v T, err error) T {
	if err != nil {
		panic("building the fixture: " + err.Error())
	}
	return v
}

func semLenientCases() []semLenientCase {
	pslWithClient := func(t *testing.T) *gsm_map.ProvideSubscriberLocationArg {
		a := semPSLArg()
		a.LcsClientID = &LCSClientID{
			LcsClientType: LCSClientTypeEmergencyServices,
			LcsClientName: &LCSClientName{DataCodingScheme: USSDDataCodingSchemeGSM7, NameString: HexBytes{0x41}, LcsFormatIndicator: new(LCSFormatIndicator)},
		}
		a.LcsPrivacyCheck = &LCSPrivacyCheck{CallSessionUnrelated: PrivacyCheckAllowedWithoutNotification}
		a.AreaEventInfo = &AreaEventInfo{
			AreaDefinition: AreaDefinition{AreaList: AreaList{{AreaType: AreaTypeCountryCode, AreaIdentification: AreaIdentification{0x21, 0xF3}}}},
			OccurrenceInfo: new(OccurrenceInfo),
		}
		a.ReportingPLMNList = &ReportingPLMNList{PlmnList: PLMNList{{PlmnId: HexBytes{0x21, 0xF3, 0x54}, RanTechnology: new(RANTechnology)}}}
		return semMust(convertProvideSubscriberLocationArgToWire(a))
	}
	cch := semCamelPhase
	camel := func(t *testing.T) *gsm_map.InsertSubscriberDataArg {
		return semMust(convertInsertSubscriberDataArgToWire(&InsertSubscriberDataArg{
			VlrCamelSubscriptionInfo: &VlrCamelSubscriptionInfo{
				OCSI: &OCSI{
					OBcsmCamelTDPDataList: []OBcsmCamelTDPData{{
						OBcsmTriggerDetectionPoint: OBcsmTriggerCollectedInfo, ServiceKey: 1,
						GsmSCFAddress: "31611111111", GsmSCFAddressNature: address.NatureInternational, GsmSCFAddressPlan: address.PlanISDN,
					}},
					CamelCapabilityHandling: &cch,
				},
				MoSmsCSI:                  &SMSCSI{SmsCAMELTDPDataList: []SMSCAMELTDPData{semSMSTDPData(SMSTriggerDetectionPointSmsCollectedInfo)}},
				TBcsmCamelTDPCriteriaList: []TBcsmCamelTDPCriteria{{TBcsmTriggerDetectionPoint: TBcsmTriggerTermAttemptAuthorized}},
			},
			SgsnCAMELSubscriptionInfo: &SGSNCAMELSubscriptionInfo{GprsCSI: &GPRSCSI{GprsCamelTDPDataList: GPRSCamelTDPDataList{{
				GprsTriggerDetectionPoint: GPRSTDPAttach, ServiceKey: 1, GsmSCFAddress: "31611111111",
			}}}},
		}))
	}
	// cancel sets CancellationType ct and, when tou is not nil, TypeOfUpdate.
	cancel := func(ct int64, tou *gsm_map.TypeOfUpdate) func(*testing.T) semWire {
		return func(*testing.T) semWire {
			c := gsm_map.CancellationType(ct)
			return &gsm_map.CancelLocationArg{Identity: gsm_map.NewIdentityImsi(semAddrIMSI), CancellationType: &c, TypeOfUpdate: tou}
		}
	}
	unknownUpdate := gsm_map.TypeOfUpdate(2)
	knownUpdate := gsm_map.TypeOfUpdateMmeChange
	pdp := func(t *testing.T) *gsm_map.InsertSubscriberDataArg {
		w := semMust(convertPDPContextToWire(&PDPContext{
			PdpContextId: 1, PdpType: HexBytes{0xf1, 0x21},
			QosSubscribed: HexBytes{0x09, 0x01, 0x02}, Apn: HexBytes{1, 'a'},
		}))
		return &gsm_map.InsertSubscriberDataArg{GprsSubscriptionData: &gsm_map.GPRSSubscriptionData{
			GprsDataList: &gsm_map.GPRSDataList{Values: []gsm_map.PDPContext{*w}},
		}}
	}
	cases := []semLenientCase{
		// TS 29.002 sender constraints. Build peer messages directly so
		// strict conversion cannot suppress the condition under test.
		{ErrMoFsmAddresses, asParser(withoutParseOptions(ParseMoFsm)), func(t *testing.T) semWire {
			w := semMust(convertMoFsmToArg(knownMoFsm(t)))
			w.SmRPDA = gsm_map.NewSMRPDAImsi(semAddrIMSI)
			return w
		}},
		{ErrMtFsmAddresses, asParser(withoutParseOptions(ParseMtFsm)), func(t *testing.T) semWire {
			w := semMust(convertMtFsmToArg(knownMtFsm(t)))
			w.SmRPOA = gsm_map.NewSMRPOAMsisdn([]byte{0x91, 0x21})
			return w
		}},
		{ErrSriSmInvalidSmRpSmea, asParser(withoutParseOptions(ParseSriSm)), func(*testing.T) semWire {
			w := semMust(convertSriSmToArg(&SriSm{MSISDN: "12", ServiceCentreAddress: "34"}))
			w.SmRPSMEA = &gsm_map.SMRPSMEA{3, 0x91, 0x21}
			return w
		}},
		{ErrCorrelationIDFields, asParser(withoutParseOptions(ParseSriSm)), func(*testing.T) semWire {
			w := semMust(convertSriSmToArg(&SriSm{MSISDN: "12", ServiceCentreAddress: "34"}))
			w.CorrelationID = &gsm_map.CorrelationID{SipUriA: new(gsm_map.SIPURI("sip:a@example.com")), SipUriB: gsm_map.SIPURI("sip:b@example.com")}
			return w
		}},
		{ErrMoFsmCorrelationOutcome, asParser(withoutParseOptions(ParseMoFsm)), func(t *testing.T) semWire {
			w := semMust(convertMoFsmToArg(correlatedMO(t, "204080")))
			w.SmDeliveryOutcome = nil
			return w
		}},
		{ErrMtFsmUnexpectedTPDUType, asParser(withoutParseOptions(ParseMtFsm)), func(t *testing.T) semWire {
			w := semMust(convertMtFsmToArg(knownMtFsm(t)))
			w.SmRPUI[0] |= 3
			return w
		}},
		{ErrMtFsmInvalidSmsGmscAddress, asParser(withoutParseOptions(ParseMtFsm)), func(t *testing.T) semWire {
			w := semMust(convertMtFsmToArg(knownMtFsm(t)))
			w.SmsGmscAddress = &gsm_map.ISDNAddressString{0x91, 0xba}
			return w
		}},
		{ErrAscConflictingInterfaces, asParser(ParseAlertServiceCentre), func(*testing.T) semWire {
			return &gsm_map.AlertServiceCentreArg{Msisdn: semTwoDigits, ServiceCentreAddress: semTwoDigits,
				MaximumUeAvailabilityTime: &gsm_map.Time{1, 2, 3, 4}, SmsGmscAlertEvent: new(SmsGmscAlertMsAvailableForMtSms)}
		}},
		{ErrMtFsmMissingSmsGmscAddress, asParser(withoutParseOptions(ParseMtFsm)), func(t *testing.T) semWire {
			w := semMust(convertMtFsmToArg(knownMtFsm(t)))
			w.MaximumRetransmissionTime = &gsm_map.Time{1, 2, 3, 4}
			return w
		}},
		{ErrSingleAttemptDeliveryOutcome, asParser(ParseReportSMDeliveryStatus), func(*testing.T) semWire {
			w := semMust(convertReportSMDeliveryStatusToArg(minimalReportSMDeliveryStatus()))
			w.SingleAttemptDelivery = &struct{}{}
			w.SmDeliveryOutcome = SmDeliverySuccessfulTransfer
			return w
		}},
		{identity.ErrEmpty, asParser(withoutParseOptions(ParseSriSm)), func(*testing.T) semWire {
			w := semMust(convertSriSmToArg(&SriSm{MSISDN: dummyMSISDN, IMSI: "204080", ServiceCentreAddress: "34"}))
			w.Imsi = nil
			return w
		}},
		{identity.ErrEmpty, asParser(ParseReportSMDeliveryStatus), func(*testing.T) semWire {
			r := minimalReportSMDeliveryStatus()
			r.MSISDN, r.IMSI = dummyMSISDN, "204080"
			w := semMust(convertReportSMDeliveryStatusToArg(r))
			w.Imsi = nil
			return w
		}},
		{ErrMSISDNInvalid, asParser(withoutParseOptions(ParseSriSm)), func(*testing.T) semWire {
			return &gsm_map.RoutingInfoForSMArg{Msisdn: []byte{0x91, 0xba}, ServiceCentreAddress: []byte{0x91, 0x21}}
		}},
		{ErrSaiAdditionalVectorsNode, asParser(ParseSendAuthenticationInfo), func(*testing.T) semWire {
			return &gsm_map.SendAuthenticationInfoArg{Imsi: semAddrIMSI, NumberOfRequestedVectors: 1, NumberOfRequestedAdditionalVectors: new(int64(1))}
		}},
		{ErrSaiMissingAdditionalVectors, asParser(ParseSendAuthenticationInfo), func(*testing.T) semWire {
			return &gsm_map.SendAuthenticationInfoArg{Imsi: semAddrIMSI, NumberOfRequestedVectors: 1, AdditionalVectorsAreForEPS: &struct{}{}}
		}},
		{ErrSaiBsfVectorCount, asParser(ParseSendAuthenticationInfo), func(*testing.T) semWire {
			return &gsm_map.SendAuthenticationInfoArg{Imsi: semAddrIMSI, NumberOfRequestedVectors: 2, RequestingNodeType: new(RequestingNodeBsf)}
		}},
		{ErrUSSDArgumentFields, asParser(ParseUSSDArg), func(*testing.T) semWire {
			return &gsm_map.USSDArg{UssdDataCodingScheme: []byte{15}, UssdString: []byte{1}, AlertingPattern: &gsm_map.AlertingPattern{0}, Msisdn: &gsm_map.ISDNAddressString{0x91, 0x21}}
		}},
		{ErrAreaIdentificationLength, asParser(ParseProvideSubscriberLocationArg), func(t *testing.T) semWire {
			w := pslWithClient(t)
			w.AreaEventInfo.AreaDefinition.AreaList.Values[0].AreaType = AreaTypeCellGlobalId
			return w
		}},
		{ErrAreaCountryCodeFiller, asParser(ParseProvideSubscriberLocationArg), func(t *testing.T) semWire {
			w := pslWithClient(t)
			w.AreaEventInfo.AreaDefinition.AreaList.Values[0].AreaIdentification[1] = 0x03
			return w
		}},
		{ErrLCSMissingAdditionalNumber, asParser(ParseSriLcsRes), func(*testing.T) semWire {
			r := minimalSriLcsRes()
			r.LcsLocationInfo.AdditionalNumber = &AdditionalNumber{SgsnNumber: "12"}
			r.LcsLocationInfo.AdditionalLCSCapabilitySets = &SupportedLCSCapabilitySets{LcsCapabilitySet1: true}
			w := semMust(convertSriLcsResToRes(r))
			w.LcsLocationInfo.AdditionalNumber = nil
			return w
		}},
		{ErrLCSMissingAdditionalNumber, asParser(ParseSriLcsRes), func(*testing.T) semWire {
			w := semMust(convertSriLcsResToRes(minimalSriLcsRes()))
			w.AdditionalVGmlcAddress = &gsm_map.GSNAddress{4, 192, 0, 2, 1}
			return w
		}},
		{ErrSAIPresentWithoutSAI, asParser(ParseSubscriberLocationReportArg), func(*testing.T) semWire {
			w := semMust(convertSubscriberLocationReportArgToWire(minimalSLRArg()))
			w.SaiPresent = &struct{}{}
			return w
		}},
		// TS 29.002 V19.1.0 §17.7.1: EPS excludes the outer age field.
		// Decode preserves both; only the sender enforces their exclusion.
		{ErrCSLocationInformationEPSConflictingFields, asParser(ParseAnyTimeInterrogationRes), func(*testing.T) semWire {
			return &gsm_map.AnyTimeInterrogationRes{SubscriberInfo: gsm_map.SubscriberInfo{
				LocationInformation: &gsm_map.LocationInformation{
					AgeOfLocationInformation: new(gsm_map.AgeOfLocationInformation(1)),
					LocationInformationEPS: &gsm_map.LocationInformationEPS{
						TrackingAreaIdentity: new(gsm_map.TAId{0x62, 0xf2, 0x20, 0x12, 0x34}),
					},
				},
			}}
		}},
		{ErrAlertingPatternReserved, asParser(ParseUSSDArg), func(t *testing.T) semWire {
			w := semMust(convertUSSDArgToWire(&USSDArg{DataCodingScheme: USSDDataCodingSchemeGSM7, USSDString: HexBytes{0x41}}))
			w.AlertingPattern = &gsm_map.AlertingPattern{0x03}
			return w
		}},
		{identity.ErrIMEISpareDigitNotZero, asParser(ParseAnyTimeInterrogationRes), func(t *testing.T) semWire {
			imei := semTBCD(t, "490154203237518")
			return &gsm_map.AnyTimeInterrogationRes{SubscriberInfo: gsm_map.SubscriberInfo{Imei: &imei}}
		}},
		{identity.ErrIMSILength, asParser(ParseSriSmRes), func(*testing.T) semWire {
			return &gsm_map.RoutingInfoForSMRes{Imsi: gsm_map.IMSI{0x00, 0x01, 0xf1}, LocationInfoWithLMSI: gsm_map.LocationInfoWithLMSI{NetworkNodeNumber: gsm_map.ISDNAddressString{0x91, 0x51, 0x55, 0, 0, 0, 0xf1}}}
		}},
		{ErrProtocolIDReserved, asParser(ParseSri), func(t *testing.T) semWire {
			w := semMust(convertSriToArg(&Sri{MSISDN: "31612345678", GmscOrGsmSCFAddress: "31600000001"}))
			w.NetworkSignalInfo = &gsm_map.ExternalSignalInfo{ProtocolId: gsm_map.ProtocolIdGsmBSSMAP, SignalInfo: gsm_map.SignalInfo{0x01}}
			return w
		}},
		{ErrUsedRATTypeInvalid, asParser(ParseAnyTimeInterrogationRes), func(*testing.T) semWire {
			r := gsm_map.UsedRATType(6)
			return &gsm_map.AnyTimeInterrogationRes{SubscriberInfo: gsm_map.SubscriberInfo{LastRATType: &r}}
		}},
		{ErrUESRVCCCapabilityInvalid, asParser(ParseUpdateGprsLocation), func(t *testing.T) semWire {
			w := semMust(convertUpdateGprsLocationToArg(&UpdateGprsLocation{IMSI: "001010123456789", SgsnNumber: "31612345678", SGSNAddress: "192.168.31.1"}))
			c := gsm_map.UESRVCCCapability(2)
			w.UeSrvccCapability = &c
			return w
		}},
		{ErrSMSRegisterRequestInvalid, asParser(ParseUpdateGprsLocation), func(t *testing.T) semWire {
			w := semMust(convertUpdateGprsLocationToArg(&UpdateGprsLocation{IMSI: "001010123456789", SgsnNumber: "31612345678", SGSNAddress: "192.168.31.1"}))
			r := gsm_map.SMSRegisterRequest(3)
			w.SmsRegisterRequest = &r
			return w
		}},
		{ErrSMDeliveryNotIntendedInvalid, asParser(withoutParseOptions(ParseSriSm)), func(t *testing.T) semWire {
			w := semMust(convertSriSmToArg(&SriSm{MSISDN: "31612345678", ServiceCentreAddress: "31611111111"}))
			n := gsm_map.SMDeliveryNotIntended(2)
			w.SmDeliveryNotIntended = &n
			return w
		}},
		{ErrCancelLocInvalidCancellationType, asParser(ParseCancelLocation), cancel(3, nil)},
		{ErrCancelLocInvalidTypeOfUpdate, asParser(ParseCancelLocation), cancel(0, &unknownUpdate)},
		{ErrCancelLocTypeOfUpdateNotApplicable, asParser(ParseCancelLocation), cancel(1, &knownUpdate)},
		{ErrCancelLocMtrfBothSet, asParser(ParseCancelLocation), func(t *testing.T) semWire {
			return &gsm_map.CancelLocationArg{
				Identity:                   gsm_map.NewIdentityImsi(semAddrIMSI),
				MtrfSupportedAndAuthorized: &struct{}{}, MtrfSupportedAndNotAuthorized: &struct{}{},
			}
		}},
		{ErrExtQoSHierarchyViolated, asParser(ParseInsertSubscriberDataArg), func(t *testing.T) semWire {
			w := pdp(t)
			w.GprsSubscriptionData.GprsDataList.Values[0].Ext2QoSSubscribed = new(gsm_map.Ext2QoSSubscribed{0x01})
			return w
		}},
		{ErrExtPDPAddressWithoutPDPAddress, asParser(ParseInsertSubscriberDataArg), func(t *testing.T) semWire {
			w := pdp(t)
			w.GprsSubscriptionData.GprsDataList.Values[0].ExtPdpAddress = new(gsm_map.PDPAddress{192, 0, 2, 1})
			return w
		}},
		{ErrCamelDuplicateTriggerDetectionPoint, asParser(ParseInsertSubscriberDataArg), func(t *testing.T) semWire {
			w := camel(t)
			l := w.VlrCamelSubscriptionInfo.OCSI.OBcsmCamelTDPDataList
			l.Values = append(l.Values, l.Values[0])
			return w
		}},
		{ErrCamelDCSICapabilityHandlingWithoutList, asParser(ParseInsertSubscriberDataArg), func(t *testing.T) semWire {
			w := camel(t)
			w.VlrCamelSubscriptionInfo.DCSI = &gsm_map.DCSI{CamelCapabilityHandling: new(gsm_map.CamelCapabilityHandling(cch))}
			return w
		}},
		{ErrCamelMissingDestinationNumberCriteria, asParser(ParseInsertSubscriberDataArg), func(t *testing.T) semWire {
			w := camel(t)
			w.VlrCamelSubscriptionInfo.OBcsmCamelTDPCriteriaList = &gsm_map.OBcsmCamelTDPCriteriaList{
				Values: []gsm_map.OBcsmCamelTDPCriteria{{
					OBcsmTriggerDetectionPoint: OBcsmTriggerCollectedInfo,
					DestinationNumberCriteria:  &gsm_map.DestinationNumberCriteria{MatchType: MatchTypeInhibiting},
				}},
			}
			return w
		}},
		{ErrGroupIdFillerRequired, asParser(ParseInsertSubscriberDataArg), func(t *testing.T) semWire {
			return &gsm_map.InsertSubscriberDataArg{VgcsSubscriptionData: &gsm_map.VGCSDataList{
				Values: []gsm_map.VoiceGroupCallData{{
					GroupId: gsm_map.GroupId{0x21, 0x43, 0x65}, LongGroupId: new(gsm_map.LongGroupId{0x21, 0x43, 0x65, 0x87}),
				}},
			}}
		}},
		{ErrCamelInvalidTTriggerPoint, asParser(ParseInsertSubscriberDataArg), func(t *testing.T) semWire {
			w := camel(t)
			w.VlrCamelSubscriptionInfo.TBCSMCAMELTDPCriteriaList.Values[0].TBCSMTriggerDetectionPoint = 15
			return w
		}},
		{ErrCamelInvalidDefaultCallHandling, asParser(ParseInsertSubscriberDataArg), func(t *testing.T) semWire {
			w := camel(t)
			w.VlrCamelSubscriptionInfo.OCSI.OBcsmCamelTDPDataList.Values[0].DefaultCallHandling = -1
			return w
		}},
		{ErrCamelInvalidDefaultSMSHandling, asParser(ParseInsertSubscriberDataArg), func(t *testing.T) semWire {
			w := camel(t)
			w.VlrCamelSubscriptionInfo.MoSmsCSI.SmsCAMELTDPDataList.Values[0].DefaultSMSHandling = -1
			return w
		}},
		{ErrDefaultGPRSHandlingInvalid, asParser(ParseInsertSubscriberDataArg), func(t *testing.T) semWire {
			w := camel(t)
			w.SgsnCAMELSubscriptionInfo.GprsCSI.GprsCamelTDPDataList.Values[0].DefaultSessionHandling = -1
			return w
		}},
		{ErrSaiInvalidRequestingNodeType, asParser(ParseSendAuthenticationInfo), func(*testing.T) semWire {
			r := gsm_map.RequestingNodeType(-1)
			return &gsm_map.SendAuthenticationInfoArg{Imsi: semAddrIMSI, NumberOfRequestedVectors: 1, RequestingNodeType: &r}
		}},
		{ErrRequestedDomainInvalid, asParser(ParseAnyTimeInterrogation), func(t *testing.T) semWire {
			w := semMust(convertATIToArg(&AnyTimeInterrogation{
				SubscriberIdentity: SubscriberIdentity{IMSI: "001010123456789"},
				RequestedInfo:      RequestedInfo{SubscriberState: true},
				GsmSCFAddress:      "31611111111",
			}))
			d := gsm_map.DomainType(-1)
			w.RequestedInfo.RequestedDomain = &d
			return w
		}},
		{ErrISTSupportIndicatorInvalid, asParser(ParseSri), func(t *testing.T) semWire {
			w := semMust(convertSriToArg(&Sri{MSISDN: "31612345678", GmscOrGsmSCFAddress: "31600000001"}))
			ist := gsm_map.ISTSupportIndicator(-1)
			w.IstSupportIndicator = &ist
			return w
		}},
		{ErrUnavailabilityCauseInvalid, asParser(ParseSriRes), func(*testing.T) semWire {
			uc := gsm_map.UnavailabilityCause(7)
			return &gsm_map.SendRoutingInfoRes{UnavailabilityCause: &uc}
		}},
		{ErrLCSClientInternalIDInvalid, asParser(ParseProvideSubscriberLocationArg), func(t *testing.T) semWire {
			w := pslWithClient(t)
			id := gsm_map.LCSClientInternalID(5)
			w.LcsClientID.LcsClientInternalID = &id
			return w
		}},
		{ErrHorizontalAccuracyReservedBit, asParser(ParseProvideSubscriberLocationArg), func(t *testing.T) semWire {
			w := pslWithClient(t)
			w.LcsQoS = &gsm_map.LCSQoS{HorizontalAccuracy: new(gsm_map.HorizontalAccuracy{0x80})}
			return w
		}},
		{ErrVerticalAccuracyReservedBit, asParser(ParseProvideSubscriberLocationArg), func(t *testing.T) semWire {
			w := pslWithClient(t)
			w.LcsQoS = &gsm_map.LCSQoS{VerticalAccuracy: new(gsm_map.VerticalAccuracy{0x80})}
			return w
		}},
		{ErrPeriodicLDRProductExceeded, asParser(ParseProvideSubscriberLocationArg), func(t *testing.T) semWire {
			w := pslWithClient(t)
			w.PeriodicLDRInfo = &gsm_map.PeriodicLDRInfo{ReportingAmount: 100, ReportingInterval: 86400}
			return w
		}},
		{ErrLCSClientTypeInvalid, asParser(ParseProvideSubscriberLocationArg), func(t *testing.T) semWire {
			w := pslWithClient(t)
			w.LcsClientID.LcsClientType = 4
			w.PrivacyOverride = &struct{}{}
			return w
		}},
		{ErrLCSFormatIndicatorInvalid, asParser(ParseProvideSubscriberLocationArg), func(t *testing.T) semWire {
			w := pslWithClient(t)
			f := gsm_map.LCSFormatIndicator(5)
			w.LcsClientID.LcsClientName.LcsFormatIndicator = &f
			return w
		}},
		{ErrAreaTypeInvalid, asParser(ParseProvideSubscriberLocationArg), func(t *testing.T) semWire {
			w := pslWithClient(t)
			w.AreaEventInfo.AreaDefinition.AreaList.Values[0].AreaType = 6
			return w
		}},
		{ErrOccurrenceInfoInvalid, asParser(ParseProvideSubscriberLocationArg), func(t *testing.T) semWire {
			w := pslWithClient(t)
			o := gsm_map.OccurrenceInfo(2)
			w.AreaEventInfo.OccurrenceInfo = &o
			return w
		}},
		{ErrRANTechnologyInvalid, asParser(ParseProvideSubscriberLocationArg), func(t *testing.T) semWire {
			w := pslWithClient(t)
			r := gsm_map.RANTechnology(2)
			w.ReportingPLMNList.PlmnList.Values[0].RanTechnology = &r
			return w
		}},
		{ErrAccuracyFulfilmentIndicatorInvalid, asParser(ParseProvideSubscriberLocationRes), func(t *testing.T) semWire {
			w := semMust(convertProvideSubscriberLocationResToWire(&ProvideSubscriberLocationRes{LocationEstimate: ExtGeographicalInformation{0, 0, 0, 0, 0, 0, 0}}))
			a := gsm_map.AccuracyFulfilmentIndicator(2)
			w.AccuracyFulfilmentIndicator = &a
			return w
		}},
	}
	cases = append(cases, hlrSemLenientCases()...)
	cases = append(cases, traceModeLenientCases()...)
	cases = append(cases, senderCommonLenientCases()...)
	cases = append(cases, ssSenderLenientCases()...)
	cases = append(cases, returnErrorSemLenientCases()...)
	cases = append(cases, senderMobilityLenientCases()...)
	return append(cases, senderLCSSemLenientCases()...)
}

func TestStrictEncodeErrorsAreReachable(t *testing.T) {
	cases := semLenientCases()
	covered := map[error]bool{}
	for _, c := range cases {
		t.Run(c.want.Error(), func(t *testing.T) {
			data, err := c.wire(t).MarshalBER()
			if err != nil {
				t.Fatalf("MarshalBER: %v", err)
			}
			v, err := c.parse(data)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			_, err = v.Marshal()
			if !errors.Is(err, c.want) {
				t.Fatalf("Marshal: err = %v, want %v", err, c.want)
			}
			if !isStrictEncodeError(v, err) {
				t.Errorf("isStrictEncodeError(%v) = false", err)
			}
		})
		covered[c.want] = true
	}
	for _, e := range strictEncodeErrors {
		if !covered[e] {
			t.Errorf("strictEncodeErrors holds %v, which no case reaches", e)
		}
	}
}

// Errors outside the allow-list are not accepted, even when they wrap a
// field name the list mentions.
func TestIsStrictEncodeErrorIsExact(t *testing.T) {
	for _, err := range []error{
		identity.ErrNotDigits,
		identity.ErrIMEILength,
		ErrAscMissingMSISDN,
		errors.New("cancelLocation: CancellationType must be one of updateProcedure(0)"),
	} {
		if isStrictEncodeError(nil, err) {
			t.Errorf("isStrictEncodeError(%v) = true", err)
		}
	}
}

type semFakeMsg struct{ err error }

func (m *semFakeMsg) Marshal() ([]byte, error) { return nil, m.err }

// The FuzzParse property fails a parsed value that does not marshal, unless
// Marshal reports an allow-listed error.
func TestCheckParseRoundTripMarshalErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		pass bool
	}{
		{identity.ErrIMSILength, true},
		{fmt.Errorf("IMSI: %w", identity.ErrIMSILength), true},
		{identity.ErrNotDigits, false},
		{identity.ErrEmpty, false},
		{fmt.Errorf("wrapped: %w", ErrAscMissingMSISDN), false},
		{ErrAlertingPatternReserved, true},
		{fmt.Errorf("CancellationType: %w", ErrCancelLocInvalidCancellationType), true},
	} {
		parse := func([]byte) (marshaler, error) { return &semFakeMsg{tc.err}, nil }
		err := checkParseRoundTrip("fake", parse, []byte{0x30, 0x00})
		if (err == nil) != tc.pass {
			t.Errorf("Marshal error %v: checkParseRoundTrip = %v, want pass %t", tc.err, err, tc.pass)
		}
	}
}

// 3GPP TS 29.002 V19.1.0 §17.7.3 SendRoutingInfoRes: "IMSI must be present
// if SendRoutingInfoRes is not segmented. If the TC-Result-NL segmentation
// option is taken the IMSI must be present in one segmented transmission of
// SendRoutingInfoRes." A segment without the IMSI marshals and parses.
func TestSriResWithoutIMSI(t *testing.T) {
	in := &SriRes{MSISDN: "31612345678"}
	data, err := in.Marshal()
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var w gsm_map.SendRoutingInfoRes
	if err := w.UnmarshalBER(data); err != nil {
		t.Fatalf("UnmarshalBER: %v", err)
	}
	if w.Imsi != nil {
		t.Errorf("wire imsi = %x, want absent", *w.Imsi)
	}
	got, err := ParseSriRes(data)
	if err != nil {
		t.Fatalf("ParseSriRes: %v", err)
	}
	wantEqual(t, "SriRes", in, got)

	// The FuzzParse seed that found it: a SendRoutingInfoRes holding no
	// field the package reads.
	seed, err := hex.DecodeString("a30804032143650a0103")
	if err != nil {
		t.Fatal(err)
	}
	if err := checkParseRoundTrip("SriRes", asParser(ParseSriRes), seed); err != nil {
		t.Error(err)
	}
}
