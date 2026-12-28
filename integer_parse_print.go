// SPDX-FileCopyrightText: 2026 MiguelDecimal128
// SPDX-License-Identifier: MIT

// Integer-to-ASCII rendering for the print routines: 64- and 128-bit magnitudes via
// reciprocal-multiply digit extraction, 8 digits at a time, then the tail. Print-only,
// despite the name. The magic constants divide by powers of 10; dwords are signed
// int64, and sign-bit-set constants are written from the unsigned value they
// represent.
//
// In Go: the renderers fill digits through a raw byte pointer without bounds checking.

package decimal128

import "unsafe"

// Reciprocal-multiply magic constants for division by powers of 10.
const (
	const_M_U64_DIV_1E4    int64 = 0x346DC5D63886594B
	const_S_U64_DIV_1E4_HI       = 11
	// bit pattern 0xABCC77118461CEFD (Kotlin's Long.MIN | 0x2BCC...).
	const_M_U64_DIV_1E8    int64 = -0x543388EE7B9E3103
	const_S_U64_DIV_1E8_HI       = 26
	const_DIVISOR_1E8      int64 = 100_000_000
)

func writeByte(p unsafe.Pointer, off int, b byte) {
	*(*byte)(unsafe.Pointer(uintptr(p) + uintptr(off))) = b
}

func readByte(p unsafe.Pointer, off int) byte {
	return *(*byte)(unsafe.Pointer(uintptr(p) + uintptr(off)))
}

func uIntToASCII(digitPrintCount, u int, ascii unsafe.Pointer, off int) {
	verify("", func() bool { return u >= 0 })
	u64ToASCII(digitPrintCount, int64(u), ascii, off)
}

// Render the low `digitPrintCount` decimal digits of `value` into `ascii`
// starting at `off`. Returns `digitPrintCount`.
func u64ToASCII(digitPrintCount int, value int64, ascii unsafe.Pointer, off int) {
	digitsRemaining := digitPrintCount
	ich := off + digitsRemaining
	t := value
	for digitsRemaining >= 8 {
		q := ushr_64_64(umulHi_64_64x64(t, const_M_U64_DIV_1E8), const_S_U64_DIV_1E8_HI)
		r := t - (q * const_DIVISOR_1E8)
		t = q
		render8DigitsBeforeIndex(r, ascii, ich)
		ich -= 8
		digitsRemaining -= 8
	}
	if digitsRemaining > 0 {
		renderTailDigitsBeforeIndex(digitsRemaining, t, ascii, ich)
	}
}

// Render the low `digitPrintCount` decimal digits of `value` into `ascii`
// starting at `off`. Returns `digitPrintCount`.
func renderU128(digitPrintCount int, value u128, ascii unsafe.Pointer, off int) {
	hi := value.dw1
	lo := value.dw0
	ich := off + digitPrintCount
	remainingDigitCount := digitPrintCount

	const mask32 int64 = 0xFFFF_FFFF

	for hi != 0 {
		q2 := ushr_64_64(umulHi_64_64x64(hi, const_M_U64_DIV_1E8), const_S_U64_DIV_1E8_HI)
		r2 := hi - (q2 * const_DIVISOR_1E8)
		s2 := (r2 << 32) | hi32_64(lo)
		q1 := ushr_64_64(umulHi_64_64x64(s2, const_M_U64_DIV_1E8), const_S_U64_DIV_1E8_HI)
		r1 := s2 - (q1 * const_DIVISOR_1E8)
		s1 := (r1 << 32) | (lo & mask32)
		q0 := ushr_64_64(umulHi_64_64x64(s1, const_M_U64_DIV_1E8), const_S_U64_DIV_1E8_HI)
		r0 := s1 - (q0 * const_DIVISOR_1E8)

		lo = (q1 << 32) + q0
		hi = q2
		render8DigitsBeforeIndex(r0, ascii, ich)
		ich -= 8
		remainingDigitCount -= 8
	}
	for remainingDigitCount >= 8 {
		q := ushr_64_64(umulHi_64_64x64(lo, const_M_U64_DIV_1E8), const_S_U64_DIV_1E8_HI)
		r := lo - (q * const_DIVISOR_1E8)
		lo = q
		render8DigitsBeforeIndex(r, ascii, ich)
		ich -= 8
		remainingDigitCount -= 8
	}
	if remainingDigitCount > 0 {
		renderTailDigitsBeforeIndex(remainingDigitCount, lo, ascii, ich)
	}
}

// Writes the 8 ASCII digits of dw < 1e8 to ascii[offMaxx-8 .. offMaxx-1]: two
// storeAscii4Digits stores.
func render8DigitsBeforeIndex(dw int64, ascii unsafe.Pointer, offMaxx int) {
	abcd := ushr_64_64(umulHi_64_64x64(dw, const_M_U64_DIV_1E4), const_S_U64_DIV_1E4_HI)
	efgh := dw - (abcd * 10000)
	storeAscii4Digits(ascii, offMaxx-8, uint64(abcd))
	storeAscii4Digits(ascii, offMaxx-4, uint64(efgh))
}

func renderTailDigitsBeforeIndex(renderDigitCount int, value int64, ascii unsafe.Pointer, offMaxx int) {
	t := value
	remainingDigitCount := renderDigitCount
	ib := offMaxx
	const zero = ascii_0

	for remainingDigitCount >= 4 {
		t0 := ushr_64_64(umulHi_64_64x64(t, const_M_U64_DIV_1E4), const_S_U64_DIV_1E4_HI)
		abcd := t - (t0 * 10000)
		t = t0
		storeAscii4Digits(ascii, ib-4, uint64(abcd))
		ib -= 4
		remainingDigitCount -= 4
	}
	for remainingDigitCount > 0 {
		divTen := ushr_64_64(t*0xCCCCCCCD, 35)
		digit := byte(t - (divTen * 10))
		ib -= 1
		writeByte(ascii, ib, zero+digit)
		t = divTen
		remainingDigitCount -= 1
	}
}
