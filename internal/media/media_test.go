package media

import (
	"path/filepath"
	"testing"
)

// TestKindOf checks what the tree calls each kind of file.
func TestKindOf(t *testing.T) {
	cases := map[string]Kind{
		"a.md":        KindMarkdown,
		"a.markdown":  KindMarkdown,
		"a.png":       KindImage,
		"a.JPG":       KindImage, // the case of the extension says nothing
		"a.svg":       KindImage,
		"main.go":     KindCode,
		"a.html":      KindCode,
		"a.js":        KindCode,
		"a.css":       KindCode,
		"a.scss":      KindCode,
		"App.vue":     KindCode,
		"a.json":      KindData,
		"a.yaml":      KindData,
		"a.toml":      KindData,
		"a.zip":       KindArchive,
		"a.csv":       KindText,
		"a.txt":       KindText,
		".env":        KindText,
		"LICENSE":     KindText,
		"Makefile":    KindCode,
		"a.xlsx":      KindSpreadsheet,
		"a.mp3":       KindAudio,
		"a.mp4":       KindVideo,
		"a.unknown":   KindOther,
		"notes/.xink": KindDir,
	}
	for path, want := range cases {
		if got := KindOf(path); got != want {
			t.Errorf("KindOf(%q) = %v, want %v", path, got, want)
		}
	}
}

// TestIsImage checks the pictures the preview shows.
func TestIsImage(t *testing.T) {
	for _, path := range []string{"a.png", "a.jpeg", "a.webp", "a.svg",
		"a.PNG"} {
		if !IsImage(path) {
			t.Errorf("%q should be an image", path)
		}
	}
	for _, path := range []string{"a.md", "a.pdf", "a.txt"} {
		if IsImage(path) {
			t.Errorf("%q should not be an image", path)
		}
	}
}

// TestLanguage checks the language the editor highlights a file as.
func TestLanguage(t *testing.T) {
	cases := map[string]string{
		"a.md":       "markdown",
		"a.markdown": "markdown",
		"a.json":     "json",
		"a.yaml":     "yaml",
		"a.yml":      "yaml",
		"a.toml":     "toml",
		"main.go":    "go",
		"a.rs":       "rust",
		"a.html":     "html",
		"a.js":       "javascript",
		"a.mjs":      "javascript",
		"a.css":      "css",
		"a.scss":     "css",
		"App.vue":    "html",
		"Makefile":   "makefile",
		"Dockerfile": "dockerfile",
		"a.txt":      "",
		".env":       "",
		"a.unknown":  "",
	}
	for path, want := range cases {
		if got := Language(path); got != want {
			t.Errorf("Language(%q) = %q, want %q", path, got, want)
		}
	}
}

// TestIsAIDir checks that the AI's own directory is left alone wherever
// it appears.
func TestIsAIDir(t *testing.T) {
	for _, path := range []string{".xink", "vault/.xink",
		filepath.Join("vault", ".xink", "notes")} {
		if !IsAIDir(path) {
			t.Errorf("%q should be the AI's directory", path)
		}
	}
	for _, path := range []string{"xink", "vault/notes", ".xink.md"} {
		if IsAIDir(path) {
			t.Errorf("%q is not the AI's directory", path)
		}
	}
}

// TestKind_string checks the name a file is headed with in the file
// view, which is what the kind is called in the language the app shows.
func TestKind_string(t *testing.T) {
	if KindMarkdown.String() != "Markdown" || KindDir.String() != "Folder" {
		t.Errorf("kinds are named %q and %q", KindMarkdown, KindDir)
	}
	if KindText.String() != "Text" {
		t.Errorf("a text file is named %q, want Text", KindText)
	}
}

// TestKindOf_aPdfIsAKindOfItsOwn checks the file the app has no renderer
// for, and so shows as the machine does: it is told from the rest, for
// what is done with it is not what is done with any of them.
func TestKindOf_aPdfIsAKindOfItsOwn(t *testing.T) {
	if got := KindOf("/vault/paper.pdf"); got != KindPDF {
		t.Errorf("kind = %v, want pdf", got)
	}
	if !IsPDF("/vault/paper.PDF") {
		t.Error("a PDF written in capitals was not known for one")
	}
	if IsPDF("/vault/paper.png") {
		t.Error("a picture was taken for a PDF")
	}
}
