package bps

const baseBPS int64 = 10_000

// BPS represents a fee in basis points.
type BPS int64

const (
	OneBPS  BPS = 1
	TenBPS  BPS = 10
	Hundred BPS = 100
)

// Apply calculates the fee for amount at rate basis points.
func Apply(amount int64, rate BPS) int64 {
	if amount == 0 || rate == 0 {
		return 0
	}
	product := amount * int64(rate)
	if product >= 0 {
		return product / baseBPS
	}
	return -((-product + baseBPS - 1) / baseBPS)
}

// Net returns amount minus the fee and the fee itself.
func Net(amount int64, rate BPS) (net, fee int64) {
	fee = Apply(amount, rate)
	net = amount - fee
	return
}

// GrossFromNet computes the gross amount required to end up with net after fees.
func GrossFromNet(net int64, rate BPS) (gross, fee int64) {
	if rate <= 0 {
		return net, 0
	}
	if net <= 0 {
		return net, 0
	}
	if int64(rate) >= baseBPS {
		panic("rate must be less than 100%")
	}

	denominator := baseBPS - int64(rate)
	numerator := net * baseBPS
	gross = numerator / denominator
	if numerator%denominator != 0 {
		gross++
	}

	for {
		fee = Apply(gross, rate)
		result := gross - fee
		if result < net {
			gross++
			continue
		}
		if gross > 0 {
			prev := gross - 1
			prevNet := prev - Apply(prev, rate)
			if prevNet >= net {
				gross = prev
				continue
			}
		}
		break
	}
	return
}

// Sum adds multiple rates together.
func Sum(rates ...BPS) BPS {
	var total int64
	for _, r := range rates {
		total += int64(r)
	}
	return BPS(total)
}
