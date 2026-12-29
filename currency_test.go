package main

import "testing"

func TestParseCurrency(t *testing.T) {
	for _, tt := range []struct {
		input string
		want  float64
		ok    bool
	}{
		{"999.99", 999.99, true},
		{"-999.99", -999.99, true},
		{"$999.99", 999.99, true},
		{"(999.99)", -999.99, true},
		{" ($999.99) ", -999.99, true},
		{"(-999.99)", 0, false},
		{"($+999.99)", 0, false},
		{"(999.99", 0, false},
		{"()", 0, false},
		{"$refund", 0, false},
		{"refund (999.99)", 0, false},
	} {
		got, ok := parseCurrency(tt.input)
		if ok != tt.ok || (ok && got != tt.want) {
			t.Errorf("parseCurrency(%q) = %v, %v; want %v, %v", tt.input, got, ok, tt.want, tt.ok)
		}
	}
}

func TestCSVAccountingAmounts(t *testing.T) {
	txns := parseTransactionsFromCSV([]byte("01/02/2016,$999.99,purchase\n01/03/2016, ($999.99),refund\n"), -1)
	if len(txns) != 2 || txns[0].Cur != 999.99 || txns[1].Cur != -999.99 || txns[1].Desc != "refund" {
		t.Errorf("unexpected transactions: %+v", txns)
	}
}

func TestConfiguredCurrency(t *testing.T) {
	previous := *currency
	defer func() { *currency = previous }()
	*currency = "EUR"
	if got, ok := parseCurrency("(EUR 25.50)"); !ok || got != -25.50 {
		t.Errorf("got %v, %v for EUR refund", got, ok)
	}
	if _, ok := parseCurrency("$25.50"); ok {
		t.Error("accepted a different currency")
	}
}
