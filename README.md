# go-asn1-gsmmap

High-level Go library for GSM MAP (3GPP TS 29.002) — parse, build, and marshal MAP operations and [dialogue PDUs](#map-dialogue-pdu) using clean Go types. The [component codec](#application-context-versions) decodes and encodes the components of every MAP application context version, with GSM 09.02 Phase 1 and Phase 2 or TS 29.002 as the version selects.

Built on [go-asn1](https://github.com/gomaja/go-asn1)'s generated ASN.1 structs for correct BER encoding/decoding, with [go-sms](https://github.com/gomaja/go-sms) for SMS TPDU handling.

## Supported Operations

| Operation | OpCode | Request | Response |
|---|---|---|---|
| **SendRoutingInfoForSM** (SRI-SM) | 45 | `SriSm` | `SriSmRes` |
| **MT-ForwardSM** | 44 | `MtFsm` | `MtFsmRes` |
| **MO-ForwardSM** | 46 | `MoFsm` | `MoFsmRes` |
| **UpdateLocation** | 2 | `UpdateLocation` | `UpdateLocationRes` |
| **UpdateGprsLocation** | 23 | `UpdateGprsLocation` | `UpdateGprsLocationRes` |
| **AnyTimeInterrogation** (ATI) | 71 | `AnyTimeInterrogation` | `AnyTimeInterrogationRes` |
| **SendRoutingInfo** (SRI) | 22 | `Sri` | `SriRes` |
| **InformServiceCentre** (ISC) | 63 | `InformServiceCentre` | — |
| **AlertServiceCentre** (ASC) | 64 | `AlertServiceCentre` | — |
| **PurgeMS** | 67 | `PurgeMS` | `PurgeMSRes` |
| **SendAuthenticationInfo** (SAI) | 56 | `SendAuthenticationInfo` | `SendAuthenticationInfoRes` |
| **SendAuthenticationInfo** (SAI, MAP v2, GSM 09.02 V4.19.1) | 56 | `SendAuthenticationInfoV2` | `SendAuthenticationInfoV2Res` |
| **ProvideSubscriberInfo** (PSI) | 70 | `ProvideSubscriberInfo` | `ProvideSubscriberInfoRes` |
| **CancelLocation** | 3 | `CancelLocation` | `CancelLocationRes` |
| **InsertSubscriberData** (ISD) | 7 | `InsertSubscriberDataArg` | `InsertSubscriberDataRes` |
| **DeleteSubscriberData** | 8 | `DeleteSubscriberDataArg` | `DeleteSubscriberDataRes` |
| **Reset** | 37 | `ResetArg` | — |
| **CheckIMEI** | 43 | `CheckIMEIArg` | `CheckIMEIRes` |
| **ReadyForSM** | 66 | `ReadyForSMArg` | `ReadyForSMRes` |
| **ActivateTraceMode** | 50 | `ActivateTraceModeArg` | `ActivateTraceModeRes` |
| **DeactivateTraceMode** | 51 | `DeactivateTraceModeArg` | `DeactivateTraceModeRes` |
| **ProvideSubscriberLocation** (PSL) | 83 | `ProvideSubscriberLocationArg` | `ProvideSubscriberLocationRes` |
| **SendRoutingInfoForLCS** (SRI-LCS) | 85 | `SriLcs` | `SriLcsRes` |
| **SubscriberLocationReport** (SLR) | 86 | `SubscriberLocationReportArg` | `SubscriberLocationReportRes` |
| **ReportSMDeliveryStatus** | 47 | `ReportSMDeliveryStatus` | `ReportSMDeliveryStatusRes` |
| **processUnstructuredSS-Request** (USSD) | 59 | `USSDArg` | `USSDRes` |
| **unstructuredSS-Request** (USSD) | 60 | `USSDArg` | `USSDRes` |
| **unstructuredSS-Notify** (USSD) | 61 | `USSDArg` | — |

All 14 supported MAP ReturnError parameter types have `Marshal` methods and are decoded with `ParseReturnErrorParameter` (see [MAP errors](#map-errors)).

## Install

Depend on the main branch:

```bash
go get github.com/gomaja/go-asn1-gsmmap@main
```

The main branch is the only supported version. The API follows the current
3GPP specifications and the main branches of
[go-asn1](https://github.com/gomaja/go-asn1) and
[go-sms](https://github.com/gomaja/go-sms), and keeps no backward-compatible
aliases or wrappers: when something changes, there is one way to do it.

The module was tagged v1.0.0, v1.0.1 and v1.0.2 before it moved to the main
branch. Those tags and their GitHub releases are deleted, and v1.0.3 was
published only to retract all four (see the `retract` block in `go.mod`).
What that means for a consumer:

- proxy.golang.org and sum.golang.org keep v1.0.0–v1.0.3 permanently; a
  deleted tag cannot be removed from them. Because they are retracted, the go
  command does not offer them: `go get github.com/gomaja/go-asn1-gsmmap` with
  no version, `@latest` and `go list -m -u` resolve to the main branch.
- Without tags, a version of the main branch is a pseudo-version
  `v0.0.0-<UTC time>-<commit>`, which sorts below v1.0.x. `go get -u` never
  moves such a pseudo-version back to v1.0.x (the go command does not
  "upgrade" to a chronologically older version), but minimal version
  selection does compare by version: if any module in your build still
  requires v1.0.x, that retracted release wins over the main branch, and
  `go build` and `go mod tidy` say nothing about it. `go get` warns that the
  selected version is retracted, and `go list -m -u all` marks it
  `(retracted)`; update the module that requires it.
- A project that requires v1.0.x is warned that it is retracted. `go get -u`
  leaves it there, because the main branch's pseudo-versions sort below
  v1.0.x; it moves to the main branch with the command above. The v1.0.x API
  differs (see the migration notes below).

### Migrating from v1.0.x

**Dependencies and errors**

- `ParseSriSm`, `ParseMoFsm` and `ParseMtFsm` take an optional `...ParseOption` parameter. Calls without options remain strict. A function value of the former `func([]byte) (*T, error)` type needs a wrapper, for example `func(data []byte) (*gsmmap.SriSm, error) { return gsmmap.ParseSriSm(data) }`. See [Tolerant decoding](#tolerant-decoding).
- The main branch requires the current `go-asn1`, `go-sms`, `go-tbcd`, `go-gad` and `go-3gpp-identity` modules. The MAP codec uses `ber` from `github.com/gomaja/go-asn1/telecom/ss7/gsm_map/runtime/ber`. Codec-enforced ASN.1 sizes (including SEQUENCE OF elements and named BIT STRINGs), integer ranges, non-extensible ENUMERATED sets and 3GPP TS 29.002 V19.1.0 §17.1.1 protocol rules return `*ber.ValidationError`; inspect them with `errors.As`. Those found while decoding octets, by `Parse` or by `Marshal` in the opaque PDP-ContextInfo and PagingArea entries, are wrapped in `*ber.ElementError`, which locates the failing element; those found while encoding a typed value are not. These errors also wrap `ber.ErrInvalidValue`, so check `ValidationError` before using `errors.Is(err, ber.ErrInvalidValue)` to identify other invalid representations. A BIT STRING whose octet count disagrees with its bit length also wraps `ber.ErrInvalidValue`, and this representation error takes precedence over a SIZE violation. Only the unnamed BIT STRINGs, `CsgID`/`CsgIDBits` and `AdditionalInfo`/`AdditionalInfoBits`, can be built that way. The underlying codec's `ber.WithTolerance(&log)` records violations in a `ber.ViolationLog`; gsmmap entry points are strict by default. Every other ASN.1 decode failure in `Parse` is also wrapped in `*ber.ElementError` and matches one `ber` sentinel. It is `ber.ErrUnexpectedElement` for a well-formed element the MAP ASN.1 does not admit at its position (a wrong tag, or a missing, extra or misplaced component). It is also `ber.ErrUnexpectedElement` when an open value, such as a vendor extType, holds an EXTERNAL, EMBEDDED PDV or CHARACTER STRING whose explicit `[0]` (the EXTERNAL's `single-ASN1-type`, the others' `identification`) contains no value or more than one (ITU-T X.690 (02/2021) §8.14.3), or whose components are not those of its associated sequence type, once each and in order (X.680 (02/2021) §§36.5, 37.5, 44.5; X.690 §§8.17.1, 8.18.1, 8.24.1): an EXTERNAL's optional direct reference, indirect reference and descriptor followed by one encoding, an EMBEDDED PDV's or CHARACTER STRING's `identification` alternative `[0]` to `[5]` followed by one `data-value` or `string-value`, with no `data-value-descriptor`. An EXTERNAL without a direct or indirect reference (X.690 §8.18.4) and an identification alternative or arbitrary BIT STRING whose contents violate X.690, such as a non-minimal `presentation-context-id`, an empty OBJECT IDENTIFIER or BIT STRING or a NULL with contents, are refused with `ber.ErrInvalidValue`. The contents of universal restricted strings and times that the MAP ASN.1 leaves open, in a private extension's extType, an unknown extension addition or an opaque PDP-ContextInfo entry, are checked too: NumericString holds digits and space, PrintableString letters, digits, space and `'()+,-./:=?`, IA5String octets 00–7F without explicit escape sequences, VisibleString octets 20–7E, BMPString and UniversalString whole two- or four-octet Unicode scalar values, UTF8String well-formed shortest-form UTF-8, and UTCTime and GeneralizedTime a valid spelling and calendar date. BMPString, UniversalString and UTF8String also exclude the 66 noncharacters, U+FDD0–U+FDEF and the last two code points of each plane (X.680 (02/2021) §§2, 41.6, 41.15, 41.16; Unicode 3.2.0, UAX #27 D7b and C5). For GeneralizedTime with `Z` or a time difference, the codec accepts second 60, with or without a fraction, only at 23:59 UTC on the last day of a UTC month (ITU-T X.680 (02/2021) §46.3, ITU-R TF.460-6 Annex 1 §§2.1–2.2). It checks the UTC minute without consulting a leap-second schedule. Local GeneralizedTime without a zone admits second 60 at any minute. UTCTime seconds are limited to 00–59 (X.680 §47.3 b) 2)). BMPString and UniversalString refuse SI, SO, SS2 and SS3, the invoking, announcing, designating and identifying escape sequences, and the control sequence identifying a subset (IUCS); UTF8String refuses all escape sequences and code-extension shifts. LF, CR and TAB remain allowed in BMPString, UniversalString, UTF8String and IA5String (X.680 (02/2021) §41 Tables 8–10, §41.15, §§46.3, 47.3; X.690 (02/2021) §§8.23.3–8.23.10, 8.25). Without `WithTolerance`, a violation returns `ber.ErrInvalidValue` in a `*ber.ElementError` (see [Tolerant decoding](#tolerant-decoding) for what tolerance admits); for such a string where the MAP ASN.1 admits no element, it can be returned in place of `ber.ErrUnexpectedElement`. Otherwise it is the sentinel of the X.690 violation, such as `ber.ErrTruncated`, `ber.ErrInvalidLength`, `ber.ErrInvalidTag` or, for octets after the complete value, `ber.ErrExtraData`. Package semantic checks return named `Err*` sentinels (`errors.Is`).
- Removed constraint and bounds sentinels include `ErrSaiInvalidPLMNId`, `ErrIntervalTimeOutOfRange`, `ErrGPRSDataListSize`, and `ErrUtranBaroPressureMeasOutOfRange`. Sender rules retain dedicated sentinels for restrictions narrower than the ASN.1 constraints.
- Element-size sentinels from v1.0.2 replaced by `*ber.ValidationError`: `ErrCamelInvalidCauseValueOctetLength`, `ErrZoneCodeInvalidSize`, `ErrAPNInvalidSize`, `ErrResetIdInvalidSize`, `ErrIsdBearerServiceCodeSize`, `ErrIsdTeleserviceCodeSize`, `ErrIsdResSsListSize`, `ErrMMCodeInvalidSize`.
- Non-extensible ENUMERATED sentinels from v1.0.2 replaced by `*ber.ValidationError`: `ErrSriInvalidInterrogationType`, `ErrAscInvalidSmsGmscAlertEvent`, `ErrCamelInvalidCallTypeCriteria`, `ErrCamelInvalidMatchType`, `ErrIntraCUGOptionsInvalidValue`, `ErrCliRestrictionOptionInvalidValue`, `ErrOverrideCategoryInvalidValue`, `ErrSIPTOPermissionInvalid`, `ErrSIPTOLocalNetworkPermissionInvalid`, `ErrLIPAPermissionInvalid`, `ErrNIDDMechanismInvalid`, `ErrLSAOnlyAccessIndicatorInvalid`, `ErrPDNGWAllocationTypeInvalid`, `ErrPDNConnectionContinuityInvalid`, `ErrWLANOffloadabilityIndicationInvalid`, `ErrReportSMDeliveryStatusOutcomeInvalid`.
- `ErrCamelInvalidCamelCapabilityHandling` is `ErrCamelCapabilityHandlingOutOfRange`. Other removed `Err*` names for duplicated presence, identity, size, receiver, and digitless-address checks are replaced by the applicable current semantic sentinel or codec error; update `errors.Is` checks by condition.
- `ErrReportSMDeliveryStatusResStoredMSISDNEmpty` → `ErrReportSMDeliveryStatusResStoredMSISDNDecodedEmpty`; `ErrLCSClientIDDialedByMSEmpty` splits into `ErrLCSClientIDDialedByMSDecodedEmpty` on decode and `ErrLCSClientIDDialedByMSNaturePlanWithoutDigits` on encode.
- Error names follow current Go fields: `ErrUpdateLocationMissingMSCNumber` → `ErrUpdateLocationMissingMscNumber` and `ErrUpdateLocationMissingVLRNumber` → `ErrUpdateLocationMissingVlrNumber`.
- A digitless mandatory value returns the sentinel `Marshal` returns for the missing field: `ErrPSLArgMlcNumberDecodedEmpty` → `ErrPSLArgMlcNumberEmpty`, `ErrSriLcsMlcNumberDecodedEmpty` → `ErrSriLcsMlcNumberEmpty`, `ErrLCSLocationInfoNetworkNodeDecodedEmpty` → `ErrLCSLocationInfoNetworkNodeNumberEmpty`, `ErrReportSMDeliveryStatusMSISDNDecodedEmpty` → `ErrReportSMDeliveryStatusMSISDNEmpty` and `ErrReportSMDeliveryStatusSCADecodedEmpty` → `ErrReportSMDeliveryStatusServiceCentreAddressEmpty`. `ErrCSGIdInvalidSize` is replaced by the codec's `*ber.ValidationError` for SIZE (27), or an error wrapping `ber.ErrInvalidValue` for inconsistent bit length and octet count.
- `ErrSriMissingGmsc` → `ErrSriMissingGmscOrGsmSCFAddress`; SM-RP-DA/OA service-centre address sentinels add `DA`/`OA` to match their fields. `ErrLCSLocationInfoNetworkNodeEmpty` → `ErrLCSLocationInfoNetworkNodeNumberEmpty`, and `ErrReportSMDeliveryStatusSCAEmpty` → `ErrReportSMDeliveryStatusServiceCentreAddressEmpty`.
- CHOICE errors are named after their CHOICE type: `Err<Type>NoAlternative` and `Err<Type>MultipleAlternatives` from `Marshal`, `Err<Type>UnknownAlternative` from `Parse`. `ErrSriChoice*` becomes `ErrRoutingInfo*`, `ErrExtendedRoutingInfo*`, `ErrAdditionalNumber*`, `ErrExtBasicServiceCode*` or `ErrEpsInfo*` by type; `ErrMoFsmSmRp{Da,Oa}*` and `ErrMtFsmSmRp{Da,Oa}*` become `ErrSmRp{Da,Oa}*`; `ErrAtiPsSubscriberState*` becomes `ErrPsSubscriberState*`; `ErrCancelLocIdentityChoice{NoAlternative,Multiple}` becomes `ErrCancelLocationIdentity{NoAlternative,MultipleAlternatives}`; `ErrExtSSInfoChoice*`, `ErrSSSubscriptionOptionChoice*` and `ErrSaiAuthSetListChoice*` become `ErrExtSSInfo*`, `ErrSSSubscriptionOption*` and `ErrAuthenticationSetList*`; `ErrServingNodeAddress{NoAlt,MultipleAlts}` and `ErrSubscriberIdentity{NoAlt,MultipleAlts,UnknownChoice}` take the full suffixes; `ErrPSLResCellIdOrSaiInvalidChoice` becomes `ErrCellGlobalIdOrServiceAreaIdOrLAIUnknownAlternative`, and `ErrPSLResCellGlobalIdAndLAIMutex` and `ErrSLRArgCellGlobalIdAndLAIMutex` become `ErrCellGlobalIdOrServiceAreaIdOrLAIMultipleAlternatives`, which CS and GPRS location information now also return.
- `ErrExtNoRepCondTimeOutOfRange` becomes `ErrNoReplyConditionTimeOutOfRange` for the sender range 5 to 30, and `ErrGMLCAddressEmpty` becomes `ErrGMLCListEntryEmpty`.

**Identities and addresses**

- Marshal rejects reserved address natures `0x50`/`0x70` with `ErrAddressNatureInvalid` and accepts only numbering plans `0`, `1`, `3`, `4`, `6`, `8`, `9`, returning `ErrAddressPlanInvalid` for other values (TS 29.002 §17.7.8). Parse preserves received nature and plan values.
- Marshal rejects non-ASCII Diameter names and realms with `ErrDiameterIdentityNotASCII` (RFC 6733 §4.3.1). This checks the encoding; callers still supply valid FQDNs, realms, and unique node identities. Parse preserves the received octets.
- Marshal rejects nondecimal MCC/MNC digits in PLMN identifiers, location-identifier prefixes, and LCS areas with `identity.ErrPLMNIdentityDigits` from [go-3gpp-identity](https://github.com/gomaja/go-3gpp-identity); only the third MNC digit may be `0xf`. Two-octet country areas check the three MCC digits; longer areas also check the included MNC (TS 29.002 §§17.7.8, 17.7.13). Parse preserves the received octets.
- `InsertSubscriberDataArg.IMSI` and `SriSmCorrelationID.HlrID` change from `HexBytes` to decimal digit strings. IMSI, IMEI, IMEISV, and HLR-Id follow TS 23.003 digit counts; `GroupId` and `LongGroupId` use TBCD digit strings. Parse accepts any 15th IMEI digit, while Marshal requires the spare digit 0. Parse also accepts an IMSI or HLR-Id of five digits, an MCC and a two-digit MNC, which HLRs return for an SRI-SM with only MCC+MNC requested, while Marshal requires 6 to 15 digits.
- go-3gpp-identity checks identities, and its sentinels report the failures: `identity.ErrIMSILength`, `identity.ErrIMEILength`, `identity.ErrIMEISVLength`, `identity.ErrEmpty`, `identity.ErrNotDigits`, and on Marshal `identity.ErrIMEISpareDigitNotZero`. They replace `ErrIMSIInvalidLength`, `ErrIMEIInvalidLength`, `ErrIMEISVInvalidLength`, `ErrIdentityEmpty`, `ErrIdentityNotDigits` and `ErrIMEISpareDigitNotZero`; an IMEI field holds 15 digits, or 16 with the SVN, and `identity.ErrIMEILength` reports any other count. The per-message identity sentinels (`ErrIsdIMSIInvalidSize`, `ErrPSLArgIMSI*`, `ErrPSLArgIMEI*`, `ErrSLRArgIMSI*`, `ErrSLRArgIMEI*`, `ErrReportSMDeliveryStatusIMSI*`, `ErrSubscriberIdentityIMSIDecodedEmpty`) are replaced by these. A missing or digitless IMSI returns `identity.ErrEmpty` on both `Marshal` and `Parse`; `ErrSaiMissingIMSI`, `ErrPurgeMSMissingIMSI`, `ErrUpdateLocationMissingIMSI`, `ErrPsiMissingIMSI`, and `ErrCancelLocIdentityMissingIMSI` are gone.
- `ForwardingData.LongForwardedToNumber` changes from `HexBytes` to digits plus `LongForwardedToNumberNature/Plan`; `ExtForwFeature.ForwardedToNature/Plan` become `ForwardedToNumberNature/Plan`, and its long FTN has separate nature/plan fields.
- Address nature and plan zero mean unknown. Set them explicitly for outgoing messages; parsing can normalize a trailing all-filler octet away and set the address extension bit to 1 when remarshal occurs.
- A present optional wire address that decodes to no digits fails with an `Err*DecodedEmpty` sentinel. Mandatory digitless addresses return the corresponding missing-field or identity sentinel.

**Receiver and sender rules**

- `DeleteSubscriberDataArg.Marshal` rejects compound basic service groups, reserved bearer/teleservice octets 2..5, reserved SS codes (§§17.7.5, 17.7.9, 17.7.10), an empty `SpecificCSIWithdraw` (`ErrSpecificCSIWithdrawEmpty`, §8.8.2.3), and its T-CSI bit (`ErrSpecificCSIWithdrawTCSINotApplicable`, §17.7.1). Parse keeps unsupported basic service and SS codes for the caller to handle, keeps the T-CSI bit, and ignores SpecificCSI bits 11..31 (§17.7.1). `DeleteSubscriberDataRes.Marshal` permits only Network Node Area Restricted and Regional Subscription Not Supported (`ErrDeleteSubscriberDataResRegionalSubscriptionResponseInvalid`, §8.8.2.3); Parse keeps the other ASN.1 values. Zone Code binary coding is not checked; the codec enforces SIZE 2. Node roles, CSS applicability, peer support, and the recommendation against sending both CAMEL withdrawal parameters are caller responsibilities.
- `ResetArg.Marshal` rejects `HLRList` with a CSS number (`ErrResetArgHLRListWithCSSNumber`) or with `ResetIdList` (`ErrResetArgHLRListWithResetIdList`), simultaneous insertion and deletion (`ErrResetArgSubscriptionDataConflict`), and either update without `ResetIdList` (`ErrResetArgSubscriptionDataWithoutResetIdList`, `ErrResetArgSubscriptionDataDeletionWithoutResetIdList`). Parse retains all these combinations (TS 29.002 V19.1.0 §8.10.1.3). `SendingNodeNumber` selects exactly one HLR or CSS address; Parse rejects a selected address without digits with its `ErrSendingNodeNumber*DecodedEmpty` sentinel. `HLRList` uses IMSI digit validation because HLR-Id is IMSI (§17.7.8). The caller checks Reset-ID support by both peers.
- `CheckIMEIArg.Marshal` requires Equipment Status or BMUEF or both (`ErrCheckIMEIArgNoEquipmentInfoRequested`) and a 16-digit IMEISV when BMUEF is requested (`ErrCheckIMEIArgBMUEFRequiresIMEISV`); Parse retains those sender-invalid requests (§8.7.1.3) and discards unknown requested information bits (§17.7.1). On successful outcome, the caller includes each requested result parameter. `UESBIIu` preserves each unnamed BIT STRING's bit count and clears padding on send; the codec checks SIZE 1..128 and the non-extensible EquipmentStatus set.
- `ReadyForSMArg` carries both independent NULL indicators and the optional four-octet `MaximumUEAvailabilityTime`. The caller sets the indicators only for a GPRS or IP-SM-GW alert, respectively (§17.7.6), and chooses the reachability timestamp (§§7.6.8.25, 12.4.3). The codec checks Time SIZE 4 and the non-extensible AlertReason set. DeleteSubscriberData and ReadyForSM results are optional; Reset has no result parameter.
- `ActivateTraceModeArg` and `DeactivateTraceModeArg` carry optional IMSI, trace references and the activation parameters of TS 29.002 V19.1.0 §17.7.2. `ParseActivateTraceModeArg` maps non-RNC `medium` depths to `minimum`, including the extension enumeration. It keeps undefined enumeration values and inconsistent base/extension pairs; Marshal rejects them with `ErrTraceDepthInvalid`, `ErrTraceDepthExtensionInvalid` and `ErrTraceDepthExtensionMismatch`. Marshal also refuses non-RNC medium depths (`ErrTraceDepthMediumNonRNC`, `ErrTraceDepthExtensionMediumNonRNC`). `TraceDepthList` keeps both depths so the caller can ignore the base when it supports the extension, as §17.7.2 requires.
- Trace NE, interface and event lists expose only the named bool flags: Parse discards every other bit (§17.7.2). `MDTConfiguration` and `AreaScope` expose all MDT parameters; nil lists and scalar pointers and empty octets are absent, while an empty non-nil list reaches the codec's SIZE check. Their identities use `HexBytes` and the same sender-only PLMN digit check as other fields of those ASN.1 types (§17.7.8). A present OMCID without digits fails Parse with `ErrActivateTraceModeArgOMCIDDecodedEmpty`; address and GSN helpers apply their existing rules.
- The caller supplies mandatory IMSI in a stand-alone trace operation (§§9.1.1.3,9.1.2.3), supplies the listed UMTS activation parameters and trace support indicator (§9.1.1.3), and applies the UMTS-only trace type rule (§7.6.10.3). TS 52.008 TraceType coding and TS 32.422 trace/MDT coding and conditional presence stay with the caller. Both trace results are optional (§17.6.2); an omitted parameter has nothing to parse.

- `UpdateGprsLocation.Marshal` rejects SGSN LCS capability set1 (`ErrSGSNCapabilityLCSSet1NotAllowed`), PDN-GW updates lacking an identity or lacking both APN and ContextID (`ErrPdnGwUpdateMissingIdentity`, `ErrPdnGwUpdateMissingAPNOrContextID`). Parse retains SGSN set1 and identity-only updates; its existing PDN identity and ISR receiver rules still apply.
- `InsertSubscriberDataArg.Marshal` requires PDN types 01..04 (`ErrPDNTypeInvalid`). Typed and opaque PDP contexts require base types F001/F002/F121/F157, extended type F18D and paired addresses of different IPv4/IPv6 families (`ErrPDPTypeInvalid`, `ErrExtPDPTypeInvalid`, `ErrPDPAddressFamilyCombinationInvalid`). Typed and opaque PDP contexts share the QoS predecessor and base address rules (`ErrExtQoSHierarchyViolated`, `ErrExtPDPAddressWithoutPDPAddress`); Parse preserves received values.
- `ProvideSubscriberInfoRes.Marshal` rejects IMS voice-over-PS `unknown` (`ErrPSIResImsVoiceOverPSSessionsIndicationUnknown`). Number portability values 4/5 may be sent only by ATI responses; PSI responses and top-level or nested SRI results return `ErrNumberPortabilityStatusATIOnly`. Parse retains those received values.
- ATI and PSI request encoders enforce `RequestedInfo` dependencies: CurrentLocation and LocationInformationEPSSupported require LocationInformation; RequestedNodes is forbidden with explicit cs-Domain; ServingNodeIndication requires LocationInformation and excludes CurrentLocation. Violations return `ErrRequestedInfoCurrentLocationWithoutLocationInformation`, `ErrRequestedInfoEPSSupportedWithoutLocationInformation`, `ErrRequestedInfoRequestedNodesInCSDomain`, `ErrRequestedInfoServingNodeWithoutLocationInformation` or `ErrRequestedInfoServingNodeWithCurrentLocation`; Parse retains received combinations.
- All subscriber location encoders require the Q.763 uncertainty-circle geodetic shape (`ErrGeodeticInformationShapeInvalid`). MNP routing-number TBCD permits filler only in the final high nibble (`ErrRouteingNumberTBCDInvalid`). Parse retains received octets. PSI and SRI call-priority encoders reject spare priorities 7..15 with `ErrEMLPPPriorityOutOfRange`; out-of-ASN priority ranges return the codec constraint error, including in EMLPPInfo.
- `CSLocationInformation.LocationInformationEPS` carries the `locationInformationEPS [10]` of LocationInformation (3GPP TS 29.002 V19.1.0 §17.7.1). `Marshal` rejects it beside `CellGlobalId`, `LAI`, `AgeOfLocationInformation`, `GeographicalInformation`, `GeodeticInformation` or `CurrentLocationRetrieved` (`ErrCSLocationInformationEPSConflictingFields`), and the caller omits it when `locationInformationEPS-Supported` was not requested. Parse keeps what it receives.
- `SriSmRes.Marshal` permits at most one of its four network node indicators (`ErrSriSmResNodeIndicatorsMutuallyExclusive`) and requires `AdditionalNumber` and `ThirdNumber` to carry different CHOICE types (`ErrSriSmResAdditionalNumbersSameType`). Parse preserves received overlaps.
- `ReportSMDeliveryStatus.Marshal` rejects indicator/outcome/diagnostic conflicts with `ErrReportSMDeliveryStatusConflictingOutcomeFields`. `InformServiceCentre.Marshal` requires a primary diagnostic when its additional diagnostic is present (`ErrIscAdditionalDiagnosticWithoutPrimary`); Parse keeps those received fields.
- `ReportSMDeliveryStatus.FailedSMServingNodes` and `ReportSMDeliveryStatusRes.RegisteredSMServingNodes` carry the `failedSMServingNodes [18]` and `registeredSMServingNodes [0]` SMServingNodeAddressList of 3GPP TS 29.002 V19.1.0 §17.7.6 as `[]SMServingNodeAddress`; nil is absent, and the codec enforces SIZE (1..5) on Marshal and Parse. Each entry sets exactly one of `NetworkNodeNumber` (ISDN-AddressString digits, with `NetworkNodeNumberNature` and `NetworkNodeNumberPlan`) or `DiameterAddress`: Marshal returns `ErrSMServingNodeAddressNoAlternative` or `ErrSMServingNodeAddressMultipleAlternatives` otherwise and applies the address nature/plan and Diameter ASCII sender rules to each entry. Parse keeps the received entries, rejecting only a networkNode-Number without digits (`ErrSMServingNodeAddressNetworkNodeNumberDecodedEmpty`) or with malformed TBCD, as for every other address, and an unknown alternative (`ErrSMServingNodeAddressUnknownAlternative`). When to send each list depends on the delivery attempt and the request (§12.3.3), so that is the caller's to decide.
- `ProvideSubscriberLocationArg.Marshal` and `SubscriberLocationReportArg.Marshal` require IMSI or MSISDN (`ErrLCSSubscriberIdentityMissing`), the applicable deferred reference (`ErrLCSDeferredReferenceNumberMissing`), and LCSClientName DCS `0x0f` (`ErrLCSClientNameDataCodingSchemeInvalid`). RequestorID and Codeword retain their own DCS definitions; Parse preserves received sender violations.
- `LCSLocationInfo` rejects its GPRS indicator with dummy node `0` on Marshal (`ErrLCSLocationInfoGPRSIndicatorWithDummyNode`). A deferred SLR response requires `DeferredmtLrData`, other SLR events exclude it (`ErrSLRArgDeferredmtLrDataPresence`), and its nested location requires termination cause `mt-lrRestart` (`ErrDeferredmtLrDataLocationInfoRequiresRestart`). `SubscriberLocationReportRes.Marshal` rejects both routing identifiers (`ErrSLRResRoutingIdentifiersMutuallyExclusive`); Parse retains its return-error handling.
- PSL results and SLR arguments reject on Marshal a location estimate or velocity that is not coded as TS 23.032 specifies, a set spare bit included, which [go-gad](https://github.com/gomaja/go-gad) checks, and a shape Ext does not carry (`ErrExtGeographicalInformationInvalid`, `ErrAddGeographicalInformationInvalid`, `ErrVelocityEstimateInvalid`, each wrapping go-gad's error). `ErrVelocityEstimateInvalid` replaces `ErrVelocityEstimateTypeInvalid` and `ErrVelocityEstimateLengthInvalid`. Parse keeps a velocity whose length or coding does not match its type, since §17.7.13 makes only an unlisted type invalid data. Geography supports all current TS 23.032 shapes in Add, including high accuracy scalable forms; Ext supports its five MAP shapes. ASN.1 SIZE remains enforced by the codec, and Parse keeps its existing discard and invalid-data rules.
- Decoders apply TS 29.002 receiver rules after strict BER validation. BER syntax errors and ASN.1 constraint violations fail before ignore or discard rules; semantic checks apply to effective values. Encoders accept only sender values. For example, CAMEL capability handling above 4 decodes as 4, while NoReplyConditionTime encodes only 5 through 30.
- `ODBGeneralData.UnknownBits` and `ODBHPLMNData.UnknownBits` keep unnamed set bits, 29..31 and 4..31, through Parse and Marshal. TS 29.002 V19.1.0 §17.7.1 treats them like unsupported ODB. Under §8.8.1.3 a VLR, SGSN or IWF returns the General Data it does not support in `InsertSubscriberDataRes.OdbGeneralData`, and the caller decides what to return; the result has no HPLMN parameter. Both structs now hold a slice, so `==` no longer compiles on them and a positional literal needs the new field.
- `Marshal` rejects reserved SS-Code assignments outside the ISD result echo lists (`ErrSSCodeReserved`) and SRI ccbs-A/ccbs-B (`ErrSSCodeOperationInvalid`). Forwarding options (`ErrExtForwOptionsUnusedBits`), InterCUG restrictions (`ErrInterCUGRestrictionsUnusedBits`), ISDN subaddress headers (`ErrISDNSubaddressHeaderInvalid`), and Ext-SS-Status (`ErrExtSSStatusUnusedBits`) enforce their sender bit assignments; Ext-SS-Status and Ext-ForwOptions send one octet only (`ErrExtSSStatusReservedOctets`, `ErrExtForwOptionsReservedOctets`). Received reserved bits remain available where the receiver rules retain them.
- ISD LCS privacy fields must match their SS-Code: notification and external clients use call-session codes, PLMN clients use `0xb4`, and service types use `0xb5`. Extended external clients require more than five clients in total. The new `ErrLCSPrivacy*` sentinels identify violations; callers ensure the required peer release and SCCP support. LCS service type 8 returns `ErrLCSServiceTypeIDReserved`, and SRI alerting patterns now share `ErrAlertingPatternReserved`.
- Extended bearer and teleservice codes send one octet; later octets return `ErrExtBearerServiceCodeReservedOctets` or `ErrExtTeleserviceCodeReservedOctets`. ISD arguments, DeleteSubscriberData and SRI reject compound service groups with `ErrCompoundBearerServiceCodeNotAllowed` or `ErrCompoundTeleserviceCodeNotAllowed`. Bearer codes with bit 8 set require the PLMN-specific `0xd0..0xdf` family (`ErrBearerServiceCodeUnusedBit`). ISD result lists echo unsupported SS, bearer and teleservice codes with only ASN.1 SIZE checks (TS 29.002 §8.8.1.3).
- `MTSMSTPDUTypeSmsSUBMITREPORT` is removed: CAMEL phase 4 permits only `sms-DELIVER` and `sms-STATUS-REPORT` in MT-SMS TPDU criteria; the sender rejects that value and the receiver ignores the entire TPDU-TypeCriterion containing it.
- `MtFsm` and `MoFsm` expose SM-RP-DA and SM-RP-OA through `SmRpDa` and `SmRpOa` CHOICE fields. Their former shorthand identity and service-centre fields, including nature/plan fields, are removed. `ErrMtFsmMissingIMSI` is gone: an `SmRpDa` with no alternative set returns `ErrSmRpDaNoAlternative`.
- CSI types (`OCSI`, `TCSI`, `DCSI`, `SSCSI`, `MCSI`, `SMSCSI`, `GPRSCSI`, `MGCSI`) omit `NotificationToCSE` and `CsiActive`; Parse drops those wire fields. Segmented CSI and SRI presence rules that depend on other segments remain the caller's responsibility, so `ErrCamelSMSCSIMissingTDPData`, `ErrCamelSMSCSIMissingCapabilityHandling` and `ErrGPRSCSIRequiresTDPListAndPhase` are removed.
- `RoamingNotAllowedParam` returns both causes as received. An application acting as MSC/VLR or SGSN must ignore `RoamingNotAllowedCause` when `AdditionalRoamingNotAllowedCause` is present (3GPP TS 29.002 V19.1.0 §17.7.7); other receivers keep both. `LCSQoS.LcsQosClass` decodes unrecognized values as `LCSQoSClassBestEffort`.
- ReturnError parameter types encode with their `Marshal` methods; a nil receiver returns `ErrReturnErrorParameterNil`. CallBarredParam and SystemFailureParam require exactly one CHOICE alternative (`Err*NoAlternative`, `Err*MultipleAlternatives`). Marshal rejects conflicting call-barred NULL indicators (`ErrExtensibleCallBarredParamMutuallyExclusiveIndicators`); Parse keeps both (TS 29.002 §17.7.7).
- ReturnError Marshal rejects undefined extensible enum values with `ErrUnknownSubscriberDiagnosticInvalid`, `ErrAdditionalNetworkResourceInvalid`, `ErrFailureCauseParamInvalid`, `ErrAbsentSubscriberReasonInvalid`, or `ErrAdditionalRoamingNotAllowedCauseInvalid`. Parse discards the first four and retains the additional roaming cause (TS 29.002 §§17.7.7–17.7.8). SMS diagnostics remain INTEGER (0..255), checked by the codec. IMSI and UserIdentifierAlert use the same identity checks as other IMSI fields; retransmission time uses the codec's SIZE (4).
- `ParseReturnErrorParameter(MapErrorCode, []byte)` replaces the per-error `Parse*Param` functions, and `MapErrorCode(code).String()` replaces `GetErrorString(code)`.
- `ParseReturnErrorParameter(MapErrorRoamingNotAllowed, nil)` or an empty parameter returns `ErrRoamingNotAllowedParameterMissing`; the caller constructs the TCAP mistyped-parameter reject required by TS 29.002 §17.1.2.
- Parse preserves both CancelLocation MTRF flags, TypeOfUpdate with any CancellationType, independent PDP QoS/address extensions, repeated CAMEL TDP entries, D-CSI capability without a list, DestinationNumberCriteria without either list, both short and long group IDs, QoS accuracy high bits, and periodic reporting operands whose product exceeds the sender cap. Marshal keeps its sender restrictions.
- Parse ignores EPS info whose PDN-GW update lacks an identity, clears unknown ISR bits, retains only the first received forwarding-options and Ext-SS-Status octet, masks InterCUGRestrictions to its low two bits, and maps call priorities 7..15 to 4. Opaque PDP contexts keep their private extensions: only the caller knows which it supports (§17.7.11). A PSL request whose only area event is beingInsideArea gets AreaEventInfo.OccurrenceInfo oneTimeEvent, as §17.7.13 treats that event.
- Location estimates follow TS 29.002 §17.7.13 in PSL results and SLR arguments: a valid LocationEstimate discards AddLocationEstimate; a one-octet LocationEstimate is discarded beside AddLocationEstimate and is invalid data without one; a PSL result with DeferredmtLrResponseIndicator ignores its LocationEstimate. Invalid data, including an estimate go-gad does not decode (any set spare bit, the type of shape octet's included) or a velocity type outside 0..3, returns `ErrExtGeographicalInformationInvalidData`, `ErrAddGeographicalInformationInvalidData` or `ErrVelocityEstimateInvalidData`. Marshal sends the PSL LocationEstimate beside DeferredmtLrResponseIndicator as given, or as one zero octet when empty, since the receiver ignores it. Otherwise it sends an empty LocationEstimate beside AddLocationEstimate as one octet holding AddLocationEstimate's type of shape (TS 29.002 §7.6.11.11, §13A.2.3, §13A.3.3), and rejects a one-octet LocationEstimate without AddLocationEstimate (`ErrLocationEstimateOneOctetWithoutAdd`) or of another type of shape (`ErrLocationEstimateShapeMismatch`). SLR responses containing both NA-ESRK and NA-ESRD return `ErrSLRResRoutingIdentifiersReturnError`; the caller treats the response as unsuccessful.
- `GeographicalInformation` in `CSLocationInformation`, `EPSLocationInformation`, `GPRSLocationInformation` and `LocationInformation5GS` changes from `*GeographicalInfo` to `HexBytes`, its eight octets, like `GeodeticInformation` beside it; `gad.Decode` from go-gad decodes them. `GeographicalInfo`, `DecodeGeographicalInfo`, `ShapeType` with its `Shape*` constants, and the `ErrGeo*` sentinels other than `ErrGeodeticInformationShapeInvalid` and `ErrGeographicalInformationInvalid` are removed. Parse keeps the received octets. Marshal sends only an ellipsoid point with uncertainty circle coded as TS 23.032 §7.3.2 specifies (TS 29.002 §17.7.1), and returns `ErrGeographicalInformationInvalid` otherwise.

**Renamed or retyped fields**

- `RoamingNotAllowedParam.RoamingNotAllowedCause` changes from `*gsm_map.RoamingNotAllowedCause` to `RoamingNotAllowedCause`, an alias of `gsm_map.RoamingNotAllowedCause`. The base cause is mandatory and retained alongside the optional additional cause.
- `SubscriberStateInfo.NotReachableReason` changes from `*int` to `*NotReachableReason`, an alias of `gsm_map.NotReachableReason`.
- `PsSubscriberState.NetDetNotReachable` changes from `*int` to `*NotReachableReason`; this also applies when used as `SubscriberInfo.EpsSubscriberState`.
- `SubscriberInfo.DaylightSavingTime` changes from `*int` to `*DaylightSavingTime`, an alias of `gsm_map.DaylightSavingTime`, with `DaylightSavingTimeNoAdjustment`, `DaylightSavingTimePlusOneHourAdjustment`, and `DaylightSavingTimePlusTwoHoursAdjustment` constants.
- `VlrCapability.IstSupportIndicator` changes from `*int` to `*ISTSupportIndicator`, an alias of `gsm_map.ISTSupportIndicator`, with `ISTSupportIndicatorBasicISTSupported` and `ISTSupportIndicatorIstCommandSupported` constants.
- `Sri.IstSupportIndicator` changes from `*int` to `*ISTSupportIndicator`.
- `ExternalSignalInfo.ProtocolID` changes from `int` to `ProtocolID`, an alias of `gsm_map.ProtocolId`, with `ProtocolIDGsm0408`, `ProtocolIDGsm0806`, `ProtocolIDGsmBSSMAP`, and `ProtocolIDEts3001021` constants. The reserved `gsm-BSSMAP` sender rule still applies.
- `ExtExternalSignalInfo.ExtProtocolID` changes from `int` to `ExtProtocolID`, an alias of `gsm_map.ExtProtocolId`, with the `ExtProtocolIDEts300356` constant.
- `ZoneCode` changes from a defined type to an alias of `HexBytes`, so `InsertSubscriberDataArg.RegionalSubscriptionData` now carries hex in JSON, like every other byte field, where it carried base64. Re-encode stored JSON: base64 text fails to decode, or decodes to other octets if it also reads as hex.
- `CSGSubscriptionData.CsgId/CsgIdBitLength` → `CsgID/CsgIDBits`; set `CsgIDBits` to 27, the CSG-Id SIZE (27), since zero is rejected. `VoiceGroupCallData.AdditionalInfo` gains `AdditionalInfoBits` and keeps values that are not byte-aligned. `SGSNCapability.SupportedFeatures/ExtSupportedFeatures` become pointers to named feature structs; `ExtSupportedFeatures` gains `UnknownBits`, making it non-comparable. The `SupportedFeatures.BitLength` and `ExtSupportedFeatures.BitLength` fields are removed. go-asn1 chooses the shortest encoded length that carries the set bits and satisfies SIZE (ITU-T X.680 (02/2021) §22.7). `SupportedFeaturesBits` and `ExtSupportedFeaturesBits` are removed.
- `EpsInfo.IsrInformation` changes from `HexBytes` to `*IsrInformation`, with `UpdateLocation`, `CancelSGSN` and `InitialAttachIndicator` booleans. `IsrInformationBits` and `ErrISRInformationUnknownBits` are removed. Set exactly one of `PdnGwUpdate` and `IsrInformation`; a non-nil, all-false ISR value selects that alternative. Parse discards unknown ISR assignments (TS 29.002 V19.1.0 §17.7.1).
- `ExtAccessRestrictionData.BitLength` is removed; `UnknownBits` preserves unnamed set bits 2..31. go-asn1 chooses the shortest encoded length SIZE permits (ITU-T X.680 (02/2021) §22.7). It is no longer comparable; use keyed struct literals. `UnknownBits` uses MSB-first positions with bits 0..1 ignored, following `ExtSupportedFeatures.UnknownBits`.
- `ProvideSubscriberLocationRes.AgeOfLocationEstimate` and `SubscriberLocationReportArg.AgeOfLocationEstimate` change from `*int64` to `*int`; so does `InsertSubscriberDataArg.IstAlertTimer`. `MCSI.MobilityTriggers` and `MGCSI.MobilityTriggers` become `[]MMCode`.
- `GsmSCFNature/Plan` → `GsmSCFAddressNature/Plan` in ATI and CAMEL structs. `SCANature/Plan` → `ServiceCentreAddressNature/Plan` in SRI-SM, AlertServiceCentre, and ReportSMDeliveryStatus; `SCADANature/Plan` and `SCAOANature/Plan` follow their full ServiceCentreAddress field names.
- `UpdateLocation.MSCNumber/VLRNumber` → `MscNumber/VlrNumber`; `UpdateGprsLocation.SGSNNumber` → `SgsnNumber`; `PurgeMS.VLRNumber/SGSNNumber` → `VlrNumber/SgsnNumber`; `UpdateLocationRes.HLRNumber` and `UpdateGprsLocationRes.HLRNumber` → `HlrNumber`. Each associated nature/plan field follows the new base name.
- `Sri.GmscNature/Plan` → `GmscOrGsmSCFAddressNature/Plan`, and `SriRes.VmscNature/Plan` → `VmscAddressNature/Plan`.
- LCS client and codeword data coding schemes use `USSDDataCodingScheme`, with strings decoded by `DataCodingScheme.Decode`, or by `DecodeText` for the language and character set too (see [USSD](#ussd-opcodes-59-60-61)).

**Removed identifiers**

- `SriResp`, `SriSmResp`, `MtFsmResp`, `MoFsmResp` and `SriLcsResp` → `SriRes`, `SriSmRes`, `MtFsmRes`, `MoFsmRes` and `SriLcsRes`, with their `Parse` functions and `Err` sentinels, like every other result type. Error messages use the new names.
- `ParseInsertSubscriberData`, `ParseProvideSubscriberLocation` and `ParseSubscriberLocationReport` → `ParseInsertSubscriberDataArg`, `ParseProvideSubscriberLocationArg` and `ParseSubscriberLocationReportArg`, like every other function named after the type it returns.
- The `tbcd` sub-package is removed; import [go-tbcd](https://github.com/gomaja/go-tbcd) instead. `tbcd.Encode`, `tbcd.Decode`, `tbcd.ErrInvalidCharacter` and `tbcd.ErrMisplacedFiller` keep their names and their strict filler rules.
- `ReasonMsPurged` → `NotReachableReasonMsPurged`, a typed go-asn1 constant.
- `ReasonImsiDetached` → `NotReachableReasonImsiDetached`, a typed go-asn1 constant.
- `ReasonRestrictedArea` → `NotReachableReasonRestrictedArea`, a typed go-asn1 constant.
- `ReasonNotRegistered` → `NotReachableReasonNotRegistered`, a typed go-asn1 constant.
- 53 exported min/max and bound constants are removed; examples include `AreaListMaxEntries`, `MaxNumOfResetId`, `ReportingIntervalMax`, and `VelocityEstimateMinLen`. Use the codec constraints and current semantic errors rather than these constants.
- `ErrCamelInvalidMobilityTriggerOctet`, `CSGIdBitLength`, and `MaxResetIdOctets` are removed. `GMLCAddress` is removed: `GMLCList` is a `[]ISDNNumber`, like the CAMEL `DestinationNumberList`. Wrong-size MM-Code values return the codec's `*ber.ValidationError`.

## Usage

### Parse BER-encoded MAP data

Each `Parse` function decodes the BER of one argument or result parameter. TS 29.002 marks several results optional, for example those of CancelLocation, InsertSubscriberData, PurgeMS, SendAuthenticationInfo, ReportSM-DeliveryStatus and unstructuredSS-Request. Such a return result may carry no parameter, and then there is nothing to parse.

```go
import gsmmap "github.com/gomaja/go-asn1-gsmmap"

// Parse a SendRoutingInfoForSM request
var berData []byte // BER request bytes received from the network
sriSm, err := gsmmap.ParseSriSm(berData)
if err != nil {
    log.Fatal(err)
}
fmt.Println(sriSm.MSISDN)               // 1234567890
fmt.Println(sriSm.ServiceCentreAddress) // 9876543210

// Parse an MT-ForwardSM
var mtFsmBytes []byte // BER MT-ForwardSM bytes received from the network
mtFsm, err := gsmmap.ParseMtFsm(mtFsmBytes)
if err != nil {
    log.Fatal(err)
}
fmt.Println(mtFsm.SmRpDa.IMSI) // "001010123456789" when SM-RP-DA is an IMSI
// mtFsm.TPDU contains the decoded SMS TPDU
```

### Tolerant decoding

`ParseSriSm`, `ParseMoFsm` and `ParseMtFsm` accept `WithTolerance(&violations)`.
It uses go-asn1's `ber.WithTolerance` policy for representable constraint and
protocol-rule violations, including the BER forms restricted by 3GPP TS 29.002
V19.1.0 §17.1.1. `Violation`, `ViolationKind`, `ViolationKindASN1Constraint` and
`ViolationKindProtocolRule` expose its reports without a go-asn1 import.

```go
// SRI-SM with a 10-octet msisdn holding 17 synthetic digits.
data, err := hex.DecodeString("3018800a912143658709214365f78101008207912143658709f1")
if err != nil {
    log.Fatal(err)
}
var violations []gsmmap.Violation
sriSm, err := gsmmap.ParseSriSm(data, gsmmap.WithTolerance(&violations))
if err != nil {
    log.Fatal(err)
}
fmt.Println(sriSm.MSISDN) // 12345678901234567
for _, violation := range violations {
    fmt.Println(violation.Path, violation.Constraint) // msisdn SIZE (1..9)
}
```

Parse appends reports to the supplied slice only when decoding and conversion
both succeed; an error leaves its existing contents intact. Calls running at the
same time need separate slices. A nil option, a nil
slice pointer or a second `WithTolerance` returns `ErrParseOptionInvalid` before
decoding. The package's own rules still apply: digitless addresses, an LMSI with no
octets (`ErrSmRpDaLMSIDecodedEmpty`), identities rejected by TS 23.003 checks,
and TPDUs go-sms cannot decode still fail. Addresses
that the public types can represent retain all received digits, even beyond the
ASN.1 SIZE (TS 29.002 V19.1.0 §§17.7.6, 17.7.8).

Under tolerance, an open NumericString, PrintableString, IA5String or
VisibleString, in an extType or an unknown extension addition, may hold octets
outside its alphabet (X.680 (02/2021) §41 Tables 8–10; X.690 (02/2021)
§§8.23.4, 8.23.5). Each such octet gets its own report: `Kind` is
`ViolationKindASN1Constraint`, `Rule` cites X.690 §8.23.4 or §8.23.5,
`Constraint` names the alphabet and `ObservedValue` holds the octet in
hexadecimal. An open IA5String with an explicit escape sequence or UTF8String
with an escape sequence or code-extension shift also parses under tolerance,
with one report per completed escape sequence or forbidden shift. These reports
have the same `Kind`; `Rule` cites X.690 (02/2021) §8.23.5.3 for IA5String or
§8.23.10 for UTF8String, `Constraint` names the escape or shift restriction,
and `ObservedValue` holds, in hexadecimal, the octet that completes the escape
sequence or the first UTF-8 octet of the shift. `Path`, `Offset` and
`ChildIndexes` locate the string, and `OctetOffset` the reported octet within
its concatenated contents, even across segments. An open UTF8String holding a
noncharacter also parses under tolerance, with its octets kept and one report
per noncharacter: `Rule` cites ISO/IEC 10646, Edition `2003`, Clause `7 a), 8`,
`Constraint` names the noncharacter restriction, and `ObservedValue` holds the
first UTF-8 octet of the noncharacter in hexadecimal, located by the same
fields. A BMPString or UniversalString of the wrong width, or holding a
surrogate, a value above U+10FFFF, a noncharacter or a control forbidden by
X.690 (02/2021) §8.23.9, is refused in every mode with `ber.ErrInvalidValue` in
a `*ber.ElementError`, with no report appended. An invalid UTCTime or GeneralizedTime in an
open value also fails in both modes without a report. Its `*ber.ElementError`
wraps both `ber.ErrInvalidValue` and `runtime.ErrTimeSyntax` from
`github.com/gomaja/go-asn1/telecom/ss7/gsm_map/runtime`. This includes invalid
dates, UTCTime second 60, GeneralizedTime seconds above 60 and misplaced leap
seconds. For example, `20170101005960+0100` parses without a report because it
denotes `20161231235960Z`. The same local time with `+0000` fails.

Marshal stays strict: the codec refuses values that violate its constraints on
encode. An empty sm-RP-SMEA, smDeliveryStartTime or maximumRetransmissionTime,
whose SIZE excludes zero octets, reads as absent (nil), so it is not sent. A
tolerated §17.1.1 BER form marshals in canonical form.

### Build and marshal MAP data

```go
import (
    gsmmap "github.com/gomaja/go-asn1-gsmmap"
    "github.com/gomaja/go-asn1-gsmmap/address"
)

sriSm := &gsmmap.SriSm{
    MSISDN:               "1234567890",
    MSISDNNature:         address.NatureInternational,
    MSISDNPlan:           address.PlanISDN,
    SmRpPri:              true,
    ServiceCentreAddress: "9876543210",
    ServiceCentreAddressNature:            address.NatureInternational,
    ServiceCentreAddressPlan:              address.PlanISDN,
}

berData, err := sriSm.Marshal()
if err != nil {
    log.Fatal(err)
}
// berData is ready to send over TCAP/SCTP
```

### AnyTimeInterrogation

```go
// Build an ATI request
ati := &gsmmap.AnyTimeInterrogation{
    SubscriberIdentity: gsmmap.SubscriberIdentity{IMSI: "001010123456789"},
    RequestedInfo: gsmmap.RequestedInfo{
        LocationInformation: true,
        SubscriberState:     true,
    },
    GsmSCFAddress: "1234567890",
    GsmSCFAddressNature:  address.NatureInternational,
    GsmSCFAddressPlan:    address.PlanISDN,
}

data, err := ati.Marshal()
if err != nil {
    log.Fatal(err)
}
_ = data // send the request bytes to the HLR

// Parse an ATI response received from the HLR
var respBytes []byte // BER response bytes received from the HLR
atiRes, err := gsmmap.ParseAnyTimeInterrogationRes(respBytes)
if err != nil {
    log.Fatal(err)
}
if atiRes.SubscriberInfo.LocationInformation != nil {
    fmt.Println(atiRes.SubscriberInfo.LocationInformation.VlrNumber)
}
if atiRes.SubscriberInfo.SubscriberState != nil {
    fmt.Println(atiRes.SubscriberInfo.SubscriberState.State) // 0
}
```

### InformServiceCentre (opCode 63)

```go
// Build an InformServiceCentre notification. ISC is a one-way MAP operation
// (no response is defined in 3GPP TS 29.002).
absent := 5 // AbsentSubscriberDiagnosticSM (0..255)

isc := &gsmmap.InformServiceCentre{
    StoredMSISDN:       "31612345678",
    StoredMSISDNNature: address.NatureInternational,
    StoredMSISDNPlan:   address.PlanISDN,
    MwStatus: &gsmmap.MwStatusFlags{
        MnrfSet: true,
        McefSet: true,
    },
    AbsentSubscriberDiagnosticSM: &absent,
}
data, err := isc.Marshal()
if err != nil {
    log.Fatal(err)
}

// Parse an InformServiceCentre received from the network
parsed, err := gsmmap.ParseInformServiceCentre(data)
if err != nil {
    log.Fatal(err)
}
if parsed.MwStatus != nil && parsed.MwStatus.McefSet {
    fmt.Println("MCEF flag set for stored MSISDN:", parsed.StoredMSISDN)
}
```

### AlertServiceCentre (opCode 64)

```go
// Build an AlertServiceCentre notification. ASC is sent by the HLR to the
// SMSC to trigger retry of pending short messages once the subscriber
// becomes available again (e.g., after the MNRF flag is cleared). The
// response is an empty acknowledgement — no response type is defined on
// the public API.
event := gsmmap.SmsGmscAlertMsAvailableForMtSms

asc := &gsmmap.AlertServiceCentre{
    MSISDN:               "31612345678",
    MSISDNNature:         address.NatureInternational,
    MSISDNPlan:           address.PlanISDN,
    ServiceCentreAddress: "31611111111",
    ServiceCentreAddressNature:            address.NatureInternational,
    ServiceCentreAddressPlan:              address.PlanISDN,
    SmsGmscAlertEvent:    &event,
}
data, err := asc.Marshal()
if err != nil {
    log.Fatal(err)
}

// Parse an AlertServiceCentre received from the network
parsed, err := gsmmap.ParseAlertServiceCentre(data)
if err != nil {
    log.Fatal(err)
}
fmt.Println("SMS retry triggered for MSISDN:", parsed.MSISDN)
```

### Trace mode (opCodes 50 and 51)

The IMSI is required in a stand-alone operation. Set `TraceType` according to TS 52.008; UMTS trace and MDT configuration also require the caller rules described above.

```go
activate := &gsmmap.ActivateTraceModeArg{
    IMSI:           "001010123456789",
    TraceReference: gsmmap.HexBytes{0x12, 0x34},
    TraceType:      0,
}
activateBytes, err := activate.Marshal()
if err != nil {
    log.Fatal(err)
}
decodedActivate, err := gsmmap.ParseActivateTraceModeArg(activateBytes)
if err != nil {
    log.Fatal(err)
}

deactivate := &gsmmap.DeactivateTraceModeArg{
    IMSI:           decodedActivate.IMSI,
    TraceReference: decodedActivate.TraceReference,
}
deactivateBytes, err := deactivate.Marshal()
if err != nil {
    log.Fatal(err)
}
decodedDeactivate, err := gsmmap.ParseDeactivateTraceModeArg(deactivateBytes)
if err != nil {
    log.Fatal(err)
}
fmt.Println(decodedDeactivate.IMSI)
```

### PurgeMS (opCode 67)

```go
// Build a PurgeMS request. The VLR or SGSN sends it to the HLR when
// deleting a subscriber record. The HLR replies with freeze-TMSI flags.
purge := &gsmmap.PurgeMS{
    IMSI:      "204080012345678",
    VlrNumber: "31611111111",
    VlrNumberNature: address.NatureInternational,
    VlrNumberPlan:   address.PlanISDN,
}
data, err := purge.Marshal()
if err != nil {
    log.Fatal(err)
}

// Parse a PurgeMS response received from the HLR
respBytes := []byte{ /* PurgeMS-Res BER bytes from the HLR */ }
resp, err := gsmmap.ParsePurgeMSRes(respBytes)
if err != nil {
    log.Fatal(err)
}
if resp.FreezeTMSI {
    fmt.Println("HLR asked VLR to freeze the TMSI")
}
if resp.FreezePTMSI {
    fmt.Println("HLR asked SGSN to freeze the P-TMSI")
}
if resp.FreezeMTMSI {
    fmt.Println("Freeze M-TMSI requested")
}
```

### SendAuthenticationInfo (opCode 56)

Only a combined MME/SGSN can request additional vectors. Set
`NumberOfRequestedAdditionalVectors` before using `AdditionalVectorsAreForEPS`.
A BSF can request one vector per call (TS 29.002 §§8.5.2.1, 8.5.2.3).

```go
// Build a SendAuthenticationInfo request. SAI is sent by the VLR/SGSN/MME
// to the HLR/HSS to retrieve authentication vectors used for subscriber
// authentication and key agreement.
//
// In this example an MME requests 2 EPS authentication vectors for LTE
// authentication, identifying itself as an MME from a specific PLMN.
node := gsmmap.RequestingNodeMme

sai := &gsmmap.SendAuthenticationInfo{
    IMSI:                       "204080012345678",
    NumberOfRequestedVectors:   2,
    ImmediateResponsePreferred: true,
    RequestingNodeType:         &node,
    RequestingPLMNId:           gsmmap.HexBytes{0x62, 0xf2, 0x20}, // PLMN-Id, 3 octets
}
data, err := sai.Marshal()
if err != nil {
    log.Fatal(err)
}

// Parse a SendAuthenticationInfo response received from the HLR/HSS.
respBytes := []byte{ /* SAI-Res BER bytes from the HLR/HSS */ }
resp, err := gsmmap.ParseSendAuthenticationInfoRes(respBytes)
if err != nil {
    log.Fatal(err)
}

// Access the LTE/EPS authentication vectors.
for i, av := range resp.EpsAuthenticationSetList {
    fmt.Printf("EPS-AV[%d] RAND=%x KASME=%x\n", i, []byte(av.RAND), []byte(av.KASME))
}

// Or, if the HLR returned 2G/3G vectors:
if resp.AuthenticationSetList != nil {
    if len(resp.AuthenticationSetList.Quintuplets) > 0 {
        fmt.Println("Got 3G UMTS quintuplets:", len(resp.AuthenticationSetList.Quintuplets))
    }
    if len(resp.AuthenticationSetList.Triplets) > 0 {
        fmt.Println("Got 2G GSM triplets:", len(resp.AuthenticationSetList.Triplets))
    }
}
```

The example above is the v3 form, for `infoRetrievalContext-v3`. In
`infoRetrievalContext-v2` the argument is a bare IMSI and the result one to
five triplets (GSM 09.02 V4.19.1 §§14.6.1, 14.7.1). The dialogue's application
context selects the version, and the caller uses the matching types (TS 29.002
V19.1.0 §17.3.2.15). An HLR without triplets returns a result with no parameter
(GSM 09.02 V4.19.1 §6.5.2.1).

```go
// An HLR in infoRetrievalContext-v2 parses the bare IMSI it received.
var v2ArgBytes []byte // BER argument of the invoke
v2Req, err := gsmmap.ParseSendAuthenticationInfoV2(v2ArgBytes)
if err != nil {
    log.Fatal(err)
}

// It answers with up to five of the triplets it holds for the subscriber or,
// holding none, with a return result that has no parameter.
var held map[string][]gsmmap.AuthenticationTriplet // RAND, SRES and Kc by IMSI
var v2ResBytes []byte                              // the result parameter, if any
if triplets := held[v2Req.IMSI]; len(triplets) > 0 {
    triplets = triplets[:min(len(triplets), 5)] // SIZE (1..5)
    v2ResBytes, err = (&gsmmap.SendAuthenticationInfoV2Res{Triplets: triplets}).Marshal()
    if err != nil {
        log.Fatal(err)
    }
}

// The VLR or SGSN parses the parameter of a result that has one.
if len(v2ResBytes) > 0 {
    v2Res, err := gsmmap.ParseSendAuthenticationInfoV2Res(v2ResBytes)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Got 2G GSM triplets:", len(v2Res.Triplets))
}
```

### ProvideSubscriberInfo (opCode 70)

```go
// Build a ProvideSubscriberInfo request. PSI is sent by the HLR to
// the VLR/SGSN/MME to retrieve subscriber info (location, state, etc.)
// given an IMSI (+optional LMSI). The set of fields returned is governed
// by RequestedInfo — identical to the one used by ATI (opCode 71).
domain := gsmmap.PsDomain
prio := 3 // EMLPP-Priority sender values (0..6)

psi := &gsmmap.ProvideSubscriberInfo{
    IMSI: "310150123456789",
    LMSI: gsmmap.HexBytes{0x01, 0x02, 0x03, 0x04}, // 4 octets
    RequestedInfo: gsmmap.RequestedInfo{
        LocationInformation:             true,
        SubscriberState:                 true,
        CurrentLocation:                 true,
        RequestedDomain:                 &domain,
        LocationInformationEPSSupported: true,
        RequestedNodes: &gsmmap.RequestedNodes{
            MME:  true,
            SGSN: true,
        },
    },
    CallPriority: &prio,
}
data, err := psi.Marshal()
if err != nil {
    log.Fatal(err)
}

// Parse a ProvideSubscriberInfo response received from the VLR/SGSN/MME.
respBytes := []byte{ /* PSI-Res BER bytes from the VLR/SGSN/MME */ }
resp, err := gsmmap.ParseProvideSubscriberInfoRes(respBytes)
if err != nil {
    log.Fatal(err)
}
if resp.SubscriberInfo.LocationInformation != nil {
    fmt.Println("VLR:", resp.SubscriberInfo.LocationInformation.VlrNumber)
}
if resp.SubscriberInfo.SubscriberState != nil {
    fmt.Println("State:", resp.SubscriberInfo.SubscriberState.State)
}
```

### CancelLocation (opCode 3)

```go
// Build a CancelLocation request. CancelLocation is sent by the HLR to the
// VLR/SGSN/MME to remove a subscriber's location record — e.g. after a
// successful location update in another VLR, on subscription withdrawal,
// or on initial EPS attach. The Identity field is a CHOICE: either an IMSI
// alone, or an IMSI paired with the LMSI previously assigned by the VLR.
ct := gsmmap.CancellationTypeUpdateProcedure
tu := gsmmap.TypeOfUpdateSgsnChange

cl := &gsmmap.CancelLocation{
    Identity:         gsmmap.CancelLocationIdentity{IMSI: "204080012345678"},
    CancellationType: &ct,
    TypeOfUpdate:     &tu,
    NewMSCNumber:       "31611111111",
    NewMSCNumberNature: address.NatureInternational,
    NewMSCNumberPlan:   address.PlanISDN,
    NewVLRNumber:       "31622222222",
    NewVLRNumberNature: address.NatureInternational,
    NewVLRNumberPlan:   address.PlanISDN,
    NewLMSI:            gsmmap.HexBytes{0x11, 0x22, 0x33, 0x44},
    ReattachRequired:   true,
}
data, err := cl.Marshal()
if err != nil {
    log.Fatal(err)
}

// Build a CancelLocation using the IMSI-with-LMSI alternative of the
// Identity CHOICE — often used when the HLR already knows the LMSI the
// VLR previously assigned to the subscriber.
clWithLmsi := &gsmmap.CancelLocation{
    Identity: gsmmap.CancelLocationIdentity{
        IMSIWithLMSI: &gsmmap.CancelLocationIMSIWithLMSI{
            IMSI: "204080012345678",
            LMSI: gsmmap.HexBytes{0xA1, 0xB2, 0xC3, 0xD4}, // 4 octets
        },
    },
}
if _, err := clWithLmsi.Marshal(); err != nil {
    log.Fatal(err)
}

// Parse a CancelLocation response received from the VLR/SGSN/MME. The wire
// response is effectively empty in practice — only an optional
// ExtensionContainer is defined in 3GPP TS 29.002.
respBytes := []byte{ /* CancelLocation-Res BER bytes */ }
if _, err := gsmmap.ParseCancelLocationRes(respBytes); err != nil {
    log.Fatal(err)
}
```

### SendRoutingInfo (opCode 22)

```go
// Build an SRI request
sri := &gsmmap.Sri{
    MSISDN:              "31612345678",
    MSISDNNature:        address.NatureInternational,
    MSISDNPlan:          address.PlanISDN,
    InterrogationType:   gsmmap.InterrogationBasicCall,
    GmscOrGsmSCFAddress: "31201111111",
    GmscOrGsmSCFAddressNature:          address.NatureInternational,
    GmscOrGsmSCFAddressPlan:            address.PlanISDN,
}
data, err := sri.Marshal()
if err != nil {
    log.Fatal(err)
}
_ = data // send the request bytes to the network

// Parse an SRI response received from the network
var respBytes []byte // BER response bytes received from the network
resp, err := gsmmap.ParseSriRes(respBytes)
if err != nil {
    log.Fatal(err)
}
if resp.NumberPortabilityStatus != nil {
    fmt.Println(*resp.NumberPortabilityStatus) // ownNumberPortedOut
}
if resp.ExtendedRoutingInfo != nil && resp.ExtendedRoutingInfo.RoutingInfo != nil {
    ri := resp.ExtendedRoutingInfo.RoutingInfo
    if ri.RoamingNumber != "" {
        fmt.Println("Roaming number:", ri.RoamingNumber)
    } else if ri.ForwardingData != nil {
        fmt.Println("Forwarded to:", ri.ForwardingData.ForwardedToNumber)
    }
}
```

#### CAMEL subscription info in SRI responses

The `ExtendedRoutingInfo` CHOICE carries a `CamelRoutingInfo` alternative
that exposes the GMSC's full CAMEL subscription information (T-CSI, O-CSI,
D-CSI, and BCSM-CAMEL-TDP criteria lists). Every field of these types has
a Go field except extensionContainer, which the package does not surface.
Receiver mappings can normalize enum values, and ignored or unsurfaced wire
fields are dropped on Parse, so marshalled bytes need not match the input.

```go
phase := 2
resp := &gsmmap.SriRes{
    IMSI: "310260123456789",
    ExtendedRoutingInfo: &gsmmap.ExtendedRoutingInfo{
        CamelRoutingInfo: &gsmmap.CamelRoutingInfo{
            GmscCamelSubscriptionInfo: gsmmap.GmscCamelSubscriptionInfo{
                OCSI: &gsmmap.OCSI{
                    OBcsmCamelTDPDataList: []gsmmap.OBcsmCamelTDPData{
                        {
                            OBcsmTriggerDetectionPoint: gsmmap.OBcsmTriggerCollectedInfo,
                            ServiceKey:                 42,
                            GsmSCFAddress:              "31611111111",
                            GsmSCFAddressNature:        address.NatureInternational,
                            GsmSCFAddressPlan:          address.PlanISDN,
                            DefaultCallHandling:        gsmmap.DefaultCallHandlingContinueCall,
                        },
                    },
                    CamelCapabilityHandling: &phase,
                },
            },
        },
    },
}
data, err := resp.Marshal()
if err != nil {
    log.Fatal(err)
}
_ = data // send the response bytes
```

### DeleteSubscriberData, Reset, CheckIMEI and ReadyForSM (opCodes 8, 37, 43, 66)

The following requests use synthetic identities. This deletion and reset
withdraw GPRS subscription data; the operations also cover the other node roles
and restart cases documented on each type, whose restrictions the caller
applies. Each operation has `Parse<Type>` and `Marshal` entry points.

```go
deleteArg := &gsmmap.DeleteSubscriberDataArg{
    IMSI: "001010123456789",
    GprsSubscriptionDataWithdraw: &gsmmap.GPRSSubscriptionDataWithdraw{
        ContextIDList: []int{1, 2},
    },
}
deleteBER, err := deleteArg.Marshal()
if err != nil {
    log.Fatal(err)
}
parsedDelete, err := gsmmap.ParseDeleteSubscriberDataArg(deleteBER)
if err != nil {
    log.Fatal(err)
}
_ = parsedDelete

// A shared deletion names the affected Reset-IDs; reset has no result.
resetArg := &gsmmap.ResetArg{
    SendingNodeNumber: gsmmap.SendingNodeNumber{
        HLRNumber: "31612345678", HLRNumberNature: 0x10, HLRNumberPlan: 1,
    },
    ResetIdList: gsmmap.ResetIdList{{0x01}},
    SubscriptionDataDeletion: deleteArg,
}
resetBER, err := resetArg.Marshal()
if err != nil {
    log.Fatal(err)
}
parsedReset, err := gsmmap.ParseResetArg(resetBER)
if err != nil {
    log.Fatal(err)
}
_ = parsedReset

// BMUEF requires a 16-digit IMEISV; equipment status alone also accepts IMEI.
checkArg := &gsmmap.CheckIMEIArg{
    IMEI: "1234567890123456",
    RequestedEquipmentInfo: gsmmap.RequestedEquipmentInfo{
        EquipmentStatus: true, BMUEF: true,
    },
}
checkBER, err := checkArg.Marshal()
if err != nil {
    log.Fatal(err)
}
parsedCheck, err := gsmmap.ParseCheckIMEIArg(checkBER)
if err != nil {
    log.Fatal(err)
}
_ = parsedCheck

// A VLR reports the MS present without a GPRS or IP-SM-GW indicator.
readyArg := &gsmmap.ReadyForSMArg{
    IMSI: "001010123456789", AlertReason: gsmmap.AlertReasonMsPresent,
}
readyBER, err := readyArg.Marshal()
if err != nil {
    log.Fatal(err)
}
parsedReady, err := gsmmap.ParseReadyForSMArg(readyBER)
if err != nil {
    log.Fatal(err)
}
_ = parsedReady
```

`DeleteSubscriberDataRes` carries an optional `RegionalSubscriptionResponse`;
`CheckIMEIRes` carries optional `EquipmentStatus` and `BMUEF` values;
`ReadyForSMRes` is empty. Their matching Parse functions decode a result
parameter when one is present. `ResetArg` has no result type.

### USSD (opCodes 59, 60, 61)

The three USSD operations of 3GPP TS 29.002 share one argument and one result
type ([§17.7.4](https://www.3gpp.org/ftp/Specs/archive/29_series/29.002/)):

- **processUnstructuredSS-Request** (59, §11.9): mobile-initiated USSD. Argument `USSDArg`, result `USSDRes`. `MSISDN` applies to this operation only.
- **unstructuredSS-Request** (60, §11.10): network-initiated request for input. Argument `USSDArg`, result `USSDRes` (which the peer may omit). `AlertingPattern` applies to 60 and 61 only.
- **unstructuredSS-Notify** (61, §11.11): network-initiated notification. Argument `USSDArg`; the result has no parameter.

All three use the application context networkUnstructuredSsContext-v2
(0.4.0.0.1.0.19.2, §17.3.2.20), returned by `gsm_map.NetworkUnstructuredSsContextV2()`
as an immutable `runtime.ObjectIdentifier`.

```go
// A USSD gateway receiving processUnstructuredSS-Request (opCode 59)
var invokeParameter []byte // BER invoke parameter received from the network
arg, err := gsmmap.ParseUSSDArg(invokeParameter)
if err != nil {
    log.Fatal(err)
}
msg, err := arg.DataCodingScheme.DecodeText(arg.USSDString)
if err != nil {
    // e.g. errors.Is(err, gsmmap.ErrUSSDUnsupportedDataCodingScheme):
    log.Fatal(err) // answer with MapErrorUnknownAlphabet in a TCAP gateway
}
fmt.Println(msg.Text, msg.Language) // "*100#", and "" for language unspecified (0x0F)

// Answer with USSD-Res
reply, err := gsmmap.USSDDataCodingSchemeGSM7.Encode("Balance: 10.00 EUR")
if err != nil {
    log.Fatal(err)
}
res := &gsmmap.USSDRes{
    DataCodingScheme: gsmmap.USSDDataCodingSchemeGSM7,
    USSDString:       reply,
}
resultParameter, err := res.Marshal()
if err != nil {
    log.Fatal(err)
}
_ = resultParameter // send the result bytes
```

`USSDDataCodingScheme` interprets the data coding scheme as the Cell
Broadcast Data Coding Scheme of 3GPP TS 23.038 V20.0.0 §5, as TS 29.002 §7.6.4.36
requires. Classification, decoding and encoding delegate to go-sms `encoding/cbs`:

| Coding | Decode | Encode |
|---|---|---|
| GSM 7 bit default alphabet (`0000 xxxx`, e.g. `0x0F`; `0010 0000`–`0010 0100`; `010x 00xx`; `1111 00xx`) | yes, with the USSD packing of TS 23.038 §6.1.2.3.1 (a final `<CR>` pad is removed) and the extension table | yes |
| UCS2 (`010x 10xx`, e.g. `0x48`) | yes | yes, for characters up to U+FFFF |
| Language indication (`0x10`: GSM 7 bit with two letters and CR; `0x11`: UCS2 with two letters; `0x12`: UCS2 with three letters) | yes, with the prefix removed; `DecodeText` also returns the language | `ErrUSSDUnsupportedDataCodingScheme`; use `cbs.DCS.EncodeUSSD` to encode a language |
| Reserved codings (e.g. `0010 0101`–`0011 1111`, `1111 1xxx`, and charset bits `11` in groups `01xx` and `1001`) | as GSM 7 bit, which §5 requires of a receiving entity, including reserved charset values with compression or UDH bits set | errors matching both `ErrUSSDUnsupportedDataCodingScheme` and `cbs.ErrReserved` |
| Non-reserved compressed, 8 bit data, UDH, I1, WAP | errors matching both `ErrUSSDUnsupportedDataCodingScheme` and `cbs.ErrUnsupported` | same |

`Decode` returns only the text. `DecodeText` returns a `USSDText` with `Text`,
`Language` and `Charset` (`cbs.CharsetGSM7` or `cbs.CharsetUCS2` on success).
For `0x10`–`0x12`, `Language` is the prefix returned by `cbs.DCS.DecodeUSSD`;
for groups `0000` and `0010` it is the DCS language (for example `0x01` is
`"en"`, `0x20` is `"cs"`). It is empty for language unspecified, reserved
codings and other groups. A malformed prefix matches `cbs.ErrLanguageIndication`.

Unsupported coding errors precede the empty-input check; an empty string for
any decodable coding yields `ErrUSSDTextEmpty`. `Encode` also rejects empty
text, invalid UTF-8 for UCS2 (`ErrUSSDInvalidUTF8`), and results over 160 octets
(`ErrUSSDTextTooLong`, TS 29.002 V19.1.0 §17.7.4). Coding errors precede empty
text. Alphabet errors from go-sms remain wrapped and matchable.

### MAP dialogue PDU

`DialoguePDU` carries MAP dialogue information: open, accept, close, refuse,
user abort or provider abort (TS 29.002 V19.1.0 §17.4). It is the
single-ASN1-type of an EXTERNAL in TCAP dialogue user information, with
`MapDialogueAS()` as its direct reference (§§17.1, 16.1.2.3).

The caller applies the service restrictions and reference contents in
§7.3.1 Tables 7.3/2 and 7.3/3: only the listed services may use destination
and originating references; they hold IMSI or MSISDN and ISDN addresses,
respectively. Empty digits omit a reference, ignoring its nature and plan.
The application context version belongs to the caller;
`DialogueRefuse.AlternativeApplicationContext` must not be used in version 2
(§17.4). Parse accepts unknown extension additions, which §17.1.4 forbids
rejecting; like the typed operation helpers, it drops them and extension
containers, and Marshal never sends either. User-abort reasons and diagnostics
are defined in §7.3.4; provider abort is defined in §7.3.5.

Build map-open with both references and place it in an AARQ with
[go-asn1-tcap](https://github.com/gomaja/go-asn1-tcap):

```go
import (
	"fmt"
	"log"

	gsmmap "github.com/gomaja/go-asn1-gsmmap"
	"github.com/gomaja/go-asn1-gsmmap/address"
	tcap "github.com/gomaja/go-asn1-tcap"
	tcapmap "github.com/gomaja/go-asn1-tcap/gsmmap"
)

pdu := &gsmmap.DialoguePDU{Open: &gsmmap.DialogueOpen{
	DestinationReference:       "001010123456789",
	DestinationReferenceNature: address.NatureInternational,
	DestinationReferencePlan:   address.PlanLandMobile,
	OriginationReference:       "31612345678",
	OriginationReferenceNature: address.NatureInternational,
	OriginationReferencePlan:   address.PlanISDN,
}}
data, err := pdu.Marshal()
if err != nil {
	log.Fatal(err)
}
begin := &tcap.Begin{
	OTID: tcap.TransactionID{1},
	Dialogue: &tcap.Dialogue{Request: &tcap.AARQ{
		ApplicationContextName: tcapmap.NetworkUnstructuredSsContextV2,
		UserInformation: []tcap.External{{
			DirectReference: tcap.OID(gsmmap.MapDialogueAS()),
			Encoding:        tcap.ExternalSingleASN1Type,
			SingleASN1Type:  data,
		}},
	}},
}
tcapData, err := begin.Marshal()
if err != nil {
	log.Fatal(err)
}
fmt.Printf("TC-BEGIN: %x\n", tcapData)
```

Parse a received map-refuse from the EXTERNAL's single-ASN1-type:

```go
// The single-ASN1-type extracted from a received map-DialogueAS EXTERNAL.
refuseData := []byte{0xa3, 0x03, 0x0a, 0x01, 0x01}
received, err := gsmmap.ParseDialoguePDU(refuseData)
if err != nil {
	log.Fatal(err)
}
if received.Refuse != nil {
	fmt.Printf("MAP refuse: %v, alternative context: %s\n",
		received.Refuse.Reason, received.Refuse.AlternativeApplicationContext)
}
```

### Application context versions

`ComponentCodecFor` picks the ASN.1 of a dialogue's components from its
application-context-name, `{map-ac family(n) version(v)}` under map-ac
0.4.0.0.1.0 (TS 29.002 V19.1.0 §17.3.3). The MAP transfers the name only for
contexts outside the "version one context set", which models a MAP V1
implementation of the latest Phase 1 GSM 09.02 (§14.4), so a dialogue without
a name is a version 1 dialogue. A version 2 dialogue uses the v2-equivalent
operations (§17.2.1).

| Application context version | Component ASN.1 | Edition |
|---|---|---|
| 1, including a dialogue without a name | GSM 09.02 V3.11.0, the final Phase 1 edition | `EditionPhase1` |
| 2 | GSM 09.02 V4.19.1, the final Phase 2 edition | `EditionPhase2` |
| 2, for networkFunctionalSs (18), networkUnstructuredSs (19), shortMsgAlert (23) and imsiRetrieval (26) | 3GPP TS 29.002 V19.1.0 | `EditionTS29002` |
| 3 and later | 3GPP TS 29.002 V19.1.0 | `EditionTS29002` |

TS 29.002 §17.3.3 defines no version above 2 for those four families, and
TS 29.002 extends their version 2 operations after the extension marker, for
example `USSD-Arg`'s `msisdn` and `alertingPattern` (§17.7.4), so their
dialogues keep TS 29.002. The codec takes the four families from go-asn1's application
context catalogue. `MarshalArgument` checks USSD optional fields against
the opcode. Use `MSISDN` only with 59 and `AlertingPattern` only with 60 or
61 (TS 29.002 §§11.9–11.11). The opcode-independent `USSDArg.Marshal`
rejects a request containing both.

For callers that already work with generated values, `ComponentCodec`
keeps PagingArea and PDP-ContextInfo entries typed across decode and encode.
This avoids converting each entry to and from `HexBytes`. Callers using this
interface must apply semantic checks not covered by `ComponentCodec`. The high-level
API validates each supplied entry again on Marshal because callers can edit
the bytes after Parse.

Decode the sendRoutingInfoForSM argument of a shortMsgGatewayContext-v2
dialogue and encode its result:

```go
import (
	"fmt"
	"log"

	gsmmap "github.com/gomaja/go-asn1-gsmmap"
	tcap "github.com/gomaja/go-asn1-tcap"
	phase2 "github.com/gomaja/go-asn1/telecom/ss7/gsm_map/gsm0902_v4_19_1"
)

// The AARQ of a received TC-BEGIN names shortMsgGatewayContext-v2, and
// argumentBER is the argument of its sendRoutingInfoForSM invoke: msisdn,
// sm-RP-PRI and serviceCentreAddress.
request := tcap.AARQ{ApplicationContextName: "0.4.0.0.1.0.20.2"}
argumentBER := []byte{0x30, 0x0b, 0x80, 0x02, 0x91, 0x21, 0x81, 0x01, 0x00, 0x82, 0x02, 0x91, 0x43}

codec, err := gsmmap.ComponentCodecFor(gsmmap.OID(request.ApplicationContextName))
if err != nil {
	log.Fatal(err)
}
value, err := codec.ParseArgument(45, argumentBER)
if err != nil {
	log.Fatal(err)
}
arg := value.(phase2.RoutingInfoForSMArg)
fmt.Printf("%s v%d: MSISDN %x\n", codec.Edition(), codec.Version(), arg.Msisdn)

result := phase2.RoutingInfoForSMRes{
	Imsi: []byte{0x21, 0x43, 0x65},
	LocationInfoWithLMSI: phase2.LocationInfoWithLMSI{
		LocationInfo: phase2.NewLocationInfoMscNumber([]byte{0x91, 0x21}),
	},
}
resultBER, err := codec.MarshalResult(45, result)
if err != nil {
	log.Fatal(err)
}
fmt.Printf("SRI-SM result: %x\n", resultBER)
```

A TC-BEGIN without a dialogue portion carries no name:

```go
codecV1, err := gsmmap.ComponentCodecFor("")
if err != nil {
	log.Fatal(err)
}
fmt.Println(codecV1.Edition(), codecV1.Version()) // GSM 09.02 V3.11.0 1
```

`ApplicationContextVersion` returns the version arc of a name and refuses
anything that is not a MAP application context name. Neither function checks
that a context is assigned or that an operation belongs to it. Operation and
error codes are the selected edition's local codes: the same number can name
different operations or errors in different editions.

Parsing applies the edition's strict BER profile (V3.11.0 §6.1, V4.19.1
§14.1.1 or TS 29.002 §17.1.1). Parsing and marshalling both check that an
error is in the operation's ERRORS list and apply the version comments that
restrict the dialogue's version. A violation returns an error matching
`ErrVersionRule` that names the source module, location and comment:
- **V4.19.1:** the 35 comments that restrict version 2, by module and line of
  the official `ASN.1.txt` (go-asn1's `VERSION-COMMENTS.json`). They "state
  which subset of the abstract syntax must be used in the negotiated
  application context" (V4.19.1 §14.1.4).
- **TS 29.002, version 2:** the thirteen error parameters that "must not be
  used in version <3" (§17.6.6), the extensible alternatives of
  CallBarredParam and SystemFailureParam (§17.7.7), and ExternalSignalInfo's
  extension container (§17.7.8).
- **TS 29.002, version 3 and later:** the version 2 alternatives of
  CallBarredParam and SystemFailureParam (§§17.1.4, 17.7.7).
- **V3.11.0:** no version comments.

Version 1 passwords are checked against GSM 02.04 version 3.7.1 §5.2: "The
password will consist of four digits in the range 0000 to 9999." V3.11.0's
`Password` admits more: a PrintableString form, which its comment excludes for
GSM systems, and a NumericString of digits of any length or of any four
characters, because `FROM (...) | SIZE(4)` is a union (X.208 (11/1988) §36.7).
When a registerPassword or getPassword result decodes but is not four digits
in the NumericString form, `ParseResult` returns the decoded value together
with an error matching `ErrComponentPasswordFormat`; every other error returns
a nil value. The value's own `MarshalBER` replays its received encoding, so a
caller can still relay it, but `MarshalResult` refuses it. The format error
does not quote the password. A decode error for a value the ASN.1 itself
refuses comes from go-asn1 and can quote the received characters.
V4.19.1 and TS 29.002 restrict `Password` in the ASN.1 itself to four
NumericString characters "0" to "9", which go-asn1 enforces when decoding.

A component without a parameter is `len(data) == 0` when parsing and a nil
`value` when marshalling. ARGUMENT, PARAMETER and RESULT are syntactically
optional even where the procedure needs them (TS 29.002 §17.1.2; V4.19.1
§14.1.2), so the codec accepts the omission unless a version comment requires
the parameter. An operation without a RESULT clause returns
`ErrComponentNoResult`, and a parameter for a role without a type returns
`ErrComponentUnexpectedParameter`. Marshal accepts exactly the dynamic type
that Parse returns, a value and not a pointer; any other type returns
`ErrComponentValueType`.

Values are go-asn1's generated types, and a primitive role can be a
`BERValue[T]`. V4.19.1 and TS 29.002 values keep unknown extension additions
as complete TLVs in `ExtData_`. Marshal encodes freshly, without BER replay,
and copies an addition only if it already passes go-asn1's DER element checks:
one that needs schema-dependent repair, such as an unknown SET in neither SET
nor SET OF order, parses but makes Marshal fail with `ber.ErrInvalidValue`.
Clearing `ExtData_` drops the additions. The typed `Parse<Op>` functions drop
unknown additions.

The caller checks what the codec does not: that an operation belongs to the
application context, dialogue state, which parameters a procedure needs, the
PLMN-specific extension restrictions (V4.19.1 §14.1.4; TS 29.002 §17.1.4),
LINKED operations, and the dialogue PDU's own version rules.

The typed `Parse<Op>` functions and Marshal methods implement TS 29.002,
except `SendAuthenticationInfoV2` and `SendAuthenticationInfoV2Res`, which use
V4.19.1.

### MAP errors

`MapErrorCode` aliases `gsm_map.MAPErrorCode`, the TS 29.002 §17.6 local
error catalogue (`String()` gives the ASN.1 name, e.g. `"ussd-Busy"`, or
`"MAPErrorCode(n)"` for an unnamed code, including code 4), and `ParseReturnErrorParameter` decodes the
parameter of a TCAP ReturnError into the error's parameter type:

```go
var errorCode int64 // TCAP ReturnError local error code
var parameter []byte // BER parameter received with the error
p, err := gsmmap.ParseReturnErrorParameter(gsmmap.MapErrorCode(errorCode), parameter)
if err != nil {
    log.Fatal(err)
}
switch v := p.(type) {
case *gsmmap.SystemFailureParam:
    fmt.Println(v)
case *gsmmap.UnexpectedDataParam:
    fmt.Println(v.UnexpectedSubscriber)
}
```

Encode a parameter with its type's `Marshal` method, then place the bytes and
the matching local error code in the TCAP ReturnError component:

```go
var errorCode gsmmap.MapErrorCode = gsmmap.MapErrorSystemFailure
var resource gsmmap.NetworkResource = gsmmap.NetworkResourceHlr
parameterValue := &gsmmap.SystemFailureParam{
    ExtensibleSystemFailureParam: &gsmmap.ExtensibleSystemFailureParam{
        NetworkResource: &resource,
    },
}
parameter, err := parameterValue.Marshal()
if err != nil {
    log.Fatal(err)
}
fmt.Printf("ReturnError %s parameter %x\n", errorCode, parameter)
```

Each of the 14 decoded types has a `Marshal` method. Types without public
fields encode as `3000`. To omit an optional parameter, omit its bytes in the
component. A nil receiver returns `ErrReturnErrorParameterNil`.
Both roamingNotAllowed and sm-DeliveryFailure require a parameter (§§17.6.6, 17.1.2).
For `MapErrorSMDeliveryFailure` (32), `SMDeliveryFailureCause` carries a mandatory
`Cause` and optional `DiagnosticInfo` of 1 to 200 octets (§§17.7.7–17.7.8).

The caller supplies dialogue and operation context. A v2 application context
uses the bare alternative of CallBarredParam and SystemFailureParam, and a
higher version the extensible one (§17.1.4). UnknownSubscriberParam,
IllegalSubscriberParam, IllegalEquipmentParam, TeleservNotProvParam,
FacilityNotSupParam, AbsentSubscriberParam, DataMissingParam and
UnexpectedDataParam must not be used before version 3 (§17.6.6). The
[component codec](#application-context-versions), which knows the dialogue's
version, applies these version rules itself.
UnexpectedSubscriber must not be used for operations allowing
unidentifiedSubscriber. From HLR to IP-SM-GW, IMSI is required unless UNRI
indicates absence for CS and PS but not IMS (§17.7.7). The caller also applies
the roaming cause receiver role rule and the purgedMS forwarding mapping
documented on their types.

Error parameter enums and their named values are available from this package:
`UnknownSubscriberDiagnostic`, `CallBarringCause`, `NetworkResource`,
`AdditionalNetworkResource`, `FailureCauseParam`, `RoamingNotAllowedCause`,
`AdditionalRoamingNotAllowedCause` and `AbsentSubscriberReason` alias go-asn1's
ENUMERATED types. For example, compare a system failure's network resource with
`gsmmap.NetworkResourceHlr`.

It returns `(nil, nil)` for errors without a parameter (unknownAlphabet 71,
ussd-Busy 72), for codes it does not decode, and for omitted optional parameters.
Missing mandatory parameters return `ErrRoamingNotAllowedParameterMissing`
or `ErrSMDeliveryFailureParameterMissing`.

## Design

This library provides a **layered API**:

- **Public types** (`SriSm`, `MtFsm`, etc.) use plain Go types — strings for phone numbers, bools for flags, `tpdu.TPDU` for SMS data.
- **Internally**, these are converted to/from [go-asn1](https://github.com/gomaja/go-asn1)'s generated `gsm_map.*` structs for BER encoding.
- **Operation codes** use `gsm_map.MAPOperationCode` and its constants from `github.com/gomaja/go-asn1/telecom/ss7/gsm_map` for TCAP integration.
- **Validation** of ASN.1 constraints (sizes, including SEQUENCE OF elements, integer ranges, and non-extensible ENUMERATED values) and BIT STRING length consistency is done by go-asn1's strict BER codec on encode and decode. TS 23.003 identities are checked by [go-3gpp-identity](https://github.com/gomaja/go-3gpp-identity), TBCD digit strings coded by [go-tbcd](https://github.com/gomaja/go-tbcd), and TS 23.032 geography checked by [go-gad](https://github.com/gomaja/go-gad). This package checks TS 29.002 semantics: presence rules, sender rules, receiver mappings, and which identities and shapes each field carries.
- **Encoding.** `Parse` enforces 3GPP TS 29.002 V19.1.0 §17.1.1 through go-asn1: MAP-defined OCTET and BIT STRINGs must be primitive, definite lengths below 128 octets must use the short form, and long-form lengths must use the fewest octets. Indefinite lengths remain accepted, since §17.1.1 restricts only the definite form (ITU-T X.690 (02/2021) §8.1.3.6). `Marshal` applies the same decode checks to caller-supplied opaque PDP-ContextInfo and PagingArea entries; excluded forms are refused rather than repaired. These refusals return `*ber.ValidationError` with Kind `ber.ProtocolRule`, wrapped in `*ber.ElementError` and unwrapping to `ber.ErrInvalidValue`. An entry whose open value `Parse` refuses, such as an EXTERNAL, EMBEDDED PDV or CHARACTER STRING with components that X.680 and X.690 do not admit, is refused with the sentinel `Parse` returns for it, in a `*ber.ElementError`. Every `Marshal` freshly encodes the current typed value with `ber.WithoutBERReplay()`, so its output meets §17.1.1 with definite lengths throughout. `Parse` returns opaque PDP-ContextInfo and PagingArea entries exactly as received (TS 29.002 V19.1.0 §17.1.4; ITU-T X.690 (02/2021) §8.12). Vendor extType contents, unknown extension additions and unresolved open values remain opaque to the MAP profile, but the generic X.690 checks described under Dependencies and errors, the restricted-string and time contents among them, still reach inside them. A constructed string is checked as its concatenated segments, so a character or a time spelling may cross a segment boundary (X.690 (02/2021) §§8.23.3, 8.23.6). GeneralString, GraphicString, TeletexString, VideotexString and ObjectDescriptor contents are not checked, since X.690 §§8.23.5.1–8.23.5.3 admit registered escape sequences in them. `Marshal` freshly re-encodes opaque entries and rejects content needing schema-dependent repair inside an opaque extension, with an error matching `ber.ErrInvalidValue`. Examples are a non-minimal length, a universal SET in neither DER order (ITU-T X.690 (02/2021) §§10.3, 11.6), and an EMBEDDED PDV or CHARACTER STRING with a component that DER does not admit, such as a constructed string-value. A BER-valid entry with an unordered SET therefore parses but cannot be re-marshalled. ITU-T X.680 (02/2021) §22.7 permits adding or removing trailing zero bits of a named BIT STRING: go-asn1 encodes and decodes it at the shortest length carrying its set bits within SIZE, padding to the lower bound or trimming zero padding, including padding beyond the upper bound. `Marshal` sends that normalized value.

### ForwardSM addresses and payloads

MO-ForwardSM uses a service centre destination and an MSISDN originator.
MT-ForwardSM uses an IMSI or LMSI destination and a service centre originator.
For a subsequent MT transfer set both `NoSmRpDa` and `NoSmRpOa`
(TS 29.002 §§12.2.3, 12.9.3). MT delivery arguments carry SMS-DELIVER
or SMS-STATUS-REPORT. SMS-SUBMIT-REPORT belongs to an acknowledgement
(TS 23.040 §9.2.2.2a and Annex C). Parse treats reserved MT TP-MTI `11`
as SMS-DELIVER and retains the original octet. Marshal rejects it (§9.2.3.1).

An MT correlation ID requires both SIP URIs and an IMSI destination.
For SRI-SM, ReportSM-DeliveryStatus and AlertServiceCentre, a correlation ID
contains only SIP-URI-B and requires the dummy MSISDN (`000000000000000`).
With that MSISDN, `SriSm.Marshal` and `ReportSMDeliveryStatus.Marshal` require
`IMSI` even when a correlation ID is present. If the IMSI is unavailable,
put the HLR-ID in `IMSI` (TS 29.002 V19.1.0 §§12.1.3, 12.3.3).
AlertServiceCentre accepts an IMSI or a correlation ID (§12.5.3).
Neither correlation nor maximum UE availability time can accompany an SMS-GMSC alert event,
SMS-GMSC Diameter address or new serving-node details
(TS 29.002 §§12.1.3, 12.3.3, 12.5.3, 12.9.3).

### Address handling

MSISDN fields accept 1 to 15 decimal digits on send (TS 23.003 §3.3 and ITU-T E.164 §§6.2.1, A.3.1.1). This includes stored and additional MSISDNs and the 15-zero dummy number. The same digit limits apply to the MT-ForwardSM SMS-GMSC address (TS 29.002 §12.9.3). Other address strings retain the TBCD alphabet of TS 29.002 §17.7.8 (`0-9 * # a b c`). The nature of address and numbering plan are companion fields (e.g., `MSISDNNature`, `MSISDNPlan`) holding the `address.Nature*` / `address.Plan*` values. Zero means unknown. For the dummy MSISDN only, Marshal fills in zero nature and plan values to produce international ISDN (`0x91`) and rejects conflicting values. Parse preserves the decoded digits, nature, and plan, including reserved assignments. Marshal rejects `address.NatureReserved` and `address.NatureReservedExtension` with `ErrAddressNatureInvalid`, and undefined numbering plans, including `address.PlanReservedExtension`, with `ErrAddressPlanInvalid`. Remarshalling an accepted address drops a trailing all-filler octet (for example, `91 21 43 FF` becomes `91 21 43`) and sets an address extension bit of 0 to 1. Set the nature and plan explicitly when building a message.

### Sub-packages

| Package | Purpose |
|---|---|
| `address` | MAP AddressString encoding/decoding |
| `gsn` | GSN address (IPv4/IPv6) encoding per 3GPP TS 23.003; a 16-octet address keeps its IPv6 coding, so an IPv4-mapped one reads and builds as `::ffff:a.b.c.d`. Parse ignores octets after the address, which a 17-octet GSN-Address leaves room for after an IPv4 one, and Build never sends them |

## Requirements

- Go 1.26.9 or later (the `go` directive in `go.mod`)
- The main branches of [gomaja/go-asn1](https://github.com/gomaja/go-asn1), [gomaja/go-sms](https://github.com/gomaja/go-sms), [gomaja/go-tbcd](https://github.com/gomaja/go-tbcd), [gomaja/go-gad](https://github.com/gomaja/go-gad) and [gomaja/go-3gpp-identity](https://github.com/gomaja/go-3gpp-identity), which `go.mod` pins by commit

## License

MIT — see [LICENSE](LICENSE).
