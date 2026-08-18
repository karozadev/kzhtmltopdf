package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// executeCommand exécute une commande cobra et retourne la sortie combinée
func executeCommand(root *cobra.Command, args ...string) (string, error) {
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs(args)
	_, err := root.ExecuteC()
	return buf.String(), err
}

// ── --help ───────────────────────────────────────────────────────────────────

func TestRootHelp(t *testing.T) {
	out, err := executeCommand(rootCmd, "--help")
	if err != nil {
		t.Fatalf("--help a retourné une erreur : %v", err)
	}
	if !strings.Contains(out, "htmlpdf") {
		t.Errorf("--help ne contient pas 'htmlpdf', got: %s", out)
	}
}

func TestSubcommandHelp(t *testing.T) {
	for _, sub := range []string{"url", "file", "html"} {
		t.Run(sub, func(t *testing.T) {
			out, err := executeCommand(rootCmd, sub, "--help")
			if err != nil {
				t.Fatalf("%s --help a retourné une erreur : %v", sub, err)
			}
			for _, expected := range []string{"--output", "--format", "--landscape"} {
				if !strings.Contains(out, expected) {
					t.Errorf("%s --help ne mentionne pas %s", sub, expected)
				}
			}
		})
	}
}

// ── Flag --output obligatoire ─────────────────────────────────────────────────

func TestURLCmd_MissingOutput(t *testing.T) {
	_, err := executeCommand(rootCmd, "url", "https://example.com")
	if err == nil {
		t.Error("url sans --output devrait échouer")
	}
}

func TestFileCmd_MissingOutput(t *testing.T) {
	_, err := executeCommand(rootCmd, "file", "./test.html")
	if err == nil {
		t.Error("file sans --output devrait échouer")
	}
}

func TestHTMLCmd_MissingOutput(t *testing.T) {
	_, err := executeCommand(rootCmd, "html", "<h1>test</h1>")
	if err == nil {
		t.Error("html sans --output devrait échouer")
	}
}

// ── Argument positionnel manquant ─────────────────────────────────────────────

func TestURLCmd_MissingArg(t *testing.T) {
	_, err := executeCommand(rootCmd, "url", "--output", "out.pdf")
	if err == nil {
		t.Error("url sans argument URL devrait échouer")
	}
}

func TestFileCmd_MissingArg(t *testing.T) {
	_, err := executeCommand(rootCmd, "file", "--output", "out.pdf")
	if err == nil {
		t.Error("file sans argument chemin devrait échouer")
	}
}

func TestHTMLCmd_MissingArg(t *testing.T) {
	_, err := executeCommand(rootCmd, "html", "--output", "out.pdf")
	if err == nil {
		t.Error("html sans argument HTML devrait échouer")
	}
}

// ── Sous-commande inconnue ────────────────────────────────────────────────────

func TestUnknownSubcommand(t *testing.T) {
	_, err := executeCommand(rootCmd, "convert", "--output", "out.pdf")
	if err == nil {
		t.Error("sous-commande inconnue devrait échouer")
	}
}

// ── --version ────────────────────────────────────────────────────────────────

func TestVersion(t *testing.T) {
	out, err := executeCommand(rootCmd, "--version")
	if err != nil {
		t.Fatalf("--version a retourné une erreur : %v", err)
	}
	if !strings.Contains(out, "1.0.0") {
		t.Errorf("--version ne contient pas '1.0.0', got: %s", out)
	}
}