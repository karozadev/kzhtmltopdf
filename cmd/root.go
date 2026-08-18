package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "htmlpdf",
	Short: "htmlpdf — convertit HTML/URL en PDF (autonome, sans dépendance système)",
	Long: `htmlpdf génère des PDFs depuis :
  - URLs distantes  : htmlpdf url https://example.com -o result.pdf
  - Fichiers HTML   : htmlpdf file ./invoice.html -o invoice.pdf
  - HTML brut       : htmlpdf html "<h1>Bonjour</h1>" -o hello.pdf

Chromium est téléchargé automatiquement au premier lancement (~170 Mo).
Les lancements suivants sont instantanés (cache local ~/.cache/rod/browser/).`,
	Version: "1.0.0",
}

// Execute est le point d'entrée appelé par main.go
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}

// exitOnErr affiche l'erreur et quitte avec le code 1
func exitOnErr(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "✗ Erreur : %v\n", err)
		os.Exit(1)
	}
}