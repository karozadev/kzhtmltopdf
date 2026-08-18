package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// absolutePath retourne le chemin absolu d'un fichier ou répertoire
func absolutePath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("impossible de résoudre le chemin : %w", err)
	}
	return abs, nil
}

// ensurePDFExtension ajoute l'extension .pdf si elle est absente
func ensurePDFExtension(path string) string {
	if !strings.HasSuffix(strings.ToLower(path), ".pdf") {
		return path + ".pdf"
	}
	return path
}

// defaultOutputName génère un nom de fichier PDF depuis un chemin d'entrée
// Exemple : "./templates/invoice.html" → "invoice.pdf"
func defaultOutputName(input string) string {
	base := filepath.Base(input)
	name := strings.TrimSuffix(base, filepath.Ext(base))
	if name == "" || name == "." {
		name = "output"
	}
	return name + ".pdf"
}

// readStdin lit tout le contenu de stdin dans dst
func readStdin(dst *string) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		exitOnErr(fmt.Errorf("lecture stdin impossible : %w", err))
	}
	*dst = string(data)
}