package web_test

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestZipThatWasIngestedIsBlockedUnderAnyName(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "STL_Ardanna.zip", files{"body.stl": "solid"})
	zip := readFile(t, filepath.Join(drive, "_inbox", "STL_Ardanna.zip"))
	wantApproved(t, url, ardanna)

	addFile(t, filepath.Join(drive, "_inbox", "Beetle.zip"), zip)
	before := readFiles(t, drive)
	blocked := `[{"id": 1, "name": "beetle", "file": "Beetle.zip", "status": "ingested", "ingestedAs": "ardanna"}]`
	wantInbox(t, url, blocked)

	for _, kit := range []string{ardanna, `{"producer": "puppets war", "name": "beetle"}`} {
		status, body := call(t, "POST", url+"/api/inbox/1/approve", kit)
		wantRefused(t, status, body, 409, "Beetle.zip is already ingested as ardanna")
	}
	wantUnchanged(t, drive, before)
	wantInbox(t, url, blocked)
}

func TestIngestedZipIsRecognizedAfterARestartAndAChangeToItsKit(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "Supported.zip", files{"body.stl": "solid"})
	addZip(t, drive, "Unsupported.zip", files{"sword.stl": "sword"})
	supported := readFile(t, filepath.Join(drive, "_inbox", "Supported.zip"))
	unsupported := readFile(t, filepath.Join(drive, "_inbox", "Unsupported.zip"))
	wantApproved(t, url, ardanna)
	if status, body := call(t, "POST", url+"/api/inbox/1/approve", ardanna); status != 200 {
		t.Fatalf("status is %d, want 200: %s", status, body)
	}
	addFile(t, filepath.Join(drive, "_inbox", "a.zip"), supported)
	addFile(t, filepath.Join(drive, "_inbox", "b.zip"), unsupported)
	wantInbox(t, url, `[
		{"id": 2, "name": "a", "file": "a.zip", "status": "ingested", "ingestedAs": "ardanna"},
		{"id": 3, "name": "b", "file": "b.zip", "status": "ingested", "ingestedAs": "ardanna"}
	]`)

	call(t, "PATCH", url+"/api/kits/1", `{"name": "Princess"}`)

	wantInbox(t, url, `[
		{"id": 2, "name": "a", "file": "a.zip", "status": "ingested", "ingestedAs": "princess"},
		{"id": 3, "name": "b", "file": "b.zip", "status": "ingested", "ingestedAs": "princess"}
	]`)
	wantInbox(t, startApp(t, drive), `[
		{"id": 0, "name": "a", "file": "a.zip", "status": "ingested", "ingestedAs": "princess"},
		{"id": 1, "name": "b", "file": "b.zip", "status": "ingested", "ingestedAs": "princess"}
	]`)
}

func TestOnlyTheExactSameZipIsBlocked(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"body.stl": "solid"})
	wantApproved(t, url, ardanna)

	addFolder(t, drive, "a", files{"body.stl": "solid"})
	addZip(t, drive, "a.zip", files{"body.stl": "solid"}, files{"extra/": ""}) // packed in another way

	wantInbox(t, url, `[
		{"id": 1, "name": "a", "file": "a", "status": "ready"},
		{"id": 0, "name": "a", "file": "a.zip", "status": "ready"}
	]`)
	for _, id := range []string{"0", "1"} {
		if status, body := call(t, "POST", url+"/api/inbox/"+id+"/approve", ardanna); status != 200 {
			t.Errorf("status is %d, want 200: %s", status, body)
		}
	}
	wantFiles(t, filepath.Join(drive, "library", "loot studios", "ardanna"), files{"body.stl": "solid"})
}

// addSlowZip puts a zip in _inbox that can be opened, but whose contents don't
// come before the returned function is called. Until then it is being checked.
func addSlowZip(t *testing.T, drive, name string) (finish func()) {
	t.Helper()

	path := filepath.Join(drive, "_inbox", name)
	if err := syscall.Mkfifo(path, 0o644); err != nil {
		t.Fatal(err)
	}
	slow, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { slow.Close() })
	return func() { slow.Close() }
}

func TestInboxIsUsableWhileAZipIsBeingChecked(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"body.stl": "solid"})
	checkedInbox(t, url)
	addFolder(t, drive, "b", files{"body.stl": "solid"})
	finish := addSlowZip(t, drive, "slow.zip")

	// Neither the list nor an ingest waits for the check.
	for range 2 {
		_, body := call(t, "GET", url+"/api/inbox", "")
		wantJSON(t, body, `[
			{"id": 0, "name": "a", "file": "a.zip", "status": "ready"},
			{"id": 1, "name": "b", "file": "b", "status": "ready"},
			{"id": 2, "name": "slow", "file": "slow.zip", "status": "checking"}
		]`)
		time.Sleep(50 * time.Millisecond) // time for the check to start
	}
	if status, body := call(t, "POST", url+"/api/inbox/0/approve", ardanna); status != 201 {
		t.Errorf("status is %d, want 201: %s", status, body)
	}
	if status, body := call(t, "POST", url+"/api/inbox/1/approve", ardanna); status != 200 {
		t.Errorf("status is %d, want 200: %s", status, body)
	}

	status, body := call(t, "POST", url+"/api/inbox/2/approve", ardanna)
	wantRefused(t, status, body, 409, "slow.zip is still being checked")
	_, body = call(t, "GET", url+"/api/inbox", "")
	wantJSON(t, body, `[{"id": 2, "name": "slow", "file": "slow.zip", "status": "checking"}]`)

	// What was read before does not count for another zip with the same name.
	ingested := readFile(t, filepath.Join(drive, "_ingested", "a.zip"))
	removeFromInbox(t, drive, "slow.zip")
	addFile(t, filepath.Join(drive, "_inbox", "slow.zip"), ingested)
	finish()
	wantInbox(t, url, `[{"id": 2, "name": "slow", "file": "slow.zip", "status": "ingested", "ingestedAs": "ardanna"}]`)
}

func TestReplacedZipIsCheckedAgain(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"body.stl": "solid"})
	first := readFile(t, filepath.Join(drive, "_inbox", "a.zip"))
	wantApproved(t, url, ardanna)
	addZip(t, drive, "b.zip", files{"sword.stl": "sword"})
	wantInbox(t, url, `[{"id": 1, "name": "b", "file": "b.zip", "status": "ready"}]`)

	addFile(t, filepath.Join(drive, "_inbox", "b.zip"), first)

	status, body := call(t, "POST", url+"/api/inbox/1/approve", ardanna)
	wantRefused(t, status, body, 409, "b.zip is still being checked")
	wantInbox(t, url, `[{"id": 1, "name": "b", "file": "b.zip", "status": "ingested", "ingestedAs": "ardanna"}]`)
}

func TestZipThatCanNotBeReadYetIsCheckedLater(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addFile(t, filepath.Join(drive, "elsewhere.zip"), "zip")
	path := filepath.Join(drive, "_inbox", "a.zip")
	if err := os.Symlink(filepath.Join(drive, "missing.zip"), path); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		_, body := call(t, "GET", url+"/api/inbox", "")
		wantJSON(t, body, `[{"id": 0, "name": "a", "file": "a.zip", "status": "checking"}]`)
		time.Sleep(10 * time.Millisecond) // time for the app to try
	}

	if err := os.Rename(filepath.Join(drive, "elsewhere.zip"), filepath.Join(drive, "missing.zip")); err != nil {
		t.Fatal(err)
	}

	wantInbox(t, url, `[{"id": 0, "name": "a", "file": "a.zip", "status": "ready"}]`)
}
