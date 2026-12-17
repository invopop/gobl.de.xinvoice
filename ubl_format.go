package xinvoice

import (
	"strings"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl.de.xinvoice/addon/xrechnung"
	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/schema"
)

// KeyXRechnungUBL identifies XRechnung 3.0 in UBL syntax in the GOBL
// convert register.
const KeyXRechnungUBL cbc.Key = "ubl+de-xrechnung-v3"

// UBLFormatXRechnung is the gobl.ubl format for XRechnung 3.0 in UBL
// syntax. It is registered with gobl.ubl and the GOBL convert register
// when this package is imported.
var UBLFormatXRechnung = ubl.Format{
	Key:             KeyXRechnungUBL,
	Name:            i18n.NewString("UBL XRechnung 3"),
	Countries:       []l10n.Code{l10n.DE},
	Import:          []schema.ID{schema.Lookup(bill.Invoice{})},
	Export:          []schema.ID{schema.Lookup(bill.Invoice{})},
	CustomizationID: CustomizationIDXRechnung,
	ProfileID:       ProfileIDPeppolBilling,
	Addons:          []cbc.Key{xrechnung.V3},
	VESIDs: ubl.VESIDMapping{
		Invoice:    "de.xrechnung:ubl-invoice:3.0.2",
		CreditNote: "de.xrechnung:ubl-creditnote:3.0.2",
	},
	ExportFuncs: []ubl.ExportFunc{exportXRechnungUBL},
}

func init() {
	ubl.RegisterFormats(UBLFormatXRechnung)
}

// exportXRechnungUBL applies the XRechnung rules to an exported invoice.
func exportXRechnungUBL(_ *ubl.Format, _ *gobl.Envelope, doc ubl.Document) error {
	if out, ok := doc.(*ubl.Invoice); ok && out.PaymentTerms != nil {
		out.PaymentTerms.Note = skontoLineBreak(out.PaymentTerms.Note)
	}
	return nil
}

// skontoLineBreak adds the line break BR-DE-18 requires after a final
// Skonto line, as CRLF when the note already separates its lines with CRLF.
func skontoLineBreak(note string) string {
	lines := strings.Split(note, "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if !strings.HasPrefix(last, "#SKONTO#") || !strings.HasSuffix(last, "#") {
		return note
	}
	if strings.Contains(note, "\r\n") {
		return note + "\r\n"
	}
	return note + "\n"
}
