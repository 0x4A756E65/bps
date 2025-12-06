package main

import (
	"fmt"

	"github.com/0x4A756E65/bps"
)

func main() {
	amount := int64(10_000) // 100.00 units
	rate := bps.BPS(25)     // 25 bps = 0.25%

	fee := bps.Apply(amount, rate)
	fmt.Printf("apply: amount=%d rate=%d -> fee=%d\n", amount, rate, fee)

	net, fee := bps.Net(amount, rate)
	fmt.Printf("net: gross=%d rate=%d -> net=%d fee=%d\n", amount, rate, net, fee)

	gross, fee := bps.GrossFromNet(10_000, rate)
	fmt.Printf("gross from net: net=%d rate=%d -> gross=%d fee=%d\n", 10_000, rate, gross, fee)

	layered := bps.Sum(15, 10, 5)
	net, fee = bps.Net(amount, layered)
	fmt.Printf("layered net: gross=%d rate=%d -> net=%d fee=%d\n", amount, layered, net, fee)
}
