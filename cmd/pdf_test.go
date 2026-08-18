package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

// ── DefaultOptions ───────────────────────────────────────────────────────────

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()

	if opts.Format != "A4" {
		t.Errorf("Format par défaut = %q, attendu A4", opts.Format)
	}
	if opts.Landscape {
		t.Error("Landscape par défaut devrait être false")
	}
	if opts.Scale != 1.0 {
		t.Errorf("Scale par défaut = %v, attendu 1.0", opts.Scale)
	}
	if !opts.Background {
		t.Error("Background par défaut devrait être true")
	}
	if opts.MarginTop != 10 || opts.MarginBottom != 10 ||
		opts.MarginLeft != 10 || opts.MarginRight != 10 {
		t.Errorf("Marges par défaut devraient être 10mm, got top=%v bottom=%v left=%v right=%v",
			opts.MarginTop, opts.MarginBottom, opts.MarginLeft, opts.MarginRight)
	}
}

// ── paperSizes ───────────────────────────────────────────────────────────────

func TestPaperSizes_AllFormatsExist(t *testing.T) {
	expected := []string{"A3", "A4", "A5", "Letter", "Legal", "Tabloid"}
	for _, f := range expected {
		if _, ok := paperSizes[f]; !ok {
			t.Errorf("format %q manquant dans paperSizes", f)
		}
	}
}

func TestPaperSizes_A4Dimensions(t *testing.T) {
	a4 := paperSizes["A4"]
	// A4 portrait : largeur < hauteur
	if a4[0] >= a4[1] {
		t.Errorf("A4 portrait devrait avoir largeur < hauteur, got w=%v h=%v", a4[0], a4[1])
	}
	// Valeurs IEEE standard
	if a4[0] != 8.27 || a4[1] != 11.69 {
		t.Errorf("A4 = %v, attendu [8.27 11.69]", a4)
	}
}

func TestPaperSizes_LandscapeSwap(t *testing.T) {
	// Vérifie que le paysage inverse bien largeur et hauteur
	a4 := paperSizes["A4"]
	w, h := a4[0], a4[1]
	if w > h {
		t.Errorf("A4 portrait devrait avoir w < h avant swap")
	}
	// Simulation du swap comme dans generate()
	w, h = h, w
	if w < h {
		t.Errorf("A4 paysage devrait avoir w > h après swap, got w=%v h=%v", w, h)
	}
}

// ── mmToInch ─────────────────────────────────────────────────────────────────

func TestMmToInch(t *testing.T) {
	cases := []struct {
		mm       float64
		expected float64
	}{
		{25.4, 1.0},
		{0.0, 0.0},
		{50.8, 2.0},
		{10.0, 10.0 / 25.4},
	}

	const epsilon = 1e-9
	for _, c := range cases {
		got := mmToInch(c.mm)
		diff := got - c.expected
		if diff < -epsilon || diff > epsilon {
			t.Errorf("mmToInch(%v) = %v, attendu %v", c.mm, got, c.expected)
		}
	}
}

// ── GenerateFromFile — fichier inexistant ────────────────────────────────────

func TestGenerateFromFile_NotFound(t *testing.T) {
	opts := DefaultOptions()
	opts.Output = filepath.Join(t.TempDir(), "output.pdf")

	err := GenerateFromFile("/tmp/fichier-inexistant-xyz-12345.html", opts)
	if err == nil {
		t.Error("GenerateFromFile avec un fichier inexistant devrait retourner une erreur")
	}
}

// ── GenerateFromFile — format invalide ───────────────────────────────────────

func TestGenerateFromFile_InvalidFormat(t *testing.T) {
	dir := t.TempDir()
	htmlFile := filepath.Join(dir, "test.html")

	if err := os.WriteFile(htmlFile, []byte("<h1>Test</h1>"), 0644); err != nil {
		t.Fatalf("impossible de créer le fichier HTML : %v", err)
	}

	opts := DefaultOptions()
	opts.Format = "FORMAT_INCONNU"
	opts.Output = filepath.Join(dir, "output.pdf")

	err := GenerateFromFile(htmlFile, opts)
	if err == nil {
		t.Error("GenerateFromFile avec un format invalide devrait retourner une erreur")
	}
}

// ── GenerateFromHTML — robustesse encodage ───────────────────────────────────
// Vérifie que GenerateFromHTML ne panique pas sur du HTML vide ou spécial
// (sans lancer Chrome — on teste uniquement la logique d'entrée)

func TestGenerateFromHTML_EmptyString(t *testing.T) {
	opts := DefaultOptions()
	opts.Output = filepath.Join(t.TempDir(), "output.pdf")
	// Pas de panique attendu, juste une erreur propre (Chrome absent en CI)
	_ = GenerateFromHTML("", opts)
}

func TestGenerateFromHTML_SpecialChars(t *testing.T) {
	opts := DefaultOptions()
	opts.Output = filepath.Join(t.TempDir(), "output.pdf")
	// HTML avec caractères spéciaux — l'encodage base64 doit les gérer
	_ = GenerateFromHTML("<html><body>Spécial: é à ü ñ 中文 🎉</body></html>", opts)
}

// ── Tests d'intégration (nécessitent Chromium) ───────────────────────────────
// Activés uniquement avec : HTMLPDF_INTEGRATION=1 go test ./...

func TestIntegration_FileToHTML(t *testing.T) {
	if os.Getenv("HTMLPDF_INTEGRATION") == "" {
		t.Skip("skipped — définir HTMLPDF_INTEGRATION=1 pour activer")
	}

	dir := t.TempDir()
	htmlPath := filepath.Join(dir, "test.html")
	pdfPath := filepath.Join(dir, "output.pdf")

	html := `<!DOCTYPE html>
<html><head><meta charset="UTF-8"></head>
<body><h1>Test intégration htmlpdf</h1><p>Généré automatiquement.</p></body>
</html>`

	if err := os.WriteFile(htmlPath, []byte(html), 0644); err != nil {
		t.Fatalf("écriture HTML : %v", err)
	}

	opts := DefaultOptions()
	opts.Output = pdfPath

	if err := GenerateFromFile(htmlPath, opts); err != nil {
		t.Fatalf("GenerateFromFile : %v", err)
	}

	// Vérifie que le fichier existe et a une taille raisonnable
	info, err := os.Stat(pdfPath)
	if err != nil {
		t.Fatalf("PDF non créé : %v", err)
	}
	if info.Size() < 1000 {
		t.Errorf("PDF trop petit (%d octets), probablement vide", info.Size())
	}

	// Vérifie la signature PDF (%PDF-)
	f, err := os.Open(pdfPath)
	if err != nil {
		t.Fatalf("impossible d'ouvrir le PDF : %v", err)
	}
	defer f.Close()

	sig := make([]byte, 5)
	if _, err := f.Read(sig); err != nil || string(sig) != "%PDF-" {
		t.Errorf("signature PDF invalide : %q (attendu %%PDF-)", string(sig))
	}
}

func TestIntegration_HTMLString(t *testing.T) {
	if os.Getenv("HTMLPDF_INTEGRATION") == "" {
		t.Skip("skipped — définir HTMLPDF_INTEGRATION=1 pour activer")
	}

	dir := t.TempDir()
	pdfPath := filepath.Join(dir, "output.pdf")
	opts := DefaultOptions()
	opts.Output = pdfPath

	html := `<html><body>
<h1 style="color:red">Test HTML brut</h1>
<p style="font-family:Arial">Caractères : é à ü ñ</p>
</body></html>`

	if err := GenerateFromHTML(html, opts); err != nil {
		t.Fatalf("GenerateFromHTML : %v", err)
	}

	if _, err := os.Stat(pdfPath); err != nil {
		t.Fatalf("PDF non créé : %v", err)
	}
}

func TestIntegration_LandscapeA3(t *testing.T) {
	if os.Getenv("HTMLPDF_INTEGRATION") == "" {
		t.Skip("skipped — définir HTMLPDF_INTEGRATION=1 pour activer")
	}

	dir := t.TempDir()
	pdfPath := filepath.Join(dir, "landscape.pdf")
	opts := DefaultOptions()
	opts.Output = pdfPath
	opts.Format = "A3"
	opts.Landscape = true

	if err := GenerateFromHTML("<h1>A3 Paysage</h1>", opts); err != nil {
		t.Fatalf("GenerateFromHTML A3 paysage : %v", err)
	}

	if _, err := os.Stat(pdfPath); err != nil {
		t.Fatalf("PDF A3 paysage non créé : %v", err)
	}
}