package xinvoice

import (
	"strings"

	"github.com/invopop/gobl"
	cii "github.com/invopop/gobl.cii"
	"github.com/invopop/gobl.de.xinvoice/addon/xrechnung"
	"github.com/invopop/gobl.de.xinvoice/addon/zugferd"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/i18n"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/schema"
)

// Keys of the German CII formats in the GOBL convert register.
const (
	KeyXRechnungCII       cbc.Key = "cii+de-xrechnung-v3"
	KeyZUGFeRDCII         cbc.Key = "cii+de-zugferd-v2"
	KeyZUGFeRDBasicCII    cbc.Key = "cii+de-zugferd-v2+basic"
	KeyZUGFeRDExtendedCII cbc.Key = "cii+de-zugferd-v2+extended"
)

// VESIDs of the CII formats.
const (
	vesIDXRechnungCII    = "de.xrechnung:cii:3.0.2"
	vesIDZUGFeRD         = "de.zugferd:en16931:2.5.2"
	vesIDZUGFeRDBasic    = "de.zugferd:basic:2.5.2"
	vesIDZUGFeRDExtended = "de.zugferd:extended:2.5.2"
)

var ciiSchemas = []schema.ID{schema.Lookup(bill.Invoice{})}

// CIIFormatXRechnung is the gobl.cii format for XRechnung 3.0 in CII syntax.
var CIIFormatXRechnung = cii.Format{
	Key:         KeyXRechnungCII,
	Name:        i18n.NewString("CII XRechnung 3"),
	Countries:   []l10n.Code{l10n.DE},
	Import:      ciiSchemas,
	Export:      ciiSchemas,
	GuidelineID: CustomizationIDXRechnung,
	BusinessID:  ProfileIDPeppolBilling,
	Version:     cii.VersionD16B,
	Addons:      []cbc.Key{xrechnung.V3},
	VESID:       vesIDXRechnungCII,
	Attachments: true,
	ExportFuncs: []cii.ExportFunc{exportXRechnungCII},
}

// CIIFormatZUGFeRD is the gobl.cii format for the ZUGFeRD EN 16931
// (COMFORT) profile.
var CIIFormatZUGFeRD = cii.Format{
	Key:       KeyZUGFeRDCII,
	Name:      i18n.NewString("CII ZUGFeRD EN 16931"),
	Countries: []l10n.Code{l10n.DE},
	// Only the PDF container tells its documents apart from EN 16931 ones,
	// so the format is never detected and they import as EN 16931, unless
	// it is asked for by key, as when the XML was taken from a ZUGFeRD PDF.
	Import:      ciiSchemas,
	Export:      ciiSchemas,
	OnRequest:   true,
	GuidelineID: cii.GuidelineIDEN16931,
	Version:     cii.VersionD16B,
	Addons:      []cbc.Key{zugferd.V2},
	VESID:       vesIDZUGFeRD,
	ExportFuncs: []cii.ExportFunc{exportZUGFeRD},
	Attachments: true,
}

// CIIFormatZUGFeRDBasic is the gobl.cii format for the ZUGFeRD BASIC profile,
// a CIUS of EN 16931.
var CIIFormatZUGFeRDBasic = cii.Format{
	Key:         KeyZUGFeRDBasicCII,
	Name:        i18n.NewString("CII ZUGFeRD BASIC"),
	Countries:   []l10n.Code{l10n.DE},
	Import:      ciiSchemas,
	Export:      ciiSchemas,
	GuidelineID: cii.GuidelineIDEN16931 + "#compliant#urn:zugferd.de:2p0:basic",
	Version:     cii.VersionD16B,
	Addons:      []cbc.Key{zugferd.V2},
	VESID:       vesIDZUGFeRDBasic,
	ExportFuncs: []cii.ExportFunc{exportZUGFeRD},
}

// CIIFormatZUGFeRDExtended is the gobl.cii format for the ZUGFeRD EXTENDED
// profile, which allows sub-lines.
var CIIFormatZUGFeRDExtended = cii.Format{
	Key:         KeyZUGFeRDExtendedCII,
	Name:        i18n.NewString("CII ZUGFeRD EXTENDED"),
	Countries:   []l10n.Code{l10n.DE},
	Import:      ciiSchemas,
	Export:      ciiSchemas,
	GuidelineID: cii.GuidelineIDEN16931 + "#conformant#urn:zugferd.de:2p0:extended",
	Version:     cii.VersionD16B,
	Addons:      []cbc.Key{zugferd.V2},
	VESID:       vesIDZUGFeRDExtended,
	ExportFuncs: []cii.ExportFunc{exportZUGFeRD, exportSubLines},
	Attachments: true,
}

func init() {
	cii.RegisterFormats(CIIFormatXRechnung, CIIFormatZUGFeRD, CIIFormatZUGFeRDBasic, CIIFormatZUGFeRDExtended)
}

// exportZUGFeRD applies the ZUGFeRD rules to an exported invoice.
func exportZUGFeRD(_ *cii.Format, env *gobl.Envelope, doc cii.Document) error {
	inv, ok := env.Extract().(*bill.Invoice)
	out, ok2 := doc.(*cii.Invoice)
	if ok && ok2 {
		zugferdShipTo(inv, out)
	}
	return nil
}

// exportSubLines writes line breakdowns as sub-lines, which the EXTENDED
// profile allows.
func exportSubLines(_ *cii.Format, env *gobl.Envelope, doc cii.Document) error {
	inv, ok := env.Extract().(*bill.Invoice)
	out, ok2 := doc.(*cii.Invoice)
	if ok && ok2 {
		cii.ExpandGroupLines(inv, out)
	}
	return nil
}

// zugferdShipTo fills the ship-to party from the customer for rule
// BR-FX-EN-04 when the invoice gives no delivery details, as happens with
// imported invoices. Prepayment invoices (386) are left alone.
func zugferdShipTo(inv *bill.Invoice, out *cii.Invoice) {
	if inv.Delivery != nil || inv.Tax.GetExt(untdid.ExtKeyDocumentType) == "386" {
		return
	}
	if inv.Customer == nil || len(inv.Customer.Addresses) == 0 {
		return
	}
	if out.Transaction == nil || out.Transaction.Delivery == nil {
		return
	}
	out.Transaction.Delivery.Receiver = cii.NewDeliveryParty(inv.Customer)
}

// exportXRechnungCII applies the XRechnung rules to an exported invoice.
func exportXRechnungCII(_ *cii.Format, env *gobl.Envelope, doc cii.Document) error {
	inv, ok := env.Extract().(*bill.Invoice)
	out, ok2 := doc.(*cii.Invoice)
	if !ok || !ok2 || inv.Payment == nil || inv.Payment.Terms == nil || out.Transaction == nil || out.Transaction.Settlement == nil {
		return nil
	}
	notes := inv.Payment.Terms.Notes
	fixed := skontoLineBreak(notes)
	if fixed == notes {
		return nil
	}
	for _, t := range out.Transaction.Settlement.PaymentTerms {
		// The base export appends a due date's notes after ". ".
		if rest, found := strings.CutPrefix(t.Description, notes); found {
			t.Description = fixed + strings.TrimPrefix(rest, ". ")
		}
	}
	return nil
}
