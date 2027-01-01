package web_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// wantOK checks an answer with status 200 and JSON.
func wantOK(t *testing.T, url, want string) {
	t.Helper()

	status, body := call(t, "GET", url, "")
	if status != 200 {
		t.Errorf("status is %d, want 200", status)
	}
	wantJSON(t, body, want)
}

func TestEmptyLibraryHasNoKits(t *testing.T) {
	url := startApp(t, t.TempDir())

	wantOK(t, url+"/api/kits", `[]`)
}

func TestGalleryHasAllKitsSortedByName(t *testing.T) {
	drive := t.TempDir()
	addKit(t, drive, "a/rock", `{"name": "rock", "producer": "a", "tags": []}`)
	addKit(t, drive, "b/vampires/ardanna", `{
		"name": "ardanna", "producer": "b", "collection": "vampires", "tags": ["miniature", "fantasy"], "thumbnail": "front.jpg"
	}`)
	addFile(t, filepath.Join(drive, "library", "b", "vampires", "ardanna", "front.jpg"), "front")
	url := startApp(t, drive)
	addZip(t, drive, "bug lord.zip", files{"front.png": "bug"})

	wantApproved(t, url, `{"producer": "c", "name": "bug lord"}`)

	wantOK(t, url+"/api/kits", `[
		{"id": 2, "name": "ardanna", "producer": "b", "collection": "vampires",
			"tags": ["miniature", "fantasy"], "thumbnail": "/api/kits/2/pictures/0"},
		{"id": 3, "name": "bug lord", "producer": "c", "collection": "", "tags": [], "thumbnail": "/api/kits/3/pictures/0"},
		{"id": 1, "name": "rock", "producer": "a", "collection": "", "tags": []}
	]`)
}

// wantPictures checks that a kit's pictures have these contents, in this order.
func wantPictures(t *testing.T, url string, id int, contents ...string) {
	t.Helper()

	_, body := call(t, "GET", fmt.Sprintf("%s/api/kits/%d", url, id), "")
	var kit struct{ Pictures []string }
	if err := json.Unmarshal([]byte(body), &kit); err != nil {
		t.Fatalf("%v in %q", err, body)
	}
	var got []string
	for _, picture := range kit.Pictures {
		status, content := call(t, "GET", url+picture, "")
		if status != 200 {
			t.Errorf("status of %s is %d, want 200", picture, status)
		}
		got = append(got, content)
	}
	if !slices.Equal(got, contents) {
		t.Errorf("pictures of kit %d are %q, want %q", id, got, contents)
	}
}

func TestOpenKitHasAllItsPictures(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{
		"body.stl": "solid", "renders/deep/c.WEBP": "c", "renders/b.jpg": "b", "a.png": "a", "d.jpeg": "d",
	})
	wantApproved(t, url, `{
		"producer": "loot studios", "collection": "vampires", "name": "ardanna", "tags": ["miniature", "orc"]
	}`)

	want := `{
		"id": 1, "name": "ardanna", "producer": "loot studios", "collection": "vampires",
		"tags": ["miniature", "orc"], "thumbnail": "/api/kits/1/pictures/0",
		"pictures": ["/api/kits/1/pictures/0", "/api/kits/1/pictures/1", "/api/kits/1/pictures/2", "/api/kits/1/pictures/3"]
	}`
	wantOK(t, url+"/api/kits/1", want)
	wantPictures(t, url, 1, "a", "d", "b", "c")

	url = startApp(t, drive)

	wantOK(t, url+"/api/kits/1", want)
	wantPictures(t, url, 1, "a", "d", "b", "c")
}

func TestOpenKitWithoutPictures(t *testing.T) {
	drive := t.TempDir()
	addKit(t, drive, "a/rock", `{"name": "rock", "producer": "a"}`)
	url := startApp(t, drive)

	wantOK(t, url+"/api/kits/1", `{
		"id": 1, "name": "rock", "producer": "a", "collection": "", "tags": [], "pictures": []
	}`)
}

func TestStartupUsesTheFolderAndThumbnailOnTheDrive(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"a.jpg": "a", "renders/b.jpg": "b"})
	wantApproved(t, url, `{"producer": "loot studios", "name": "ardanna", "tags": ["orc"]}`)
	addKit(t, drive, "a/deleted", `{"name": "deleted", "producer": "a"}`)
	startApp(t, drive)

	// Changes made in Explorer and in kit.json.
	library := filepath.Join(drive, "library")
	if err := os.RemoveAll(filepath.Join(library, "a")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(library, "loot studios", "ardanna"), filepath.Join(library, "moved")); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		thumbnail string
		pictures  []string
	}{
		{`renders/b.jpg`, []string{"b", "a"}},
		{`renders\\b.jpg`, []string{"b", "a"}}, // the way Windows writes a path
		{`Renders/B.JPG`, []string{"b", "a"}},  // Windows ignores case
	} {
		addKit(t, drive, "moved", `{
			"name": "ardanna", "producer": "loot studios", "tags": ["orc"], "thumbnail": "`+test.thumbnail+`"
		}`)

		url = startApp(t, drive)

		wantOK(t, url+"/api/kits", `[{
			"id": 1, "name": "ardanna", "producer": "loot studios", "collection": "",
			"tags": ["orc"], "thumbnail": "/api/kits/1/pictures/0"
		}]`)
		wantPictures(t, url, 1, test.pictures...)
	}
}

func TestKitThatIsGoneIsNotFound(t *testing.T) {
	drive := t.TempDir()
	addKit(t, drive, "a/rock", `{"name": "rock", "producer": "a"}`)
	addFile(t, filepath.Join(drive, "library", "a", "rock", "front.jpg"), "front")
	url := startApp(t, drive)

	for _, test := range []struct{ method, path string }{
		{"GET", "7"}, {"GET", "x"},
		{"GET", "7/pictures/0"}, {"GET", "x/pictures/0"},
		{"GET", "1/pictures/1"}, {"GET", "1/pictures/-1"}, {"GET", "1/pictures/x"},
		// Opening a folder that is there is checked by hand.
		{"POST", "7/open-folder"}, {"POST", "x/open-folder"},
	} {
		status, body := call(t, test.method, url+"/api/kits/"+test.path, "")

		wantRefused(t, status, body, 404, "This kit or its picture is gone")
	}
}

// addKitsToFind fills the library with kits that differ in what you can find
// them by. Only the branches have no Setting tag.
func addKitsToFind(t *testing.T, drive string) {
	t.Helper()

	for folder, kitJSON := range map[string]string{
		"a": `{"name": "marsh dragon", "producer": "sample forge", "collection": "deep marsh", "tags": ["miniature", "fantasy"]}`,
		"b": `{"name": "ruined chapel", "producer": "sample forge", "tags": ["terrain", "fantasy", "forest"]}`,
		"c": `{"name": "riot walker", "producer": "test range", "tags": ["miniature", "sci-fi", "forest"]}`,
		"d": `{"name": "branches", "producer": "test range", "tags": ["bits", "forest"]}`,
	} {
		addKit(t, drive, folder, kitJSON)
	}
}

// wantFound checks the names of the kits in the gallery for a query such as
// search=dragon&tag=fantasy.
func wantFound(t *testing.T, url, query string, want ...string) {
	t.Helper()

	_, body := call(t, "GET", url+"/api/kits?"+query, "")
	var kits []struct{ Name string }
	if err := json.Unmarshal([]byte(body), &kits); err != nil {
		t.Fatalf("%v in %q", err, body)
	}
	var got []string
	for _, kit := range kits {
		got = append(got, kit.Name)
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s finds %q, want %q", query, got, want)
	}
}

func TestSearchFindsKitsWithEveryWord(t *testing.T) {
	drive := t.TempDir()
	addKitsToFind(t, drive)
	url := startApp(t, drive)

	wantFound(t, url, "search=drag", "marsh dragon")                   // part of the name
	wantFound(t, url, "search=forge", "marsh dragon", "ruined chapel") // producer
	wantFound(t, url, "search=deep", "marsh dragon")                   // collection
	wantFound(t, url, "search=sci-fi", "riot walker")                  // tag
	wantFound(t, url, "search=DRAGON", "marsh dragon")                 // upper case
	wantFound(t, url, "search=+forest++sample+", "ruined chapel")      // words from different places
	wantFound(t, url, "search=dragon+chapel")                          // each in another kit
	wantFound(t, url, "search=+", "branches", "marsh dragon", "riot walker", "ruined chapel")
}

func TestTagsFindKitsWithAllOfThem(t *testing.T) {
	drive := t.TempDir()
	addKitsToFind(t, drive)
	url := startApp(t, drive)

	wantFound(t, url, "tag=miniature", "marsh dragon", "riot walker")
	wantFound(t, url, "tag=miniature&tag=forest", "riot walker")
	wantFound(t, url, "tag=miniature&tag=terrain")
	wantFound(t, url, "tag=mini") // only whole tags
}

func TestKitWithoutASettingFitsEverySetting(t *testing.T) {
	drive := t.TempDir()
	addKitsToFind(t, drive)
	url := startApp(t, drive)

	wantFound(t, url, "tag=fantasy&tag=forest", "branches", "ruined chapel")
	wantFound(t, url, "tag=sci-fi", "branches", "riot walker")
	wantFound(t, url, "tag=fantasy&tag=sci-fi", "branches")
	wantFound(t, url, "tag=fantasy&tag=miniature", "marsh dragon") // the branches are not a miniature
}

func TestSearchAndTagsWorkTogether(t *testing.T) {
	drive := t.TempDir()
	addKitsToFind(t, drive)
	url := startApp(t, drive)

	wantFound(t, url, "search=sample&tag=forest", "ruined chapel")
	wantFound(t, url, "search=test&tag=fantasy&tag=forest", "branches")
	wantFound(t, url, "search=dragon&tag=terrain")
}
