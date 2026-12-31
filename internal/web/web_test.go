package web_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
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

// call sends a request to the app and returns the status and body of the answer.
func call(t *testing.T, method, url, body string) (int, string) {
	t.Helper()

	request, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	answer, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(answer)
}

// wantJSON compares two JSON texts by their contents, not their spacing.
func wantJSON(t *testing.T, got, want string) {
	t.Helper()

	var gotValue, wantValue any
	if err := json.Unmarshal([]byte(got), &gotValue); err != nil {
		t.Fatalf("%v in %q", err, got)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("got %s, want %s", got, want)
	}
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
