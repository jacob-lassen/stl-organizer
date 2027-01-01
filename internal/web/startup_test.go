package web_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jacob-lassen/stl-organizer/internal/web"
)

const ardannaJSON = `{"name": "Ardanna", "producer": "Loot Studios", "collection": "Vampires", "tags": ["fantasy"]}`

// addKit puts a kit.json in a folder in the library.
func addKit(t *testing.T, drive, folder, kitJSON string) {
	t.Helper()

	addFile(t, filepath.Join(drive, "library", folder, "kit.json"), kitJSON)
}

func wantProducers(t *testing.T, url, want string) {
	t.Helper()

	status, body := call(t, "GET", url+"/api/producers", "")
	if status != 200 {
		t.Errorf("status is %d, want 200", status)
	}
	wantJSON(t, body, want)
}

func TestProducersWithTheirCollections(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	wantProducers(t, url, `[]`)

	for _, kit := range []string{
		`{"producer": "Puppets War", "name": "Bug Lord"}`,
		`{"producer": "Loot Studios", "collection": "Vampires", "name": "Ardanna"}`,
		`{"producer": "loot studios", "collection": "vampires", "name": "princess"}`,
		`{"producer": "loot studios", "collection": "bugs", "name": "beetle"}`,
		`{"producer": "loot studios", "name": "Rock"}`,
	} {
		addZip(t, drive, "a.zip", files{"body.stl": kit}) // each zip is another one
		wantApproved(t, url, kit)
	}

	want := `[
		{"name": "loot studios", "collections": ["bugs", "vampires"]},
		{"name": "puppets war", "collections": []}
	]`
	wantProducers(t, url, want)
}

func TestNothingIsLostWithoutTheDatabase(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"body.stl": "solid"})
	wantApproved(t, url, `{"producer": "loot studios", "collection": "vampires", "name": "ardanna", "tags": ["orc"]}`)
	_, tags := call(t, "GET", url+"/api/tags", "")
	if err := os.Remove(filepath.Join(drive, "_data", "index.db")); err != nil {
		t.Fatal(err)
	}

	url = startApp(t, drive)

	wantProducers(t, url, `[{"name": "loot studios", "collections": ["vampires"]}]`)
	_, after := call(t, "GET", url+"/api/tags", "")
	wantJSON(t, after, tags)
	addZip(t, drive, "a.zip", files{"sword.stl": "sword"})
	wantAdded(t, url, `{"producer": "loot studios", "collection": "vampires", "name": "ardanna"}`, `{
		"id": 1, "name": "ardanna", "producer": "loot studios", "collection": "vampires", "tags": ["orc"], "pictures": []
	}`)
}

func TestStartupShowsWhatIsOnTheDrive(t *testing.T) {
	drive := t.TempDir()
	addKit(t, drive, "loot studios/vampires/ardanna", ardannaJSON)
	startApp(t, drive)

	// Changes made in Explorer: one kit is replaced by two others. kit.json
	// decides what they are, not their folders.
	if err := os.RemoveAll(filepath.Join(drive, "library", "loot studios")); err != nil {
		t.Fatal(err)
	}
	addKit(t, drive, "moved", `{"name": "Bug Lord", "producer": "Puppets War", "tags": []}`)
	addKit(t, drive, "a/b/c/d/moved", `{"name": "Rock", "producer": "rock makers", "collection": "stones", "tags": []}`)
	// A kit.json further inside a kit came with its files, and is not a kit.
	addKit(t, drive, "a/b/c/d/moved/extra", `not the app's`)
	url := startApp(t, drive)

	wantProducers(t, url, `[
		{"name": "puppets war", "collections": []},
		{"name": "rock makers", "collections": ["stones"]}
	]`)
}

func TestInvalidKitJSONStopsTheApp(t *testing.T) {
	for _, kitJSON := range []string{`{"name": `, `{"name": "ardanna"}`, `{"producer": "loot studios"}`} {
		drive := t.TempDir()
		addKit(t, drive, "loot studios/ardanna", kitJSON)

		_, err := web.New(drive, os.DirFS(t.TempDir()))

		file := filepath.Join("library", "loot studios", "ardanna", "kit.json")
		if err == nil || !strings.Contains(err.Error(), file) {
			t.Errorf("%s: error is %v, want one that names %s", kitJSON, err, file)
		}
	}
}

func TestTagsOnKitsThatAreNotInTheListBecomeLoose(t *testing.T) {
	drive := t.TempDir()
	addKit(t, drive, "loot studios/vampires/ardanna", `{
		"name": "ardanna", "producer": "loot studios", "tags": ["fantasy", "Priest", "orc"]
	}`)
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"body.stl": "solid"})

	wantApproved(t, url, `{
		"producer": "loot studios", "name": "Orc", "tags": ["Fantasy", "orc", " Dog", "dog", "", "terrain"]
	}`)

	wantTagsFile(t, drive, `{
		"type": ["miniature", "terrain", "scenery", "bits", "base", "bust", "accessory"],
		"setting": ["fantasy", "sci-fi", "historic", "modern"],
		"loose": ["priest", "orc", "dog"]
	}`)
	_, body := call(t, "GET", url+"/api/tags", "")
	wantJSON(t, body, `{
		"type": [
			{"name": "miniature", "kits": 0}, {"name": "terrain", "kits": 1}, {"name": "scenery", "kits": 0},
			{"name": "bits", "kits": 0}, {"name": "base", "kits": 0}, {"name": "bust", "kits": 0}, {"name": "accessory", "kits": 0}
		],
		"setting": [
			{"name": "fantasy", "kits": 2}, {"name": "sci-fi", "kits": 0}, {"name": "historic", "kits": 0},
			{"name": "modern", "kits": 0}
		],
		"loose": [{"name": "priest", "kits": 1}, {"name": "orc", "kits": 2}, {"name": "dog", "kits": 1}]
	}`)
}

func TestRemovingATagInUseIsRefused(t *testing.T) {
	drive := t.TempDir()
	addKit(t, drive, "loot studios/ardanna", `{"name": "ardanna", "producer": "loot studios", "tags": ["orc"]}`)
	url := startApp(t, drive)

	status, body := call(t, "DELETE", url+"/api/tags/orc", "")

	wantRefused(t, status, body, 409, `\"orc\" is on a kit and can't be removed`)
	wantTagsFile(t, drive, `{
		"type": ["miniature", "terrain", "scenery", "bits", "base", "bust", "accessory"],
		"setting": ["fantasy", "sci-fi", "historic", "modern"],
		"loose": ["orc"]
	}`)
}
