package bps

import "testing"

func TestApply(t *testing.T) {
    tests := []struct {
        name   string
        amount int64
        rate   BPS
        want   int64
    }{
        {"zero amount", 0, 25, 0},
        {"zero rate", 1000, 0, 0},
        {"basic", 10_000, 25, 25},
        {"rounds down", 101, 100, 1},
        {"negative amount", -10_000, 25, -25},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := Apply(tt.amount, tt.rate)
            if got != tt.want {
                t.Fatalf("Apply(%d,%d)=%d want %d", tt.amount, tt.rate, got, tt.want)
            }
        })
    }
}

func TestNet(t *testing.T) {
    net, fee := Net(10_000, 25)
    if net != 9_975 || fee != 25 {
        t.Fatalf("Net failed got net=%d fee=%d", net, fee)
    }

    net, fee = Net(-10_000, 25)
    if net != -9_975 || fee != -25 {
        t.Fatalf("Net negative got net=%d fee=%d", net, fee)
    }
}

func TestGrossFromNet(t *testing.T) {
    tests := []struct {
        name string
        net  int64
        rate BPS
        want int64
    }{
        {"basic", 10_000, 25, 10_025},
        {"zero rate", 10_000, 0, 10_000},
        {"zero net", 0, 25, 0},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            gross, fee := GrossFromNet(tt.net, tt.rate)
            if gross != tt.want {
                t.Fatalf("gross=%d want %d", gross, tt.want)
            }
            if tt.rate > 0 && tt.net > 0 {
                netAmount := gross - fee
                if netAmount < tt.net {
                    t.Fatalf("net amount %d less than desired %d", netAmount, tt.net)
                }
            }
        })
    }
}

func TestGrossFromNetPanic(t *testing.T) {
    defer func() {
        if r := recover(); r == nil {
            t.Fatalf("expected panic")
        }
    }()
    GrossFromNet(1, BPS(baseBPS))
}

func TestSum(t *testing.T) {
    got := Sum(15, 10, 5)
    if got != 30 {
        t.Fatalf("Sum= %d want 30", got)
    }
}
