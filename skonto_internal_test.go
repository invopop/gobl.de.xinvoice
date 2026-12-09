package xinvoice

import (
	"testing"

	cii "github.com/invopop/gobl.cii"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/pay"
	"github.com/stretchr/testify/assert"
)

const (
	skonto10 = "#SKONTO#TAGE=10#PROZENT=3.00#BASISBETRAG=1043.40#"
	skonto30 = "#SKONTO#TAGE=30#PROZENT=2.00#"
)

func TestSkontoNote(t *testing.T) {
	cases := []struct {
		name string
		note string
		want string
	}{
		{"two Skonto lines", skonto10 + "\r\n" + skonto30, skonto10 + "\r\n" + skonto30 + "\n"},
		{"one Skonto line", skonto30, skonto30 + "\n"},
		{"text after the Skonto lines", skonto10 + "\r\nZahlbar in 60 Tagen.", skonto10 + "\r\nZahlbar in 60 Tagen."},
		{"line break already there", skonto30 + "\n", skonto30 + "\n"},
		{"no Skonto", "Zahlbar in 30 Tagen.", "Zahlbar in 30 Tagen."},
		{"lower case is not Skonto", "#skonto#tage=10#prozent=3.00#", "#skonto#tage=10#prozent=3.00#"},
		{"empty", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, skontoNote(c.note))
		})
	}
}

func TestSkontoCII(t *testing.T) {
	invoice := func(notes string) *bill.Invoice {
		return &bill.Invoice{Payment: &bill.PaymentDetails{Terms: &pay.Terms{Notes: notes}}}
	}
	document := func(descriptions ...string) *cii.Invoice {
		out := &cii.Invoice{Transaction: &cii.Transaction{Settlement: &cii.Settlement{}}}
		for _, d := range descriptions {
			out.Transaction.Settlement.PaymentTerms = append(out.Transaction.Settlement.PaymentTerms, &cii.Terms{Description: d})
		}
		return out
	}

	t.Run("the notes alone", func(t *testing.T) {
		out := document(skonto30)
		skontoCII(invoice(skonto30), out)
		assert.Equal(t, skonto30+"\n", out.Transaction.Settlement.PaymentTerms[0].Description)
	})

	t.Run("the notes joined to a due date's notes", func(t *testing.T) {
		out := document(skonto30 + ". Zahlbar in 60 Tagen")
		skontoCII(invoice(skonto30), out)
		assert.Equal(t, skonto30+"\nZahlbar in 60 Tagen", out.Transaction.Settlement.PaymentTerms[0].Description)
	})

	t.Run("no Skonto", func(t *testing.T) {
		out := document("Zahlbar in 30 Tagen. Bis zum 1. Juli")
		skontoCII(invoice("Zahlbar in 30 Tagen"), out)
		assert.Equal(t, "Zahlbar in 30 Tagen. Bis zum 1. Juli", out.Transaction.Settlement.PaymentTerms[0].Description)
	})

	t.Run("no payment terms", func(t *testing.T) {
		out := document()
		assert.NotPanics(t, func() { skontoCII(&bill.Invoice{}, out) })
		assert.NotPanics(t, func() { skontoCII(invoice(skonto30), &cii.Invoice{}) })
	})
}
