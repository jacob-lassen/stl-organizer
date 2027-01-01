package web_test

import (
	"archive/zip"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// files are the files in a zip or folder: path to contents.
type files map[string]string

// addZip puts a zip in _inbox. A zip can have the same path twice; give it
// several files to make one.
func addZip(t *testing.T, drive, name string, contents ...files) {
	t.Helper()

	file, err := os.Create(filepath.Join(drive, "_inbox", name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	archive := zip.NewWriter(file)
	for _, part := range contents {
		for path, content := range part {
			entry, err := archive.Create(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := entry.Write([]byte(content)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
}

// addFolder puts a folder in _inbox.
func addFolder(t *testing.T, drive, name string, contents files) {
	t.Helper()

	for path, content := range contents {
		addFile(t, filepath.Join(drive, "_inbox", name, path), content)
	}
}

func addFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// checkedInbox asks for the Inbox until every zip in it is checked, and returns
// the answer. Items also get their id by it.
func checkedInbox(t *testing.T, url string) string {
	t.Helper()

	for range 500 {
		status, body := call(t, "GET", url+"/api/inbox", "")
		if status != 200 {
			t.Fatalf("status is %d, want 200: %s", status, body)
		}
		if !strings.Contains(body, `"status":"checking"`) {
			return body
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the zips in the Inbox are still being checked")
	return ""
}

// wantInbox checks what is in the Inbox once every zip in it is checked.
func wantInbox(t *testing.T, url, want string) {
	t.Helper()

	wantJSON(t, checkedInbox(t, url), want)
}

func TestEmptyInboxHasNoItems(t *testing.T) {
	url := startApp(t, t.TempDir())

	wantInbox(t, url, `[]`)
}

func TestEachZipAndFolderIsOneItem(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "Ardanna.zip", files{"body.stl": "solid"})
	addFolder(t, drive, "Bugs", files{"Beetle/body.stl": "solid", "Moth/body.stl": "solid"})
	addZip(t, drive, "Crypt.ZIP", files{"wall.stl": "solid"})
	addFile(t, filepath.Join(drive, "_inbox", "Dragon.rar"), "not shown")
	addFile(t, filepath.Join(drive, "_inbox", "readme.txt"), "not shown")

	wantInbox(t, url, `[
		{"id": 0, "name": "ardanna", "file": "Ardanna.zip", "status": "ready"},
		{"id": 1, "name": "bugs", "file": "Bugs", "status": "ready"},
		{"id": 2, "name": "crypt", "file": "Crypt.ZIP", "status": "ready"}
	]`)
}

func TestSuggestedNames(t *testing.T) {
	for _, test := range []struct{ file, name string }{
		{"1065_Princess.zip", "princess"},
		{"STL_Ardanna_Unsupported.zip", "ardanna"},
		{"5738 - Mastiff War Dog (Medium).zip", "mastiff war dog (medium)"},
		{"Supported.zip", "supported"},
		{"stl_lys.zip", "stl lys"},
		{"Bug Lord - pre-supported LYS.zip", "bug lord"},
		{"Orc STL Warrior.zip", "orc warrior"},
		{"Unsupportedly Hostler.zip", "unsupportedly hostler"},
		{"28mm Goblin.zip", "28mm goblin"},
		{"STL_1065_Princess.zip", "princess"},
		{"Dragon (Supported).zip", "dragon"},
		{"Dragon (STL - Pre-Supported) Bust.zip", "dragon bust"},
	} {
		drive := t.TempDir()
		url := startApp(t, drive)
		addZip(t, drive, test.file, files{"body.stl": "solid"})

		wantInbox(t, url, `[{"id": 0, "name": "`+test.name+`", "file": "`+test.file+`", "status": "ready"}]`)
	}
}

func TestFolderNameIsCleanedToo(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addFolder(t, drive, "12_Dragon_v1.5", files{"body.stl": "solid"})

	wantInbox(t, url, `[{"id": 0, "name": "dragon v1.5", "file": "12_Dragon_v1.5", "status": "ready"}]`)
}

func TestItemsKeepTheirIDsWhenTheInboxChanges(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "Bugs.zip", files{"body.stl": "solid"})
	addZip(t, drive, "Crypt.zip", files{"wall.stl": "solid"})
	wantInbox(t, url, `[
		{"id": 0, "name": "bugs", "file": "Bugs.zip", "status": "ready"},
		{"id": 1, "name": "crypt", "file": "Crypt.zip", "status": "ready"}
	]`)

	addZip(t, drive, "Ardanna.zip", files{"body.stl": "solid"})
	removeFromInbox(t, drive, "Bugs.zip")

	wantInbox(t, url, `[
		{"id": 2, "name": "ardanna", "file": "Ardanna.zip", "status": "ready"},
		{"id": 1, "name": "crypt", "file": "Crypt.zip", "status": "ready"}
	]`)
}

func removeFromInbox(t *testing.T, drive, name string) {
	t.Helper()

	if err := os.Remove(filepath.Join(drive, "_inbox", name)); err != nil {
		t.Fatal(err)
	}
}

func TestPictureIsTheFirstByFilePath(t *testing.T) {
	contents := files{
		"__MACOSX/a.jpg":     "not a picture",
		"body.stl":           "solid",
		"renders/a.txt":      "not a picture",
		"renders/front.WEBP": "front",
		"renders/side.png":   "side",
		"zoom.jpg":           "zoom",
	}
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "Ardanna.zip", contents)
	addFolder(t, drive, "Bugs", contents)

	wantInbox(t, url, `[
		{"id": 0, "name": "ardanna", "file": "Ardanna.zip", "status": "ready", "thumbnail": "/api/inbox/0/picture"},
		{"id": 1, "name": "bugs", "file": "Bugs", "status": "ready", "thumbnail": "/api/inbox/1/picture"}
	]`)
	for _, path := range []string{"/api/inbox/0/picture", "/api/inbox/1/picture"} {
		status, body := call(t, "GET", url+path, "")

		if status != 200 {
			t.Errorf("%s: status is %d, want 200", path, status)
		}
		if body != "front" {
			t.Errorf("%s: picture is %q, want \"front\"", path, body)
		}
	}
}

func TestZipWithUnusualPathsHasItsPicture(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"D\x91mon/body.stl": "solid", "front.jpg": "front"}) // \x91 is not UTF-8
	addZip(t, drive, "b.zip", files{"D\x91mon.jpg": "front"})
	addZip(t, drive, "c.zip", files{"body.stl": "solid"}, files{"body.stl": "solid", "front.jpg": "front"})
	addZip(t, drive, "d.zip", files{`__MACOSX\a.jpg`: "not a picture", `r\front.jpg`: "front"})

	wantInbox(t, url, `[
		{"id": 0, "name": "a", "file": "a.zip", "status": "ready", "thumbnail": "/api/inbox/0/picture"},
		{"id": 1, "name": "b", "file": "b.zip", "status": "ready", "thumbnail": "/api/inbox/1/picture"},
		{"id": 2, "name": "c", "file": "c.zip", "status": "ready", "thumbnail": "/api/inbox/2/picture"},
		{"id": 3, "name": "d", "file": "d.zip", "status": "ready", "thumbnail": "/api/inbox/3/picture"}
	]`)
	for _, id := range []string{"0", "1", "2", "3"} {
		status, body := call(t, "GET", url+"/api/inbox/"+id+"/picture", "")

		if status != 200 || body != "front" {
			t.Errorf("%s: got %d %q, want 200 \"front\"", id, status, body)
		}
	}
}

func TestZipThatIsStillBeingCopiedGetsItsPictureLater(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "Bugs.zip", files{"front.jpg": "front"})
	path := filepath.Join(drive, "_inbox", "Bugs.zip")
	whole, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	addFile(t, path, string(whole[:len(whole)/2]))
	wantInbox(t, url, `[{"id": 0, "name": "bugs", "file": "Bugs.zip", "status": "ready"}]`)

	addFile(t, path, string(whole))
	wantInbox(t, url, `[
		{"id": 0, "name": "bugs", "file": "Bugs.zip", "status": "ready", "thumbnail": "/api/inbox/0/picture"}
	]`)
}

func TestPictureOfAnItemThatIsGoneIsNotFound(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "Bugs.zip", files{"front.jpg": "front"})
	checkedInbox(t, url)
	removeFromInbox(t, drive, "Bugs.zip")

	for _, id := range []string{"0", "7", "x"} {
		status, body := call(t, "GET", url+"/api/inbox/"+id+"/picture", "")

		if status != 404 {
			t.Errorf("%s: status is %d, want 404", id, status)
		}
		wantJSON(t, body, `{"error": "This Inbox item or its picture is gone"}`)
	}
}

func TestLookingAtTheInboxChangesNothingOnTheDrive(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "Ardanna.zip", files{"front.jpg": "front"})
	addFolder(t, drive, "Bugs", files{"renders/front.jpg": "front"})
	addFile(t, filepath.Join(drive, "library", "Loot Studios", "Vampire", "body.stl"), "solid")
	before := readFiles(t, drive)

	checkedInbox(t, url)
	call(t, "GET", url+"/api/inbox/0/picture", "")
	call(t, "GET", url+"/api/inbox/1/picture", "")

	if after := readFiles(t, drive); !maps.Equal(after, before) {
		t.Errorf("files are %q, want %q", slices.Sorted(maps.Keys(after)), slices.Sorted(maps.Keys(before)))
	}
}

// readFiles reads every file on the drive.
func readFiles(t *testing.T, drive string) files {
	t.Helper()

	result := files{}
	err := filepath.WalkDir(drive, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		result[path] = string(content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}
