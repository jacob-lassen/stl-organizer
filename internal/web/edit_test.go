package web_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// wantEdited changes kit 1 and checks the answer.
func wantEdited(t *testing.T, url, changes, want string) {
	t.Helper()

	status, body := call(t, "PATCH", url+"/api/kits/1", changes)
	if status != 200 {
		t.Fatalf("status is %d, want 200: %s", status, body)
	}
	wantJSON(t, body, want)
}

func TestChangedTagsAreSaved(t *testing.T) {
	drive := t.TempDir()
	addKit(t, drive, "Moved By Hand", `{
		"name": "ardanna", "producer": "loot studios", "collection": "vampires", "tags": ["fantasy", "orc"],
		"thumbnail": "b.jpg", "ingested": [{"file": "a.zip", "hash": "9f2c"}]
	}`)
	kit := filepath.Join(drive, "library", "Moved By Hand")
	addFile(t, filepath.Join(kit, "a.jpg"), "a")
	addFile(t, filepath.Join(kit, "b.jpg"), "b")
	url := startApp(t, drive)

	want := `{
		"id": 1, "name": "ardanna", "producer": "loot studios", "collection": "vampires",
		"tags": ["fantasy", "priest"], "thumbnail": "/api/kits/1/pictures/0",
		"pictures": ["/api/kits/1/pictures/0", "/api/kits/1/pictures/1"]
	}`
	wantEdited(t, url, `{"tags": ["fantasy", " Priest ", "priest", ""]}`, want)

	// The folder stays where it is, and kit.json keeps what the page doesn't show.
	wantFiles(t, filepath.Join(drive, "library"), files{"Moved By Hand/a.jpg": "a", "Moved By Hand/b.jpg": "b"})
	wantFileJSON(t, filepath.Join(kit, "kit.json"), `{
		"name": "ardanna", "producer": "loot studios", "collection": "vampires", "tags": ["fantasy", "priest"],
		"thumbnail": "b.jpg", "ingested": [{"file": "a.zip", "hash": "9f2c"}]
	}`)
	wantTagsFile(t, drive, `{
		"type": ["miniature", "terrain", "scenery", "bits", "base", "bust", "accessory"],
		"setting": ["fantasy", "sci-fi", "historic", "modern"],
		"loose": ["orc", "priest"]
	}`)
	wantOK(t, url+"/api/kits/1", want)
	wantFound(t, url, "tag=priest", "ardanna")
	wantFound(t, url, "tag=orc")

	url = startApp(t, drive)

	wantOK(t, url+"/api/kits/1", want)
	wantPictures(t, url, 1, "b", "a")
}

func TestFolderMovesWithNameProducerAndCollection(t *testing.T) {
	drive := t.TempDir()
	library := filepath.Join(drive, "library")
	addKit(t, drive, "Somewhere/Else", `{
		"name": "ardana", "producer": "lost studios", "tags": ["orc"], "thumbnail": "renders/b.jpg",
		"ingested": [{"file": "a.zip", "hash": "9f2c"}]
	}`)
	addFile(t, filepath.Join(library, "Somewhere", "Else", "a.jpg"), "a")
	addFile(t, filepath.Join(library, "Somewhere", "Else", "renders", "b.jpg"), "b")
	url := startApp(t, drive)

	for _, test := range []struct{ changes, name, producer, collection, folder string }{
		{`{"name": "Ardanna"}`, "ardanna", "lost studios", "", "lost studios/ardanna"},
		{`{"producer": "Loot Studios"}`, "ardanna", "loot studios", "", "loot studios/ardanna"},
		{`{"collection": "Vampires"}`, "ardanna", "loot studios", "vampires", "loot studios/vampires/ardanna"},
		{`{"collection": ""}`, "ardanna", "loot studios", "", "loot studios/ardanna"},
		{`{"name": "a:b", "producer": "c?", "collection": "d."}`, "a:b", "c?", "d.", "c-/d-/a-b"},
		// The new name gives the folder that the kit is already in.
		{`{"name": "a?b"}`, "a?b", "c?", "d.", "c-/d-/a-b"},
	} {
		want := `{
			"id": 1, "name": "` + test.name + `", "producer": "` + test.producer + `", "collection": "` + test.collection + `",
			"tags": ["orc"], "thumbnail": "/api/kits/1/pictures/0",
			"pictures": ["/api/kits/1/pictures/0", "/api/kits/1/pictures/1"]
		}`
		wantEdited(t, url, test.changes, want)

		wantFiles(t, library, files{test.folder + "/a.jpg": "a", test.folder + "/renders/b.jpg": "b"})
		collection := ""
		if test.collection != "" {
			collection = `"collection": "` + test.collection + `",`
		}
		wantFileJSON(t, filepath.Join(library, test.folder, "kit.json"), `{
			"name": "`+test.name+`", "producer": "`+test.producer+`", `+collection+`
			"tags": ["orc"], "thumbnail": "renders/b.jpg", "ingested": [{"file": "a.zip", "hash": "9f2c"}]
		}`)
		wantOK(t, url+"/api/kits/1", want)
		wantPictures(t, url, 1, "b", "a")

		url = startApp(t, drive)
		wantOK(t, url+"/api/kits/1", want)
		wantPictures(t, url, 1, "b", "a")
	}
}

func TestRefusedChangeLeavesEverythingAsItWas(t *testing.T) {
	drive := t.TempDir()
	library := filepath.Join(drive, "library")
	addKit(t, drive, "Here", `{"name": "ardanna", "producer": "loot studios", "tags": ["orc"]}`)
	addKit(t, drive, "loot studios/bugs", `{"name": "bugs", "producer": "loot studios", "tags": []}`)
	addKit(t, drive, "moved", `{"name": "rock", "producer": "a", "collection": "stones", "tags": []}`)
	addFile(t, filepath.Join(library, "loot studios", "dragon", "notes.txt"), "mine")
	url := startApp(t, drive)
	before := readFiles(t, drive)
	_, kits := call(t, "GET", url+"/api/kits", "")
	tooLong := strings.Repeat("a", 300) // for a folder name

	for _, test := range []struct {
		id, changes string
		status      int
		message     string
	}{
		{"1", `{"name": " ", "tags": ["new"]}`, 400, "A kit needs a producer and a name"},
		{"1", `{"producer": ""}`, 400, "A kit needs a producer and a name"},
		{"1", `ardanna`, 400, "The request is not valid JSON"},
		{"7", `{}`, 404, "This kit or its picture is gone"},
		{"x", `{}`, 404, "This kit or its picture is gone"},
		{"1", `{"name": "Bugs", "tags": ["new"]}`, 409, "loot studios already has a kit named bugs"},
		{"1", `{"producer": "A", "collection": "STONES", "name": "Rock"}`, 409, "a already has a kit named rock"},
		{"1", `{"name": "dragon", "tags": ["new"]}`, 409, "The folder loot studios/dragon already exists in the library"},
		{"1", `{"collection": "bugs", "tags": ["new"]}`, 409,
			"The folder loot studios/bugs/ardanna would be inside another kit"},
		{"1", `{"producer": "new", "name": "` + tooLong + `", "tags": ["new"]}`, 500,
			"rename " + library + "/_moving " + library + "/new/" + tooLong + ": file name too long"},
	} {
		status, body := call(t, "PATCH", url+"/api/kits/"+test.id, test.changes)

		wantRefused(t, status, body, test.status, test.message)
		wantUnchanged(t, drive, before)
		wantOK(t, url+"/api/kits", kits)
	}
	if _, err := os.Stat(filepath.Join(library, "new")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the folder made for the failed move is still there")
	}
}

func TestFolderAndKitJSONAreChangedBeforeTheDatabase(t *testing.T) {
	drive := t.TempDir()
	addKit(t, drive, "here", `{"name": "rock", "producer": "a", "tags": [], "ingested": []}`)
	url := startApp(t, drive)
	refuseInDatabase(t, drive, "UPDATE")

	status, body := call(t, "PATCH", url+"/api/kits/1", `{"name": "stone"}`)

	if status != 500 || !strings.Contains(body, "refused by the test") {
		t.Errorf("got %d %s, want 500 and that the database refused the kit", status, body)
	}
	wantFileJSON(t, filepath.Join(drive, "library", "a", "stone", "kit.json"), `{
		"name": "stone", "producer": "a", "tags": [], "ingested": []
	}`)
}

// A kit named vampires gets the collection vampires, so its new folder is inside
// its old one.
func TestKitCanMoveIntoItsOwnFolder(t *testing.T) {
	for _, test := range []struct{ changes, name string }{
		{`{"collection": "vampires"}`, "vampires"},
		{`{"collection": "vampires", "name": "ardanna"}`, "ardanna"},
	} {
		drive := t.TempDir()
		library := filepath.Join(drive, "library")
		addKit(t, drive, "loot studios/vampires", `{"name": "vampires", "producer": "loot studios", "tags": [], "ingested": []}`)
		addFile(t, filepath.Join(library, "loot studios", "vampires", "a.jpg"), "a")
		url := startApp(t, drive)
		before := readFiles(t, drive)

		// The move fails when the folder is already out of the way.
		tooLong := strings.Repeat("a", 300)
		status, body := call(t, "PATCH", url+"/api/kits/1", `{"collection": "vampires", "name": "`+tooLong+`"}`)
		if status != 500 || !strings.Contains(body, "file name too long") {
			t.Errorf("got %d %s, want 500 and that the name is too long", status, body)
		}
		wantUnchanged(t, drive, before)

		want := `{
			"id": 1, "name": "` + test.name + `", "producer": "loot studios", "collection": "vampires", "tags": [],
			"thumbnail": "/api/kits/1/pictures/0", "pictures": ["/api/kits/1/pictures/0"]
		}`
		wantEdited(t, url, test.changes, want)

		wantFiles(t, library, files{"loot studios/vampires/" + test.name + "/a.jpg": "a"})
		wantFileJSON(t, filepath.Join(library, "loot studios", "vampires", test.name, "kit.json"), `{
			"name": "`+test.name+`", "producer": "loot studios", "collection": "vampires", "tags": [], "ingested": []
		}`)
		wantPictures(t, url, 1, "a")
		wantOK(t, startApp(t, drive)+"/api/kits/1", want)
	}
}
