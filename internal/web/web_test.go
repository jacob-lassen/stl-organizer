package web_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/jacob-lassen/stl-organizer/internal/web"
)

const pageHTML = "<h1>STL Organizer</h1>"

// startApp starts the app's endpoints on a folder that acts as the drive,
// and returns their base URL.
func startApp(t *testing.T, drive string) string {
	t.Helper()

	page := t.TempDir()
	if err := os.WriteFile(filepath.Join(page, "index.html"), []byte(pageHTML), 0o644); err != nil {
		t.Fatal(err)
	}

	app, err := web.New(drive, os.DirFS(page))
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(app)
	t.Cleanup(server.Close)
	return server.URL
}

func TestStartCreatesFoldersOnEmptyDrive(t *testing.T) {
	drive := t.TempDir()

	startApp(t, drive)

	for _, name := range []string{"_inbox", "_ingested", "library", "_data"} {
		info, err := os.Stat(filepath.Join(drive, name))
		if err != nil {
			t.Error(err)
		} else if !info.IsDir() {
			t.Errorf("%s is not a folder", name)
		}
	}
}

func TestRootServesThePage(t *testing.T) {
	url := startApp(t, t.TempDir())

	response, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}

	if response.StatusCode != http.StatusOK {
		t.Errorf("status is %d, want 200", response.StatusCode)
	}
	if string(body) != pageHTML {
		t.Errorf("body is %q, want %q", body, pageHTML)
	}
}
