package cmd

import (
	"testing"
)

// ── ensurePDFExtension ───────────────────────────────────────────────────────

func TestEnsurePDFExtension(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"output", "output.pdf"},
		{"output.pdf", "output.pdf"},
		{"output.PDF", "output.PDF"},           // déjà en majuscule → inchangé
		{"path/to/file", "path/to/file.pdf"},
		{"report.html", "report.html.pdf"},     // extension .html ≠ .pdf → ajout
	}

	for _, c := range cases {
		got := ensurePDFExtension(c.input)
		if got != c.expected {
			t.Errorf("ensurePDFExtension(%q) = %q, want %q", c.input, got, c.expected)
		}
	}
}

// ── defaultOutputName ────────────────────────────────────────────────────────

func TestDefaultOutputName(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"invoice.html", "invoice.pdf"},
		{"./path/report.html", "report.pdf"},
		{"/abs/path/contract.htm", "contract.pdf"},
		{"noextension", "noextension.pdf"},
		{".", "output.pdf"}, // cas dégénéré
	}

	for _, c := range cases {
		got := defaultOutputName(c.input)
		if got != c.expected {
			t.Errorf("defaultOutputName(%q) = %q, want %q", c.input, got, c.expected)
		}
	}
}

// ── absolutePath ─────────────────────────────────────────────────────────────

func TestAbsolutePath(t *testing.T) {
	got, err := absolutePath(".")
	if err != nil {
		t.Fatalf("absolutePath('.') a retourné une erreur : %v", err)
	}
	if got == "" {
		t.Error("absolutePath('.') a retourné une chaîne vide")
	}
	if got[0] != '/' {
		t.Errorf("absolutePath('.') = %q, attendu un chemin absolu commençant par '/'", got)
	}
}