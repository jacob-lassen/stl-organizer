package web_test

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestFailedIngestLeavesNothingBehind(t *testing.T) {
	drive := t.TempDir()
	addFile(t, filepath.Join(drive, "library", "loot studios", "dragon", "body.stl"), "mine")
	url := startApp(t, drive)
	// The second body.stl can't be written, because the first is already there.
	addZip(t, drive, "a.zip", files{"renders/front.jpg": "front"}, files{"body.stl": "1"}, files{"body.stl": "2"})
	before := readFiles(t, drive)

	status, body := approve(t, url, `{"producer": "loot studios", "collection": "bugs", "name": "ardanna", "tags": ["orc"]}`)

	if status != 500 || !strings.Contains(body, "file exists") {
		t.Errorf("got %d %s, want 500 and that the file exists", status, body)
	}
	wantUnchanged(t, drive, before)
	if _, err := os.Stat(filepath.Join(drive, "library", "loot studios", "bugs")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the folders of the failed ingest are still there")
	}
}

func TestItemCanBeApprovedAgainAfterAFailedIngest(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addFolder(t, drive, "a", files{"body.stl": "solid"})
	broken := filepath.Join(drive, "_inbox", "a", "sword.stl")
	if err := os.Symlink("missing", broken); err != nil {
		t.Fatal(err)
	}
	if status, body := approve(t, url, `{"producer": "loot studios", "collection": "bugs", "name": "a"}`); status != 500 {
		t.Fatalf("status is %d, want 500: %s", status, body)
	}
	if err := os.Remove(broken); err != nil {
		t.Fatal(err)
	}

	// A folder left from the first try would be in the way of this one.
	wantApproved(t, url, `{"producer": "loot studios", "name": "bugs"}`)

	wantFiles(t, filepath.Join(drive, "library"), files{"loot studios/bugs/body.stl": "solid"})
}

// addSlowFolder puts a folder in _inbox with a file that can't be read before
// the returned function gives it its contents. Until then the ingest waits.
func addSlowFolder(t *testing.T, drive, name string, contents files) (finish func()) {
	t.Helper()

	addFolder(t, drive, name, contents)
	slow := filepath.Join(drive, "_inbox", name, "slow.stl")
	if err := syscall.Mkfifo(slow, 0o644); err != nil {
		t.Fatal(err)
	}
	return func() {
		t.Helper()
		if err := os.WriteFile(slow, []byte("slow"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func waitFor(t *testing.T, path string) {
	t.Helper()

	for range 500 {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("%s did not appear", path)
}

func TestFailedIngestOnlyDeletesItsOwnFiles(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	finish := addSlowFolder(t, drive, "a", files{"body.stl": "solid"})
	if err := os.Symlink("missing", filepath.Join(drive, "_inbox", "a", "sword.stl")); err != nil {
		t.Fatal(err)
	}
	status := make(chan int)
	go func() {
		got, _ := approve(t, url, ardanna)
		status <- got
	}()
	kit := filepath.Join(drive, "library", "loot studios", "ardanna")
	waitFor(t, filepath.Join(kit, "body.stl"))

	addFile(t, filepath.Join(kit, "notes.txt"), "mine")
	finish()

	if got := <-status; got != 500 {
		t.Errorf("status is %d, want 500", got)
	}
	wantFiles(t, filepath.Join(drive, "library"), files{"loot studios/ardanna/notes.txt": "mine"})
}

func TestIngestContinuesWhenTheTabIsClosed(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	finish := addSlowFolder(t, drive, "a", files{"body.stl": "solid"})
	call(t, "GET", url+"/api/inbox", "")
	tab, closeTab := context.WithCancel(context.Background())
	request, err := http.NewRequestWithContext(tab, "POST", url+"/api/inbox/0/approve", strings.NewReader(ardanna))
	if err != nil {
		t.Fatal(err)
	}
	answer := make(chan error)
	go func() {
		_, err := http.DefaultClient.Do(request)
		answer <- err
	}()
	kit := filepath.Join(drive, "library", "loot studios", "ardanna")
	waitFor(t, filepath.Join(kit, "body.stl"))

	// kit.json comes after the files, and the original is moved last.
	if _, err := os.Stat(filepath.Join(kit, "kit.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("kit.json is there before the files are")
	}
	wantInbox(t, url, `[{"id": 0, "name": "a", "file": "a", "status": "ready"}]`)

	closeTab()
	if err := <-answer; !errors.Is(err, context.Canceled) {
		t.Fatalf("the request ended with %v before the ingest was done", err)
	}
	time.Sleep(50 * time.Millisecond) // time for the app to notice
	finish()

	waitFor(t, filepath.Join(drive, "_ingested", "a"))
	wantFiles(t, kit, files{"body.stl": "solid", "slow.stl": "slow"})
	waitFor(t, filepath.Join(kit, "kit.json"))
}

func TestKitJSONIsWrittenBeforeTheDatabase(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"body.stl": "solid"})
	refuseInDatabase(t, drive, "INSERT")

	status, body := approve(t, url, ardanna)

	if status != 500 || !strings.Contains(body, "refused by the test") {
		t.Errorf("got %d %s, want 500 and that the database refused the kit", status, body)
	}
	kit := filepath.Join(drive, "library", "loot studios", "ardanna")
	wantFiles(t, kit, files{"body.stl": "solid"})
	waitFor(t, filepath.Join(kit, "kit.json"))
	wantInbox(t, url, `[{"id": 0, "name": "a", "file": "a.zip", "status": "ready"}]`)
}

// refuseInDatabase lets the app read its database but not INSERT or UPDATE kits.
func refuseInDatabase(t *testing.T, drive, change string) {
	t.Helper()

	db, err := sql.Open("sqlite", filepath.Join(drive, "_data", "index.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TRIGGER refuse BEFORE ` + change + ` ON kits
		BEGIN SELECT RAISE(ABORT, 'refused by the test'); END`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestKitStaysWhenTheOriginalCanNotBeMoved(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"body.stl": "solid"})
	if err := os.Remove(filepath.Join(drive, "_ingested")); err != nil {
		t.Fatal(err)
	}

	status, body := approve(t, url, ardanna)

	if status != 500 {
		t.Errorf("status is %d, want 500: %s", status, body)
	}
	wantFiles(t, filepath.Join(drive, "library", "loot studios", "ardanna"), files{"body.stl": "solid"})
	wantInbox(t, url, `[{"id": 0, "name": "a", "file": "a.zip", "status": "ready"}]`)

	// The kit is in the database too, because the move is the last step.
	status, body = approve(t, url, ardanna)
	wantRefused(t, status, body, 409, "loot studios already has a kit named ardanna")
}

func TestApprovingTheSameItemTwiceGivesOneKit(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	finish := addSlowFolder(t, drive, "a", files{"body.stl": "solid"})
	first, second := make(chan int), make(chan int)
	send := func(status chan int, kit string) {
		got, _ := approve(t, url, kit)
		status <- got
	}
	go send(first, ardanna)
	waitFor(t, filepath.Join(drive, "library", "loot studios", "ardanna", "body.stl"))

	go send(second, `{"producer": "loot studios", "name": "beetle"}`)
	time.Sleep(50 * time.Millisecond) // time for the app to get the second request
	finish()

	if got := <-first; got != 201 {
		t.Errorf("first status is %d, want 201", got)
	}
	if got := <-second; got != 404 {
		t.Errorf("second status is %d, want 404", got)
	}
	wantFiles(t, filepath.Join(drive, "library"), files{
		"loot studios/ardanna/body.stl": "solid", "loot studios/ardanna/slow.stl": "slow",
	})
}
