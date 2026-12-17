package skald

import (
	"embed"

	"github.com/jung-kurt/gofpdf"
)

//go:embed fonts/DejaVuSans.ttf fonts/DejaVuSans-Bold.ttf
var fontFS embed.FS

const pdfFont = "DejaVu"

func registerPDFFonts(pdf *gofpdf.Fpdf) error {
	regular, err := fontFS.ReadFile("fonts/DejaVuSans.ttf")
	if err != nil {
		return err
	}
	bold, err := fontFS.ReadFile("fonts/DejaVuSans-Bold.ttf")
	if err != nil {
		return err
	}
	pdf.AddUTF8FontFromBytes(pdfFont, "", regular)
	pdf.AddUTF8FontFromBytes(pdfFont, "B", bold)
	return nil
}

func setPDFFont(pdf *gofpdf.Fpdf, style string, size float64) {
	pdf.SetFont(pdfFont, style, size)
}
