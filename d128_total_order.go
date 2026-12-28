// SPDX-FileCopyrightText: 2026 MiguelDecimal128
// SPDX-License-Identifier: MIT

// IEEE 754 Section 5.10 totalOrder, and totalOrderMag on |x| and |y|. Ordering (least
// to greatest):
//   -qNaN < -sNaN < -Inf < -finite < -0 < +0 < +finite < +Inf < +sNaN < +qNaN
// Within a finite cohort: for positives, smaller exponent comes first (1.0 < 1.00);
// for negatives, larger exponent comes first (-1.00 < -1.0). NaNs are ordered by
// payload (sign-adjusted).

package decimal128

// d128_isTotallyOrdered returns `true` iff `x` totalOrders before-or-equal-to `other`.
func d128_isTotallyOrdered(x, other d128) bool {
	return d128_cmpTotal(x, other) <= 0
}

// d128_isTotallyOrderedMag returns `true` iff `|x|` totalOrders before-or-equal-to `|other|`.
func d128_isTotallyOrderedMag(x, other d128) bool {
	return d128_cmpTotalMag(x, other) <= 0
}

// Internal: returns negative / 0 / positive, like memcmp.
func d128_cmpTotal(x, y d128) int {
	xSignMask := d128_signMask(x) // 0 or -1
	ySignMask := d128_signMask(y)
	if xSignMask != ySignMask {
		// x negative, y non-negative -> x first (-1)
		// x non-negative, y negative -> y first (+1)
		return (xSignMask << 1) + 1
	}
	cmpMag := d128_cmpTotalMag(x, y)
	return negateForSign(cmpMag, xSignMask)
}

func d128_cmpTotalMag(x, y d128) int {
	xNaN := d128_isNaN(x)
	yNaN := d128_isNaN(y)
	if !xNaN && !yNaN {
		return cmpTotalMagNotNaN(x, y)
	}
	return cmpTotalMagNaN(x, y, xNaN, yNaN)
}

func cmpTotalMagNotNaN(x, y d128) int {
	if d128_isFiniteNonzero(x) && d128_isFiniteNonzero(y) {
		return cmpTotalMagFnzFnz(x, y)
	}
	// INF beats everything else in magnitude.
	if d128_isInfinite(x) {
		return int(boolToInt64(!d128_isInfinite(y)))
	}
	if d128_isInfinite(y) {
		return -1
	}
	// No INF, no NaN. Remaining: FNZ vs ZER, ZER vs FNZ, ZER vs ZER.
	// FNZ has greater magnitude than ZER.
	if d128_isFiniteNonzero(x) {
		return 1
	}
	if d128_isFiniteNonzero(y) {
		return -1
	}
	// both ZER (possibly distinct cohorts)
	verify("", func() bool { return d128_isZero(x) && d128_isZero(y) })
	return cmpInt(d128_qExp(x), d128_qExp(y))
}

func cmpTotalMagFnzFnz(x, y d128) int {
	cmpMag := cmpMagFnzFnz(x, y)
	cmpExp := cmpInt(d128_qExp(x), d128_qExp(y))
	// If magnitudes are equal (same cohort), tie-break on exponent.
	// Branchless: build mask = -1 iff cmpMag == 0, else 0.
	cmpMagIsZeroMask := ^(cmpMag | -cmpMag) >> 63
	return cmpMag | (cmpExp & cmpMagIsZeroMask)
}

func cmpTotalMagNaN(x, y d128, xNaN, yNaN bool) int {
	verify("", func() bool { return xNaN || yNaN })
	if !xNaN {
		return -1 // non-NaN < NaN in magnitude
	}
	if !yNaN {
		return 1
	}
	// Both NaN. sNaN sorts after qNaN in the positive half (larger magnitude).
	xSNAN := d128_isSignaling(x)
	ySNAN := d128_isSignaling(y)
	if xSNAN != ySNAN {
		if xSNAN {
			return -1
		}
		return 1
	}
	// Same NaN kind: order by payload.
	xPayload := d128_nanPayload(x)
	yPayload := d128_nanPayload(y)
	return cmp_int_128x128(xPayload.dw0, xPayload.dw1, yPayload.dw0, yPayload.dw1)
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// (cmp ^ signMask) - signMask: cmp when signMask == 0, -cmp when signMask ==
// -1.
func negateForSign(cmp, signMask int) int {
	return (cmp ^ signMask) - signMask
}
