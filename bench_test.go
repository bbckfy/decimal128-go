// SPDX-FileCopyrightText: 2026 MiguelDecimal128
// SPDX-License-Identifier: MIT

package decimal128

import "testing"

// Performance baseline for the Go port, established through the public API (the
// surface users actually call). Inputs are prepared outside the timed loop
// (kernel-only framing, the analog of the C harness's bridge.hpp), and each loop
// body returns into a package sink so nothing is optimised away.
//
// Add/sub alignment bands follow the BenchmarkMatrix.md taxonomy (SQ/NQ/OQ/FQ):
//   SQ — same qExp           (Δ=0, no coefficient alignment)
//   NQ — near qExp, no round (small shift, narrow operands, result fits 34 digits)
//   OQ — overlapping qExp    (wide operands + small gap ⇒ align + round)
//   FQ — far qExp            (full shift / one operand swamped)
//
// Run: go test -bench=. -benchmem -run='^$'

var (
	benchSink   Decimal128
	benchBool   bool
	benchInt    int64
	benchStr    string
	benchCmp    Comparison
	benchHi     uint64
	benchLo     uint64
	benchFinRow []AmortizationRow
)

// representative operands per alignment band.
var (
	benchA   = MustParse("12345.67890123456789012345678901234")
	benchB   = MustParse("98765.43210987654321098765432109876")
	benchSQa = MustParse("123456.789") // SQ: same qExp (both 10^-3)
	benchSQb = MustParse("987654.321") //
	benchNQa = MustParse("12345.678")  // NQ: near qExp, narrow ⇒ no rounding
	benchNQb = MustParse("9876.54321") //   (gap 2, ~8-9 digits, result fits 34)
	// OQ: two 34-digit coefficients an exponent-gap of 4 apart ⇒ the aligned sum
	// is ~38 digits and must round (trim 4), with the smaller operand overlapping.
	benchOQa = MustParse("1234567890123456789012345678901234")    // 34 digits, exp 0
	benchOQb = MustParse("9876543210987654321098765432109876E-4") // 34 digits, exp -4
	benchFQa = MustParse("1.23456789E+30")                        // FQ: far apart in magnitude
	benchFQb = MustParse("9.87654321E-30")                        //   (gap 60 ⇒ swamped)
	benchPos = MustParse("2.5")
	benchBig = MustParse("123456789.987654321")
	// FMA regime operands (self = addend = receiver; product = lhs*rhs):
	//   gen : self=2.5 (benchPos), lhs=A34 (benchA), rhs=B34 (benchB) — wide q256res path
	//   wide: self=1E20,           lhs=A34,          rhs=B34          — fits-128 fast path
	//   near: self=A34 (benchA),   lhs=12345.678,    rhs=9876.54321   — small align gap
	benchFmaWideSelf = MustParse("1E20")
	benchFmaNearL    = MustParse("12345.678")
	benchFmaNearR    = MustParse("9876.54321")
)

func BenchmarkAdd(b *testing.B) {
	b.Run("SQ", func(b *testing.B) {
		for b.Loop() {
			benchSink = benchSQa.Add(benchSQb)
		}
	})
	b.Run("NQ", func(b *testing.B) {
		for b.Loop() {
			benchSink = benchNQa.Add(benchNQb)
		}
	})
	b.Run("OQ", func(b *testing.B) {
		for b.Loop() {
			benchSink = benchOQa.Add(benchOQb)
		}
	})
	b.Run("FQ", func(b *testing.B) {
		for b.Loop() {
			benchSink = benchFQa.Add(benchFQb)
		}
	})
}

func BenchmarkSub(b *testing.B) {
	b.Run("SQ", func(b *testing.B) {
		for b.Loop() {
			benchSink = benchSQa.Sub(benchSQb)
		}
	})
	b.Run("NQ", func(b *testing.B) {
		for b.Loop() {
			benchSink = benchNQa.Sub(benchNQb)
		}
	})
	b.Run("OQ", func(b *testing.B) {
		for b.Loop() {
			benchSink = benchOQa.Sub(benchOQb)
		}
	})
	b.Run("FQ", func(b *testing.B) {
		for b.Loop() {
			benchSink = benchFQa.Sub(benchFQb)
		}
	})
}

func BenchmarkMul(b *testing.B) {
	for b.Loop() {
		benchSink = benchA.Mul(benchB)
	}
}

func BenchmarkQuo(b *testing.B) {
	for b.Loop() {
		benchSink = benchA.Quo(benchB)
	}
}

// PT measurement: non-PT small divisor vs power-of-ten divisor (two encodings).
var (
	benchCDb  = MustParse("98.76") // non-PT general small divisor
	benchPTb  = MustParse("1000")  // power of ten, Cy=1000 (m=3 + strip)
	benchPT1b = MustParse("1E3")   // power of ten, Cy=1 (m=0, trivial)
)

func BenchmarkQuoCD(b *testing.B) {
	for b.Loop() {
		benchSink = benchA.Quo(benchCDb)
	}
}
func BenchmarkQuoPT(b *testing.B) {
	for b.Loop() {
		benchSink = benchA.Quo(benchPTb)
	}
}
func BenchmarkQuoPT1(b *testing.B) {
	for b.Loop() {
		benchSink = benchA.Quo(benchPT1b)
	}
}

// FMA regimes (self = addend/receiver; product = lhs*rhs), per BenchmarkMatrix.md.
func BenchmarkFMAgen(b *testing.B) {
	for b.Loop() {
		benchSink = benchPos.FMA(benchA, benchB)
	}
}
func BenchmarkFMAwide(b *testing.B) {
	for b.Loop() {
		benchSink = benchFmaWideSelf.FMA(benchA, benchB)
	}
}
func BenchmarkFMAnear(b *testing.B) {
	for b.Loop() {
		benchSink = benchA.FMA(benchFmaNearL, benchFmaNearR)
	}
}

func BenchmarkSqrt(b *testing.B) {
	for b.Loop() {
		benchSink = benchBig.Sqrt()
	}
}

func BenchmarkAbs(b *testing.B) {
	for b.Loop() {
		benchSink = benchB.Abs()
	}
}

func BenchmarkCompare(b *testing.B) {
	for b.Loop() {
		benchCmp = benchA.ComparePartial(benchB)
	}
}

func BenchmarkEqual(b *testing.B) {
	for b.Loop() {
		benchBool = benchA.Equal(benchB)
	}
}

func BenchmarkTotalOrder(b *testing.B) {
	for b.Loop() {
		benchCmp = benchA.TotalOrder(benchB)
	}
}

func BenchmarkExp(b *testing.B) {
	for b.Loop() {
		benchSink = benchPos.Exp()
	}
}

func BenchmarkLn(b *testing.B) {
	for b.Loop() {
		benchSink = benchBig.Log()
	}
}

func BenchmarkLog10(b *testing.B) {
	for b.Loop() {
		benchSink = benchBig.Log10()
	}
}

func BenchmarkPow(b *testing.B) {
	for b.Loop() {
		benchSink = benchPos.Pow(benchPos)
	}
}

func BenchmarkPowInt(b *testing.B) {
	for b.Loop() {
		benchSink = benchPos.Pown(20)
	}
}

func BenchmarkRoot(b *testing.B) {
	for b.Loop() {
		benchSink = benchBig.Rootn(3)
	}
}

func BenchmarkParse(b *testing.B) {
	for b.Loop() {
		benchSink = ParseOrNaN("12345.67890123456789012345678901234")
	}
}

func BenchmarkString(b *testing.B) {
	for b.Loop() {
		benchStr = benchA.String()
	}
}

// 8-digit path values (a coefficient below 10^8, exponent -6 to 0), as telco prints them.
var bench8Digits = [8]Decimal128{
	MustParse("0.29"), MustParse("1.07"), MustParse("12.34"), MustParse("0.05"),
	MustParse("-3.10"), MustParse("1234"), MustParse("0.000123"), MustParse("98765.43"),
}

func BenchmarkString8Digits(b *testing.B) {
	i := 0
	for b.Loop() {
		benchStr = bench8Digits[i&7].String()
		i++
	}
}

func BenchmarkAppend8Digits(b *testing.B) {
	buf := make([]byte, 0, 128)
	i := 0
	for b.Loop() {
		buf = bench8Digits[i&7].Append(buf[:0], StyleAutomatic)
		i++
	}
	benchStr = string(buf)
}

func BenchmarkToInt64(b *testing.B) {
	for b.Loop() {
		benchInt = TowardZero.ToInt64(benchBig)
	}
}

func BenchmarkBIDEncode(b *testing.B) {
	for b.Loop() {
		benchHi, benchLo = benchA.BID128()
	}
}

func BenchmarkBIDDecode(b *testing.B) {
	hi, lo := benchA.BID128()
	b.ResetTimer()
	for b.Loop() {
		benchSink = FromBID128(hi, lo)
	}
}

func BenchmarkDPDEncode(b *testing.B) {
	for b.Loop() {
		benchHi, benchLo = benchA.DPD128()
	}
}

func BenchmarkDPDDecode(b *testing.B) {
	hi, lo := benchA.DPD128()
	b.ResetTimer()
	for b.Loop() {
		benchSink = FromDPD128(hi, lo)
	}
}

func BenchmarkRoundToIntegral(b *testing.B) {
	for b.Loop() {
		benchSink = benchA.RoundToIntegral()
	}
}

func BenchmarkQuantize(b *testing.B) {
	q := MustParse("1.00")
	b.ResetTimer()
	for b.Loop() {
		benchSink = benchA.Quantize(q)
	}
}

func BenchmarkContextAdd(b *testing.B) {
	ctx := NewContext()
	b.ResetTimer()
	for b.Loop() {
		benchSink = ctx.Add(benchSQa, benchSQb)
	}
}

func BenchmarkFinanceMortgage(b *testing.B) {
	p := MustParse("200000")
	r := MustParse("0.005")
	b.ResetTimer()
	for b.Loop() {
		benchSink = Finance.MortgagePayment(p, r, 360)
	}
}

func BenchmarkFinanceNPV(b *testing.B) {
	rate := MustParse("0.10")
	flows := []Decimal128{MustParse("-1000"), MustParse("400"), MustParse("500"), MustParse("400")}
	b.ResetTimer()
	for b.Loop() {
		benchSink = Finance.NPV(rate, flows)
	}
}

func BenchmarkFinanceAmortization(b *testing.B) {
	p := MustParse("200000")
	r := MustParse("0.005")
	b.ResetTimer()
	for b.Loop() {
		benchFinRow = Finance.AmortizationSchedule(p, r, 360)
	}
}

// One-word values past the 8-digit path: nine digits, a coefficient of 10^8 or more with
// a point, and exponent forms.
var benchPastDigitPaths = [8]Decimal128{
	MustParse("123456789"), MustParse("1234567890.12"), MustParse("12345678901234.5678"), MustParse("0.0000001234"),
	MustParse("1E+10"), MustParse("-987654321"), MustParse("100000000.5"), MustParse("1.5E-9"),
}

func BenchmarkStringPastDigitPaths(b *testing.B) {
	i := 0
	for b.Loop() {
		benchStr = benchPastDigitPaths[i&7].String()
		i++
	}
}

func BenchmarkAppendPastDigitPaths(b *testing.B) {
	buf := make([]byte, 0, 128)
	i := 0
	for b.Loop() {
		buf = benchPastDigitPaths[i&7].Append(buf[:0], StyleAutomatic)
		i++
	}
	benchStr = string(buf)
}

// The rows of decimal128-c's d128_format microbenchmark, same values.
var benchFormatRows = []struct{ name, text string }{
	{"int7", "7"}, {"int5digit", "57628"}, {"int8digit", "12345678"},
	{"int12digit", "123456789012"}, {"2decimals", "576.28"}, {"6decimals", "0.123456"},
	{"qExp-7", "0.0000001"}, {"12digits.2", "1234567890.12"}, {"exponential", "1.23E+200"},
	{"34digits", "1234567890123456789012.345678901234"},
}

func BenchmarkFormatAppend(b *testing.B) {
	for _, row := range benchFormatRows {
		v := MustParse(row.text)
		b.Run(row.name, func(b *testing.B) {
			buf := make([]byte, 0, 128)
			for b.Loop() {
				buf = v.Append(buf[:0], StyleAutomatic)
			}
			benchStr = string(buf)
		})
	}
}

func BenchmarkFormatString(b *testing.B) {
	for _, row := range benchFormatRows {
		v := MustParse(row.text)
		b.Run(row.name, func(b *testing.B) {
			for b.Loop() {
				benchStr = v.String()
			}
		})
	}
}
