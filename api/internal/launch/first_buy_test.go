package launch

import (
	"testing"
	"time"
)

func TestShortOfFunds(t *testing.T) {
	for log, want := range map[string]bool{
		"Program log: Error: insufficient funds":     true,
		"Transfer: insufficient lamports 5, need 10": true,
		"Program log: AnchorError: ExceededSlippage": false,
	} {
		if shortOfFunds([]string{"Program log: Instruction: Swap2", log}) != want {
			t.Fatal(log)
		}
	}
}

func TestReceiptTurns(t *testing.T) {
	var c receiptCache
	for i := range 4 {
		wait := c.turn()
		if most := time.Duration(i) * receiptGap; wait > most || wait < most-50*time.Millisecond {
			t.Fatal(i, wait)
		}
	}
}
