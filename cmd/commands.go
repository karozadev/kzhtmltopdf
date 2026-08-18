package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

// bindCommonFlags attache les flags partagés à une sous-commande
func bindCommonFlags(c *cobra.Command, opts *PDFOptions) {
	c.Flags().StringVarP(&opts.Output, "output", "o", "", "Fichier PDF de sortie (obligatoire)")
	c.Flags().StringVarP(&opts.Format, "format", "f", "A4", "Format de page : A3, A4, A5, Letter, Legal, Tabloid")
	c.Flags().BoolVarP(&opts.Landscape, "landscape", "l", false, "Orientation paysage")
	c.Flags().Float64Var(&opts.MarginTop, "margin-top", 10, "Marge haute en mm")
	c.Flags().Float64Var(&opts.MarginBottom, "margin-bottom", 10, "Marge basse en mm")
	c.Flags().Float64Var(&opts.MarginLeft, "margin-left", 10, "Marge gauche en mm")
	c.Flags().Float64Var(&opts.MarginRight, "margin-right", 10, "Marge droite en mm")
	c.Flags().Float64VarP(&opts.Scale, "scale", "s", 1.0, "Échelle de rendu (0.1 – 2.0)")
	c.Flags().DurationVar(&opts.WaitDelay, "wait", 0, "Délai supplémentaire après chargement (ex: 2s, 500ms)")
	c.Flags().BoolVar(&opts.Background, "background", true, "Imprimer les arrière-plans colorés")
	c.Flags().StringVar(&opts.HeaderHTML, "header", "", "HTML du header de chaque page")
	c.Flags().StringVar(&opts.FooterHTML, "footer", "", "HTML du footer de chaque page")
	c.Flags().DurationVar(&opts.Timeout, "timeout", 60*time.Second, "Timeout global (ex: 30s, 2m)")
	_ = c.MarkFlagRequired("output")
}

// ── Sous-commande : url ───────────────────────────────────────────────────────

var urlOpts = DefaultOptions()

var urlCmd = &cobra.Command{
	Use:   "url <URL>",
	Short: "Génère un PDF depuis une URL distante",
	Long: `Charge une URL dans Chromium headless et exporte en PDF.
Supporte JavaScript, CSS, Google Fonts, images distantes, etc.`,
	Example: `  htmlpdf url https://example.com -o result.pdf
  htmlpdf url https://myapp.com/invoice/42 -o facture.pdf --wait 2s
  htmlpdf url https://example.com -o result.pdf --format Letter --landscape`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("→ Chargement de %s\n", args[0])
		exitOnErr(GenerateFromURL(args[0], urlOpts))
	},
}

// ── Sous-commande : file ──────────────────────────────────────────────────────

var fileOpts = DefaultOptions()

var fileCmd = &cobra.Command{
	Use:   "file <CHEMIN>",
	Short: "Génère un PDF depuis un fichier HTML local",
	Long: `Charge un fichier HTML local dans Chromium headless et exporte en PDF.
Les assets relatifs (CSS, images) sont résolus par rapport au fichier source.`,
	Example: `  htmlpdf file ./invoice.html -o invoice.pdf
  htmlpdf file ./report.html -o report.pdf --format A3 --margin-top 20`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// Nom de sortie automatique si non fourni
		if fileOpts.Output == "" {
			fileOpts.Output = defaultOutputName(args[0])
		}
		fmt.Printf("→ Lecture de %s\n", args[0])
		exitOnErr(GenerateFromFile(args[0], fileOpts))
	},
}

// ── Sous-commande : html ──────────────────────────────────────────────────────

var htmlOpts = DefaultOptions()

var htmlCmd = &cobra.Command{
	Use:   "html <HTML_STRING>",
	Short: "Génère un PDF depuis une chaîne HTML brute",
	Long: `Injecte du HTML directement dans Chromium et exporte en PDF.
Utiliser '-' comme argument pour lire depuis stdin.`,
	Example: `  htmlpdf html "<h1>Bonjour</h1><p>Contenu.</p>" -o hello.pdf
  cat ./template.html | htmlpdf html - -o output.pdf`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		content := args[0]
		if content == "-" {
			readStdin(&content)
		}
		fmt.Printf("→ Rendu HTML (%d octets)\n", len(content))
		exitOnErr(GenerateFromHTML(content, htmlOpts))
	},
}

func init() {
	bindCommonFlags(urlCmd, &urlOpts)
	bindCommonFlags(fileCmd, &fileOpts)
	bindCommonFlags(htmlCmd, &htmlOpts)

	rootCmd.AddCommand(urlCmd)
	rootCmd.AddCommand(fileCmd)
	rootCmd.AddCommand(htmlCmd)
}