package cmd

import (
	"encoding/base64"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

// PDFOptions regroupe tous les paramètres de génération PDF
type PDFOptions struct {
	Output       string
	Format       string        // A4, A3, A5, Letter, Legal, Tabloid
	Landscape    bool
	MarginTop    float64       // en mm
	MarginBottom float64       // en mm
	MarginLeft   float64       // en mm
	MarginRight  float64       // en mm
	Scale        float64       // 0.1 – 2.0
	WaitDelay    time.Duration // délai supplémentaire après chargement
	Background   bool          // imprimer les arrière-plans colorés
	HeaderHTML   string        // HTML du header (optionnel)
	FooterHTML   string        // HTML du footer (optionnel)
	Timeout      time.Duration // timeout global
}

// DefaultOptions retourne des options par défaut raisonnables
func DefaultOptions() PDFOptions {
	return PDFOptions{
		Format:       "A4",
		Landscape:    false,
		MarginTop:    10,
		MarginBottom: 10,
		MarginLeft:   10,
		MarginRight:  10,
		Scale:        1.0,
		Background:   true,
		Timeout:      60 * time.Second,
	}
}

// paperSizes contient les dimensions en pouces (largeur, hauteur) par format
var paperSizes = map[string][2]float64{
	"A3":      {11.69, 16.54},
	"A4":      {8.27, 11.69},
	"A5":      {5.83, 8.27},
	"Letter":  {8.5, 11.0},
	"Legal":   {8.5, 14.0},
	"Tabloid": {11.0, 17.0},
}

// mmToInch convertit des millimètres en pouces
func mmToInch(mm float64) float64 {
	return mm / 25.4
}

// GenerateFromURL génère un PDF depuis une URL distante
func GenerateFromURL(url string, opts PDFOptions) error {
	return generate(url, opts)
}

// GenerateFromFile génère un PDF depuis un fichier HTML local
func GenerateFromFile(path string, opts PDFOptions) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("fichier introuvable : %s", path)
	}
	abs, err := absolutePath(path)
	if err != nil {
		return err
	}
	return generate("file://"+abs, opts)
}

// GenerateFromHTML génère un PDF depuis une chaîne HTML brute
func GenerateFromHTML(html string, opts PDFOptions) error {
	encoded := base64.StdEncoding.EncodeToString([]byte(html))
	return generate("data:text/html;base64,"+encoded, opts)
}

// generate est le cœur du programme :
// lance Chromium via go-rod, navigue vers targetURL et exporte en PDF
func generate(targetURL string, opts PDFOptions) error {
	// Validation du format de page
	size, ok := paperSizes[opts.Format]
	if !ok {
		return fmt.Errorf("format inconnu : %s (supportés : A3, A4, A5, Letter, Legal, Tabloid)", opts.Format)
	}

	width, height := size[0], size[1]
	if opts.Landscape {
		width, height = height, width
	}

	scale := math.Max(0.1, math.Min(opts.Scale, 2.0))

	// ── Lancement de Chromium ─────────────────────────────────────────────
	// go-rod télécharge Chromium automatiquement au premier lancement
	// et le met en cache dans ~/.cache/rod/browser/
	u, err := launcher.New().
		Headless(true).
		NoSandbox(true). // requis dans Docker / CI
		Launch()
	if err != nil {
		return fmt.Errorf(
			"impossible de lancer Chromium : %w\n→ Vérifiez votre connexion internet (premier lancement)",
			err,
		)
	}

	// ── Connexion au navigateur ───────────────────────────────────────────
	browser := rod.New().ControlURL(u).MustConnect()
	defer browser.MustClose()

	// ── Création d'une page avec timeout global ───────────────────────────
	page, err := browser.Timeout(opts.Timeout).Page(proto.TargetCreateTarget{})
	if err != nil {
		return fmt.Errorf("impossible de créer un onglet Chrome : %w", err)
	}
	defer page.MustClose()

	// ── Navigation ────────────────────────────────────────────────────────
	if err := page.Navigate(targetURL); err != nil {
		return fmt.Errorf("navigation impossible vers %s : %w", targetURL, err)
	}

	// Attend que la page soit complètement chargée (DOMContentLoaded + réseau)
	if err := page.WaitLoad(); err != nil {
		return fmt.Errorf("timeout d'attente de chargement : %w", err)
	}

	// Délai optionnel pour les pages avec du JavaScript lourd
	if opts.WaitDelay > 0 {
		time.Sleep(opts.WaitDelay)
	}

	// ── Paramètres d'impression Chrome ───────────────────────────────────
	printParams := &proto.PagePrintToPDF{
		PrintBackground:     opts.Background,
		PaperWidth:          width,
		PaperHeight:         height,
		MarginTop:           mmToInch(opts.MarginTop),
		MarginBottom:        mmToInch(opts.MarginBottom),
		MarginLeft:          mmToInch(opts.MarginLeft),
		MarginRight:         mmToInch(opts.MarginRight),
		Scale:               scale,
		Landscape:           opts.Landscape,
		DisplayHeaderFooter: opts.HeaderHTML != "" || opts.FooterHTML != "",
	}

	if opts.HeaderHTML != "" {
		printParams.HeaderTemplate = opts.HeaderHTML
	}
	if opts.FooterHTML != "" {
		printParams.FooterTemplate = opts.FooterHTML
	}

	// ── Génération du PDF ─────────────────────────────────────────────────
	reader, err := page.PDF(printParams)
	if err != nil {
		return fmt.Errorf("erreur de génération PDF : %w", err)
	}

	// Lecture du stream PDF en mémoire
	pdfBytes := make([]byte, 0, 1024*1024)
	buf := make([]byte, 4096)
	for {
		n, readErr := reader.Read(buf)
		if n > 0 {
			pdfBytes = append(pdfBytes, buf[:n]...)
		}
		if readErr != nil {
			break
		}
	}

	// ── Écriture du fichier de sortie ─────────────────────────────────────
	output := ensurePDFExtension(opts.Output)
	if err := os.WriteFile(output, pdfBytes, 0644); err != nil {
		return fmt.Errorf("impossible d'écrire %s : %w", output, err)
	}

	fmt.Printf("✓ PDF généré : %s (%d Ko)\n", output, len(pdfBytes)/1024)
	return nil
}