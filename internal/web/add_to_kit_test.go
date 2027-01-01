package web_test

import (
	"errors"
	"io/fs"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// wantMatch asks whether a kit exists, and checks the answer.
func wantMatch(t *testing.T, appURL, producer, collection, name, want string) {
	t.Helper()

	query := url.Values{"producer": {producer}, "collection": {collection}, "name": {name}}
	wantOK(t, appURL+"/api/inbox/match?"+query.Encode(), want)
}

func TestMatchIsTheKitWithTheSameProducerCollectionAndName(t *testing.T) {
	drive := t.TempDir()
	addKit(t, drive, "Moved By Hand", `{
		"name": "Ardanna", "producer": "Ærlig Studios", "collection": "Vampires", "tags": ["fantasy"]
	}`)
	addFile(t, filepath.Join(drive, "library", "Moved By Hand", "front.jpg"), "front")
	addKit(t, drive, "bugs", `{"name": "bugs", "producer": "ærlig studios", "tags": []}`)
	url := startApp(t, drive)

	ardanna := `{"kit": {
		"id": 1, "name": "ardanna", "producer": "ærlig studios", "collection": "vampires",
		"tags": ["fantasy"], "thumbnail": "/api/kits/1/pictures/0"
	}}`
	wantMatch(t, url, "ærlig studios", "vampires", "ardanna", ardanna)
	wantMatch(t, url, " ÆRLIG Studios ", "VAMPIRES", "Ardanna ", ardanna)
	wantMatch(t, url, "ærlig studios", "", "bugs", `{"kit": {
		"id": 2, "name": "bugs", "producer": "ærlig studios", "collection": "", "tags": []
	}}`)

	wantMatch(t, url, "ærlig studios", "", "ardanna", `{"kit": null}`)
	wantMatch(t, url, "ærlig studios", "vampires", "ardanna the brave", `{"kit": null}`)
	wantMatch(t, url, "loot studios", "vampires", "ardanna", `{"kit": null}`)
}

// wantAdded approves item 0 of the Inbox and checks that it was added to a kit
// that exists.
func wantAdded(t *testing.T, url, kit, want string) {
	t.Helper()

	status, body := approve(t, url, kit)
	if status != 200 {
		t.Fatalf("status is %d, want 200: %s", status, body)
	}
	wantJSON(t, body, want)
}

func TestApprovedZipIsAddedToTheKitThatExists(t *testing.T) {
	drive := t.TempDir()
	addKit(t, drive, "Moved By Hand", `{
		"name": "ardanna", "producer": "loot studios", "collection": "vampires", "tags": ["fantasy", "orc"],
		"thumbnail": "renders/b.jpg", "ingested": [{"file": "Supported.zip", "hash": "9f2c"}]
	}`)
	kit := filepath.Join(drive, "library", "Moved By Hand")
	addFile(t, filepath.Join(kit, "body.stl"), "solid")
	addFile(t, filepath.Join(kit, "renders", "b.jpg"), "b")
	url := startApp(t, drive)
	addZip(t, drive, "Unsupported.zip", files{"ardanna/sword.stl": "sword", "ardanna/renders/a.jpg": "a"})
	hash := hashOf(t, filepath.Join(drive, "_inbox", "Unsupported.zip"))

	want := `{
		"id": 1, "name": "ardanna", "producer": "loot studios", "collection": "vampires",
		"tags": ["fantasy", "orc", "priest"], "thumbnail": "/api/kits/1/pictures/0",
		"pictures": ["/api/kits/1/pictures/0", "/api/kits/1/pictures/1"]
	}`
	wantAdded(t, url, `{
		"producer": "Loot Studios", "collection": "VAMPIRES", "name": "Ardanna", "tags": ["Priest", "orc"]
	}`, want)

	wantFiles(t, filepath.Join(drive, "library"), files{
		"Moved By Hand/body.stl": "solid", "Moved By Hand/renders/b.jpg": "b",
		"Moved By Hand/sword.stl": "sword", "Moved By Hand/renders/a.jpg": "a",
	})
	wantFileJSON(t, filepath.Join(kit, "kit.json"), `{
		"name": "ardanna", "producer": "loot studios", "collection": "vampires", "tags": ["fantasy", "orc", "priest"],
		"thumbnail": "renders/b.jpg",
		"ingested": [{"file": "Supported.zip", "hash": "9f2c"}, {"file": "Unsupported.zip", "hash": "`+hash+`"}]
	}`)
	wantInbox(t, url, `[]`)
	wantOK(t, url+"/api/kits/1", want)
	wantPictures(t, url, 1, "b", "a")
	wantFound(t, url, "tag=priest", "ardanna")
	wantTagsFile(t, drive, `{
		"type": ["miniature", "terrain", "scenery", "bits", "base", "bust", "accessory"],
		"setting": ["fantasy", "sci-fi", "historic", "modern"],
		"loose": ["orc", "priest"]
	}`)

	url = startApp(t, drive)
	wantOK(t, url+"/api/kits/1", want)
	wantPictures(t, url, 1, "b", "a")
}

func TestFilesAlreadyInTheKitAreSkippedOrNumbered(t *testing.T) {
	inKit := files{"body.stl": "solid", "sword.v1.stl": "sword", "renders/a.jpg": "a", "README": "read me"}
	for _, test := range []struct {
		name       string
		added, new files
	}{
		{"identical", files{"body.stl": "solid", "renders/a.jpg": "a"}, files{}},
		{"different", files{"sword.v1.stl": "other", "renders/a.jpg": "b", "README": "other"},
			files{"sword.v1 (2).stl": "other", "renders/a (2).jpg": "b", "README (2)": "other"}},
		{"in another place", files{"parts/body.stl": "solid", "a.jpg": "b"}, files{"parts/body.stl": "solid", "a.jpg": "b"}},
		{"in a single root folder", files{"ardanna/body.stl": "solid", "ardanna/README": "other"}, files{"README (2)": "other"}},
		{"the number is taken in the zip", files{"body.stl": "other", "body (2).stl": "second"},
			files{"body (2).stl": "second", "body (3).stl": "other"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			drive := t.TempDir()
			kit := filepath.Join(drive, "library", "loot studios", "ardanna")
			addKit(t, drive, "loot studios/ardanna", `{"name": "ardanna", "producer": "loot studios", "tags": []}`)
			want := files{}
			for path, content := range inKit {
				addFile(t, filepath.Join(kit, path), content)
				want[path] = content
			}
			for path, content := range test.new {
				want[path] = content
			}
			url := startApp(t, drive)
			addZip(t, drive, "a.zip", test.added)
			addFolder(t, drive, "b", test.added)

			// The folder has the same files as the zip, so it adds nothing.
			for _, id := range []string{"0", "1"} {
				checkedInbox(t, url)
				status, body := call(t, "POST", url+"/api/inbox/"+id+"/approve", ardanna)

				if status != 200 {
					t.Errorf("status is %d, want 200: %s", status, body)
				}
				wantFiles(t, kit, want)
			}
		})
	}
}

func TestKitWithoutAThumbnailGetsOneFromTheNewFiles(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"body.stl": "solid"})
	wantApproved(t, url, ardanna)
	addFolder(t, drive, "a", files{"body.stl": "solid", "renders/b.jpg": "b", "renders/a.jpg": "a"})

	checkedInbox(t, url)
	status, body := call(t, "POST", url+"/api/inbox/1/approve", ardanna)

	if status != 200 {
		t.Errorf("status is %d, want 200", status)
	}
	wantJSON(t, body, `{
		"id": 1, "name": "ardanna", "producer": "loot studios", "collection": "", "tags": [],
		"thumbnail": "/api/kits/1/pictures/0", "pictures": ["/api/kits/1/pictures/0", "/api/kits/1/pictures/1"]
	}`)

	wantPictures(t, url, 1, "a", "b")
	hash := hashOf(t, filepath.Join(drive, "_ingested", "a.zip"))
	wantFileJSON(t, filepath.Join(drive, "library", "loot studios", "ardanna", "kit.json"), `{
		"name": "ardanna", "producer": "loot studios", "tags": [], "thumbnail": "renders/a.jpg",
		"ingested": [{"file": "a.zip", "hash": "`+hash+`"}]
	}`)
}

func TestFailedIngestLeavesTheKitThatExistsAsItWas(t *testing.T) {
	drive := t.TempDir()
	addKit(t, drive, "loot studios/ardanna", `{"name": "ardanna", "producer": "loot studios", "tags": ["orc"]}`)
	kit := filepath.Join(drive, "library", "loot studios", "ardanna")
	addFile(t, filepath.Join(kit, "body.stl"), "solid")
	url := startApp(t, drive)
	// The second sword.stl can't be written, because the first is already there.
	addZip(t, drive, "a.zip", files{"body.stl": "other"}, files{"renders/a.jpg": "a"},
		files{"sword.stl": "1"}, files{"sword.stl": "2"})
	before := readFiles(t, drive)
	_, kits := call(t, "GET", url+"/api/kits", "")

	status, body := approve(t, url, `{"producer": "loot studios", "name": "ardanna", "tags": ["priest"]}`)

	if status != 500 || !strings.Contains(body, "file exists") {
		t.Errorf("got %d %s, want 500 and that the file exists", status, body)
	}
	wantUnchanged(t, drive, before)
	if _, err := os.Stat(filepath.Join(kit, "renders")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the folder made by the failed ingest is still there")
	}
	wantOK(t, url+"/api/kits", kits)
}

func TestEditDuringAnIngestWaitsForIt(t *testing.T) {
	for _, test := range []struct{ changes, name, tags string }{
		{`{"name": "stone"}`, "stone", `["orc", "priest"]`},
		{`{"tags": ["orc", "hero"]}`, "ardanna", `["orc", "hero"]`},
	} {
		drive := t.TempDir()
		addKit(t, drive, "loot studios/ardanna", `{"name": "ardanna", "producer": "loot studios", "tags": ["orc"]}`)
		url := startApp(t, drive)
		finish := addSlowFolder(t, drive, "a", files{"body.stl": "solid"})
		approved, edited := make(chan int), make(chan int)
		go func() {
			status, _ := approve(t, url, `{"producer": "loot studios", "name": "ardanna", "tags": ["priest"]}`)
			approved <- status
		}()
		waitFor(t, filepath.Join(drive, "library", "loot studios", "ardanna", "body.stl"))

		go func() {
			status, _ := call(t, "PATCH", url+"/api/kits/1", test.changes)
			edited <- status
		}()
		time.Sleep(50 * time.Millisecond) // time for the app to get the change
		finish()

		if got := <-approved; got != 200 {
			t.Errorf("status of the ingest is %d, want 200", got)
		}
		if got := <-edited; got != 200 {
			t.Errorf("status of the change is %d, want 200", got)
		}
		wantFiles(t, filepath.Join(drive, "library"), files{
			"loot studios/" + test.name + "/body.stl": "solid", "loot studios/" + test.name + "/slow.stl": "slow",
		})
		want := `[{
			"id": 1, "name": "` + test.name + `", "producer": "loot studios", "collection": "", "tags": ` + test.tags + `
		}]`
		wantOK(t, url+"/api/kits", want)
		wantOK(t, startApp(t, drive)+"/api/kits", want)
	}
}

// limitFileSize makes writing a larger file fail halfway, as on a full drive.
func limitFileSize(t *testing.T, bytes uint64) (restore func()) {
	t.Helper()

	signal.Ignore(syscall.SIGXFSZ) // it would stop the tests
	var before syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &before); err != nil {
		t.Fatal(err)
	}
	set := func(limit syscall.Rlimit) {
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
			t.Fatal(err)
		}
	}
	set(syscall.Rlimit{Cur: bytes, Max: before.Max})
	return func() { set(before) }
}

func TestKitIsAsItWasWhenKitJSONCanNotBeWritten(t *testing.T) {
	drive := t.TempDir()
	longName := strings.Repeat("a", 2_000_000) + ".zip"
	addKit(t, drive, "loot studios/ardanna", `{
		"name": "ardanna", "producer": "loot studios", "tags": ["orc"], "ingested": [{"file": "`+longName+`", "hash": "9f2c"}]
	}`)
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"body.stl": "solid"})
	before := readFiles(t, drive)
	_, kits := call(t, "GET", url+"/api/kits", "")

	// Large enough for the other files that are written during the tests: the database,
	// and the log that Go keeps of every file the tests open.
	restore := limitFileSize(t, 1_000_000)
	approveStatus, approveBody := approve(t, url, ardanna)
	editStatus, editBody := call(t, "PATCH", url+"/api/kits/1", `{"tags": ["priest"]}`)
	restore()

	for _, got := range []struct {
		status int
		body   string
	}{{approveStatus, approveBody}, {editStatus, editBody}} {
		if got.status != 500 || !strings.Contains(got.body, "file too large") {
			t.Errorf("got %d %s, want 500 and that the file is too large", got.status, got.body)
		}
	}
	wantUnchanged(t, drive, before)
	wantOK(t, startApp(t, drive)+"/api/kits", kits)
}
