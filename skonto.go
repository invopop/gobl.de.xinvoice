package xinvoice

import (
	"regexp"
	"strings"

	"github.com/invopop/gobl"
	cii "github.com/invopop/gobl.cii"
	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
)

// skontoLine matches one Skonto line of the payment terms (BT-20), as the
// KoSIT XRechnung rules define it (XR-SKONTO-REGEX).
var skontoLine = regexp.MustCompile(`^#SKONTO#TAGE=[0-9]+#PROZENT=[0-9]+\.[0-9]{2}(#BASISBETRAG=-?[0-9]+\.[0-9]{2})?#$`)

var lineBreak = regexp.MustCompile(`\r?\n`)

// endsWithSkonto reports whether the last line of the text is a Skonto line.
func endsWithSkonto(text string) bool {
	lines := lineBreak.Split(text, -1)
	return skontoLine.MatchString(strings.TrimSpace(lines[len(lines)-1]))
}

// skontoNote adds the line break that BR-DE-18 requires after a final
// Skonto line.
func skontoNote(note string) string {
	if endsWithSkonto(note) {
		return note + "\n"
	}
	return note
}

// skontoUBL applies skontoNote to the payment terms note.
func skontoUBL(out *ubl.Invoice) {
	if out.PaymentTerms != nil {
		out.PaymentTerms.Note = skontoNote(out.PaymentTerms.Note)
	}
}

// skontoCII adds the line break after the payment terms notes in each
// payment terms description, also where the base export joined a due
// date's notes to them with ". ".
func skontoCII(inv *bill.Invoice, out *cii.Invoice) {
	if inv.Payment == nil || inv.Payment.Terms == nil || out.Transaction == nil || out.Transaction.Settlement == nil {
		return
	}
	notes := inv.Payment.Terms.Notes
	if !endsWithSkonto(notes) {
		return
	}
	for _, t := range out.Transaction.Settlement.PaymentTerms {
		switch {
		case t == nil:
		case t.Description == notes:
			t.Description = notes + "\n"
		case strings.HasPrefix(t.Description, notes+". "):
			t.Description = notes + "\n" + strings.TrimPrefix(t.Description, notes+". ")
		}
	}
}

// exportSkontoUBL applies the BR-DE-18 line break to an exported invoice.
func exportSkontoUBL(_ *ubl.Format, _ *gobl.Envelope, doc ubl.Document) error {
	if out, ok := doc.(*ubl.Invoice); ok {
		skontoUBL(out)
	}
	return nil
}

// exportSkontoCII applies the BR-DE-18 line break to an exported invoice.
func exportSkontoCII(_ *cii.Format, env *gobl.Envelope, doc cii.Document) error {
	inv, ok := env.Extract().(*bill.Invoice)
	out, ok2 := doc.(*cii.Invoice)
	if ok && ok2 {
		skontoCII(inv, out)
	}
	return nil
}
