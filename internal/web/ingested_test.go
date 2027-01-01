package web_test

import (
	"path/filepath"
	"testing"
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
