// Package tbcd encodes and decodes TBCD digit strings: the TBCD-STRING of
// 3GPP TS 29.002 (MAP), used for IMSI, IMEI, IMEISV and the digits of an
// AddressString, and the semi-octet representation of 3GPP TS 23.040 (SMS),
// used for the semi-octet address fields of a TPDU (not alphanumeric addresses,
// which use GSM 7-bit coding) and for the SC address.
//
// The governing text of TS 29.002 is V19.1.0 §17.7.8 (MAP-CommonDataTypes):
//
//	TBCD-STRING ::= OCTET STRING
//	-- This type (Telephony Binary Coded Decimal String) is used to
//	-- represent several digits from 0 through 9, *, #, a, b, c, two
//	-- digits per octet, each digit encoded 0000 to 1001 (0 to 9),
//	-- 1010 (*), 1011 (#), 1100 (a), 1101 (b) or 1110 (c); 1111 used
//	-- as filler when there is an odd number of digits.
//
//	-- bits 8765 of octet n encoding digit 2n
//	-- bits 4321 of octet n encoding digit 2(n-1) +1
//
// TS 23.040 V20.1.0 §9.1.2.3 packs decimal digits into semi-octets in the
// same order, the earlier digit in bits 0 to 3 (bits 4321 above). After an
// odd number of digits, "the bits with bit numbers 4 to 7 within the last
// octet are fill bits and shall always be set to "1111"". A receiver shows
// the semi-octets 1010 to 1110 as *, #, a, b and c, the number digits of the
// called party BCD number, TS 24.008 V20.2.0 §10.5.4.7 Table 10.5.118, which
// also has 1111 as the end mark after an odd number of digits.
//
// TBCD is therefore not hexadecimal: the alphabet is exactly
// "0123456789*#abc" and the nibble value 1111 is a filler, never a digit.
//
// The two specifications differ on a filler that a digit follows. TS 29.002
// has a filler only after an odd number of digits, and a MAP receiver should
// not guess at a string that breaks that rule, so by default the decoders
// reject it. TS 23.040 §9.1.2.3 has an SMS receiver skip it: "If a mobile
// receives "1111" in a position prior to the last semi-octet then processing
// shall commence with the next semi-octet and the intervening semi-octet
// shall be ignored." The SkipInteriorFill option selects that behaviour.
//
// For ordinary MAP fields such as IMSI, IMEI and the digits of an AddressString
// (TS 29.002 §17.7.8), use [ValidateCanonical] before [Decode] to reject extra
// filler octets. The caller checks field lengths and digit restrictions.
// For a fixed-width GroupId (§17.7.1), use [Decode] directly. It accepts and
// discards the trailing 0xFF octets used to fill the field.
//
// [DecodeDigits] decodes a known number of digits, as a TS 23.040 address
// field is decoded from its Address-Length. [AppendEncode] and [AppendDecode]
// append to the caller's buffer dst. A successful call allocates only to grow dst.
package tbcd
