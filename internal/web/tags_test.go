package web_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const startingTags = `{
	"type": [
		{"name": "miniature", "kits": 0}, {"name": "terrain", "kits": 0}, {"name": "scenery", "kits": 0},
		{"name": "bits", "kits": 0}, {"name": "base", "kits": 0}, {"name": "bust", "kits": 0}, {"name": "accessory", "kits": 0}
	],
	"setting": [
		{"name": "fantasy", "kits": 0}, {"name": "sci-fi", "kits": 0}, {"name": "historic", "kits": 0}, {"name": "modern", "kits": 0}
	],
	"loose": []
}`

func TestNewDriveGetsTheStartingTags(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)

	status, body := call(t, "GET", url+"/api/tags", "")

	if status != 200 {
		t.Errorf("status is %d, want 200", status)
	}
	wantJSON(t, body, startingTags)
	wantTagsFile(t, drive, `{
		"type": ["miniature", "terrain", "scenery", "bits", "base", "bust", "accessory"],
		"setting": ["fantasy", "sci-fi", "historic", "modern"],
		"loose": []
	}`)
}

func wantTagsFile(t *testing.T, drive, want string) {
	t.Helper()
	file, err := os.ReadFile(filepath.Join(drive, "_data", "tags.json"))
	if err != nil {
		t.Fatal(err)
	}
	wantJSON(t, string(file), want)
}

func TestAddedTagIsSavedInLowercaseWithoutSpaces(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)

	status, body := call(t, "POST", url+"/api/tags", `{"name": " Orc "}`)

	if status != 201 {
		t.Errorf("status is %d, want 201: %s", status, body)
	}
	wantTagsFile(t, drive, `{
		"type": ["miniature", "terrain", "scenery", "bits", "base", "bust", "accessory"],
		"setting": ["fantasy", "sci-fi", "historic", "modern"],
		"loose": ["orc"]
	}`)
}

func TestTagsFileIsReadableByHand(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)

	call(t, "POST", url+"/api/tags", `{"name": "d&d"}`)

	file, err := os.ReadFile(filepath.Join(drive, "_data", "tags.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(file), `"d&d"`) {
		t.Errorf("tags.json does not have \"d&d\" as it was typed: %s", file)
	}
}

func TestAddingALooseTagThatExistsIsRefused(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	call(t, "POST", url+"/api/tags", `{"name": "orc"}`)

	status, body := call(t, "POST", url+"/api/tags", `{"name": "Orc"}`)

	wantRefused(t, status, body, 409, `\"orc\" already exists`)
	wantTagsFile(t, drive, `{
		"type": ["miniature", "terrain", "scenery", "bits", "base", "bust", "accessory"],
		"setting": ["fantasy", "sci-fi", "historic", "modern"],
		"loose": ["orc"]
	}`)
}

func TestTypeOrSettingTagCanAlsoBeALooseTag(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)

	for _, name := range []string{"terrain", "fantasy"} {
		if status, body := call(t, "POST", url+"/api/tags", `{"name": "`+name+`"}`); status != 201 {
			t.Errorf("adding %s: status is %d, want 201: %s", name, status, body)
		}
	}
	if status, body := call(t, "DELETE", url+"/api/tags/fantasy", ""); status != 204 {
		t.Errorf("removing fantasy: status is %d, want 204: %s", status, body)
	}

	wantTagsFile(t, drive, `{
		"type": ["miniature", "terrain", "scenery", "bits", "base", "bust", "accessory"],
		"setting": ["fantasy", "sci-fi", "historic", "modern"],
		"loose": ["terrain"]
	}`)
}

func TestAddingATagThatIsMissingSomethingIsRefused(t *testing.T) {
	url := startApp(t, t.TempDir())

	for _, test := range []struct{ tag, message string }{
		{`{"name": "  "}`, `{"error": "A tag needs a name"}`},
		{`orc`, `{"error": "The request is not valid JSON"}`},
	} {
		status, body := call(t, "POST", url+"/api/tags", test.tag)

		if status != 400 {
			t.Errorf("%s: status is %d, want 400", test.tag, status)
		}
		wantJSON(t, body, test.message)
	}
}

func TestRemovingATypeOrSettingTagIsRefused(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)

	for _, test := range []struct{ name, message string }{
		{"terrain", `{"error": "\"terrain\" is a predefined tag and can't be removed"}`},
		{"fantasy", `{"error": "\"fantasy\" is a predefined tag and can't be removed"}`},
	} {
		status, body := call(t, "DELETE", url+"/api/tags/"+test.name, "")

		if status != 409 {
			t.Errorf("%s: status is %d, want 409", test.name, status)
			continue
		}
		wantJSON(t, body, test.message)
	}
	wantTagsFile(t, drive, `{
		"type": ["miniature", "terrain", "scenery", "bits", "base", "bust", "accessory"],
		"setting": ["fantasy", "sci-fi", "historic", "modern"],
		"loose": []
	}`)
}

func TestAddedAndRemovedTagsAreStillRightAfterARestart(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	call(t, "POST", url+"/api/tags", `{"name": "sea monster"}`)
	call(t, "POST", url+"/api/tags", `{"name": "orc"}`)

	status, body := call(t, "DELETE", url+"/api/tags/sea%20monster", "")

	if status != 204 {
		t.Errorf("status is %d, want 204: %s", status, body)
	}

	url = startApp(t, drive)
	_, body = call(t, "GET", url+"/api/tags", "")
	wantJSON(t, body, `{
		"type": [
			{"name": "miniature", "kits": 0}, {"name": "terrain", "kits": 0}, {"name": "scenery", "kits": 0},
			{"name": "bits", "kits": 0}, {"name": "base", "kits": 0}, {"name": "bust", "kits": 0}, {"name": "accessory", "kits": 0}
		],
		"setting": [
			{"name": "fantasy", "kits": 0}, {"name": "sci-fi", "kits": 0}, {"name": "historic", "kits": 0},
			{"name": "modern", "kits": 0}
		],
		"loose": [{"name": "orc", "kits": 0}]
	}`)
}
