package web_test

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const ardanna = `{"producer": "Loot Studios", "name": "Ardanna"}`

// approve approves item 0 of the Inbox, which is the first one a test drops.
func approve(t *testing.T, url, kit string) (int, string) {
	t.Helper()

	call(t, "GET", url+"/api/inbox", "") // an item gets its id when the Inbox is asked for
	return call(t, "POST", url+"/api/inbox/0/approve", kit)
}

func wantApproved(t *testing.T, url, kit string) {
	t.Helper()

	if status, body := approve(t, url, kit); status != 201 {
		t.Fatalf("status is %d, want 201: %s", status, body)
	}
}

func wantRefused(t *testing.T, status int, body string, wantStatus int, wantMessage string) {
	t.Helper()

	if status != wantStatus {
		t.Errorf("status is %d, want %d", status, wantStatus)
	}
	wantJSON(t, body, `{"error": "`+wantMessage+`"}`)
}

// wantFiles checks which files are in a folder on the drive, and what is in
// them. kit.json is left out, because it has its own checks.
func wantFiles(t *testing.T, folder string, want files) {
	t.Helper()

	got := files{}
	for path, content := range readFiles(t, folder) {
		if filepath.Base(path) != "kit.json" {
			got[strings.TrimPrefix(path, folder+"/")] = content
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("files in %s are %q, want %q", filepath.Base(folder), got, want)
	}
}

func wantFileJSON(t *testing.T, path, want string) {
	t.Helper()

	wantJSON(t, readFile(t, path), want)
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestApprovedZipBecomesAKitInTheLibrary(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "STL_Ardanna.zip", files{"body.stl": "solid", "renders/b.jpg": "b", "renders/a.png": "a"})
	zip := readFile(t, filepath.Join(drive, "_inbox", "STL_Ardanna.zip"))
	hash := hashOf(t, filepath.Join(drive, "_inbox", "STL_Ardanna.zip"))

	status, body := approve(t, url, `{
		"producer": "Loot Studios", "collection": "Vampires", "name": "Ardanna", "tags": ["miniature", "fantasy"]
	}`)

	if status != 201 {
		t.Errorf("status is %d, want 201", status)
	}
	wantJSON(t, body, `{
		"id": 1, "name": "ardanna", "producer": "loot studios", "collection": "vampires",
		"tags": ["miniature", "fantasy"], "thumbnail": "/api/kits/1/pictures/0",
		"pictures": ["/api/kits/1/pictures/0", "/api/kits/1/pictures/1"]
	}`)
	kit := filepath.Join(drive, "library", "loot studios", "vampires", "ardanna")
	wantFiles(t, kit, files{"body.stl": "solid", "renders/b.jpg": "b", "renders/a.png": "a"})
	wantFileJSON(t, filepath.Join(kit, "kit.json"), `{
		"name": "ardanna", "producer": "loot studios", "collection": "vampires",
		"tags": ["miniature", "fantasy"], "thumbnail": "renders/a.png",
		"ingested": [{"file": "STL_Ardanna.zip", "hash": "`+hash+`"}]
	}`)
	wantInbox(t, url, `[]`)
	wantFiles(t, filepath.Join(drive, "_ingested"), files{"STL_Ardanna.zip": zip})
}

func TestKitWithoutCollectionTagsOrPicture(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "bug lord.zip", files{"body.stl": "solid"})

	status, body := approve(t, url, `{"producer": " Puppets War ", "collection": " ", "name": " Bug Lord "}`)

	if status != 201 {
		t.Errorf("status is %d, want 201", status)
	}
	wantJSON(t, body, `{
		"id": 1, "name": "bug lord", "producer": "puppets war", "collection": "", "tags": [], "pictures": []
	}`)
	kit := filepath.Join(drive, "library", "puppets war", "bug lord")
	wantFiles(t, kit, files{"body.stl": "solid"})
	kitJSON := readFile(t, filepath.Join(kit, "kit.json"))
	for _, field := range []string{"collection", "thumbnail"} {
		if strings.Contains(kitJSON, field) {
			t.Errorf("kit.json has a %s: %s", field, kitJSON)
		}
	}
}

func TestTagsTypedAsLooseBecomeLooseTags(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "ardanna.zip", files{"body.stl": "solid"})

	status, body := approve(t, url, `{
		"producer": "a", "name": "ardanna", "tags": ["miniature", "fantasy"], "looseTags": [" Terrain ", "swamp", "fantasy", ""]
	}`)

	if status != 201 {
		t.Errorf("status is %d, want 201", status)
	}
	wantJSON(t, body, `{
		"id": 1, "name": "ardanna", "producer": "a", "collection": "",
		"tags": ["miniature", "fantasy", "terrain", "swamp"], "pictures": []
	}`)
	want := `{
		"type": ["miniature", "terrain", "scenery", "bits", "base", "bust", "accessory"],
		"setting": ["fantasy", "sci-fi", "historic", "modern"],
		"loose": ["swamp", "terrain", "fantasy"]
	}`
	wantTagsFile(t, drive, want)

	startApp(t, drive)
	wantTagsFile(t, drive, want) // miniature was clicked under Type, so it is not loose
}

func TestApprovingWithoutProducerOrNameIsRefused(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "ardanna.zip", files{"body.stl": "solid"})
	before := readFiles(t, drive)

	for _, test := range []struct{ kit, message string }{
		{`{"name": "ardanna"}`, "A kit needs a producer and a name"},
		{`{"producer": "loot studios", "name": " "}`, "A kit needs a producer and a name"},
		{`ardanna`, "The request is not valid JSON"},
	} {
		status, body := approve(t, url, test.kit)

		wantRefused(t, status, body, 400, test.message)
	}
	wantUnchanged(t, drive, before)
}

func wantUnchanged(t *testing.T, folder string, before files) {
	t.Helper()

	if after := readFiles(t, folder); !maps.Equal(after, before) {
		t.Errorf("files are %q, want %q", slices.Sorted(maps.Keys(after)), slices.Sorted(maps.Keys(before)))
	}
}

func TestApprovingAnItemThatIsGoneIsNotFound(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "bugs.zip", files{"body.stl": "solid"})
	call(t, "GET", url+"/api/inbox", "")
	removeFromInbox(t, drive, "bugs.zip")

	for _, id := range []string{"0", "7", "x"} {
		status, body := call(t, "POST", url+"/api/inbox/"+id+"/approve", ardanna)

		wantRefused(t, status, body, 404, "This Inbox item or its picture is gone")
	}
}

// A zip that can't be read shows what is checked before the app looks inside.
func TestApprovingIsRefusedBeforeTheZipIsRead(t *testing.T) {
	drive := t.TempDir()
	addKit(t, drive, "loot studios/bugs", `{"name": "bugs", "producer": "loot studios", "tags": []}`)
	addFile(t, filepath.Join(drive, "library", "loot studios", "dragon", "notes.txt"), "mine")
	url := startApp(t, drive)
	addFile(t, filepath.Join(drive, "_inbox", "a.zip"), "not a zip")
	addZip(t, drive, "b.zip", files{"body.stl": "solid"})
	call(t, "GET", url+"/api/inbox", "")
	removeFromInbox(t, drive, "b.zip")

	for _, test := range []struct {
		id, kit string
		status  int
		message string
	}{
		{"0", `{"name": "ardanna"}`, 400, "A kit needs a producer and a name"},
		{"1", `{"name": "ardanna"}`, 400, "A kit needs a producer and a name"},
		{"1", `{"producer": "loot studios", "name": "bugs"}`, 404, "This Inbox item or its picture is gone"},
		{"0", `{"producer": "loot studios", "name": "bugs"}`, 409, "loot studios already has a kit named bugs"},
		{"0", `{"producer": "loot studios", "name": "dragon"}`, 409,
			"The folder loot studios/dragon already exists in the library"},
		{"0", `{"producer": "loot studios", "collection": "bugs", "name": "beetle"}`, 409,
			"The folder loot studios/bugs/beetle would be inside another kit"},
	} {
		status, body := call(t, "POST", url+"/api/inbox/"+test.id+"/approve", test.kit)

		wantRefused(t, status, body, test.status, test.message)
	}
}

func TestKitThatExistsIsRefused(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"body.stl": "first"})
	wantApproved(t, url, `{"producer": "Ærlig Studios", "collection": "Bugs", "name": "Ardanna"}`)
	addZip(t, drive, "a.zip", files{"body.stl": "second"})
	before := readFiles(t, drive)

	status, body := approve(t, url, `{"producer": "ærlig studios", "collection": "BUGS", "name": "ardanna"}`)

	wantRefused(t, status, body, 409, "ærlig studios already has a kit named ardanna")
	wantUnchanged(t, drive, before)

	// The same name in another collection is another kit.
	wantApproved(t, url, `{"producer": "Ærlig Studios", "name": "Ardanna"}`)
}

func TestFolderThatIsTakenIsRefused(t *testing.T) {
	drive := t.TempDir()
	addFile(t, filepath.Join(drive, "library", "loot studios", "ardanna", "notes.txt"), "mine")
	addFile(t, filepath.Join(drive, "library", "loot studios", "bugs", "kit.json"), `{
		"name": "bugs", "producer": "loot studios", "tags": [], "ingested": []
	}`)
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"body.stl": "solid"})
	before := readFiles(t, drive)

	status, body := approve(t, url, ardanna)
	wantRefused(t, status, body, 409, "The folder loot studios/ardanna already exists in the library")

	status, body = approve(t, url, `{"producer": "loot studios", "collection": "bugs", "name": "beetle"}`)
	wantRefused(t, status, body, 409, "The folder loot studios/bugs/beetle would be inside another kit")

	wantUnchanged(t, drive, before)
}

func TestCharactersWindowsDoesNotAllowAreOnlyReplacedInTheFolder(t *testing.T) {
	for _, test := range []struct{ name, folder string }{
		{`orc: "boss" 1/2`, "orc- -boss- 1-2"},
		{`<a>|b\\c?*`, "-a--b-c--"},
		{"j.r.", "j.r-"},
		{"..", ".-"},
	} {
		drive := t.TempDir()
		url := startApp(t, drive)
		addZip(t, drive, "a.zip", files{"body.stl": "solid"})
		name := strings.ReplaceAll(test.name, `"`, `\"`)

		wantApproved(t, url, `{"producer": "`+name+`", "collection": "`+name+`", "name": "`+name+`"}`)

		kit := filepath.Join(drive, "library", test.folder, test.folder, test.folder)
		wantFiles(t, kit, files{"body.stl": "solid"})
		wantFileJSON(t, filepath.Join(kit, "kit.json"), `{
			"name": "`+name+`", "producer": "`+name+`", "collection": "`+name+`", "tags": [],
			"ingested": [{"file": "a.zip", "hash": "`+hashOf(t, filepath.Join(drive, "_ingested", "a.zip"))+`"}]
		}`)
	}
}

func hashOf(t *testing.T, path string) string {
	t.Helper()

	hash := sha256.Sum256([]byte(readFile(t, path)))
	return hex.EncodeToString(hash[:])
}

func TestSingleRootFolderIsLeftOut(t *testing.T) {
	want := files{"body.stl": "solid", "renders/front.jpg": "front"}
	for _, test := range []struct {
		name string
		zip  files
		want files
	}{
		{"no root folder", want, want},
		{"one root folder", files{"ardanna/body.stl": "solid", "ardanna/renders/front.jpg": "front"}, want},
		{"root folder beside __MACOSX", files{
			"ardanna/body.stl": "solid", "ardanna/renders/front.jpg": "front", "__MACOSX/ardanna/._body.stl": "mac",
		}, want},
		{"only one is left out", files{"a/b/body.stl": "solid", "a/b/parts.zip": "zip"},
			files{"b/body.stl": "solid", "b/parts.zip": "zip"}},
		{"two root folders", files{"a/body.stl": "a", "b/body.stl": "b"}, files{"a/body.stl": "a", "b/body.stl": "b"}},
		{"a file beside the folder", files{"a/body.stl": "a", "b.stl": "b"}, files{"a/body.stl": "a", "b.stl": "b"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			drive := t.TempDir()
			url := startApp(t, drive)
			addZip(t, drive, "ardanna.zip", test.zip)
			addFolder(t, drive, "bugs", test.zip)

			wantApproved(t, url, ardanna)
			status, body := call(t, "POST", url+"/api/inbox/1/approve", `{"producer": "loot studios", "name": "bugs"}`)

			if status != 201 {
				t.Errorf("status is %d, want 201: %s", status, body)
			}
			wantFiles(t, filepath.Join(drive, "library", "loot studios", "ardanna"), test.want)
			wantFiles(t, filepath.Join(drive, "library", "loot studios", "bugs"), test.want)
		})
	}
}

func TestDotFoldersInZipPathsAreIgnored(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{
		"./": "", "./ardanna/": "", "./ardanna/body.stl": "solid", "./ardanna/./renders/front.jpg": "front",
		"./__MACOSX/ardanna/._body.stl": "mac",
	})

	wantApproved(t, url, ardanna)

	wantFiles(t, filepath.Join(drive, "library", "loot studios", "ardanna"), files{
		"body.stl": "solid", "renders/front.jpg": "front",
	})
}

func TestApprovedFolderIsCopiedAndThenMoved(t *testing.T) {
	contents := files{"ardanna/body.stl": "solid", "ardanna/renders/front.jpg": "front"}
	drive := t.TempDir()
	url := startApp(t, drive)
	addFolder(t, drive, "ardanna v1.5", contents)

	wantApproved(t, url, ardanna)

	kit := filepath.Join(drive, "library", "loot studios", "ardanna")
	wantFiles(t, kit, files{"body.stl": "solid", "renders/front.jpg": "front"})
	wantFileJSON(t, filepath.Join(kit, "kit.json"), `{
		"name": "ardanna", "producer": "loot studios", "tags": [], "thumbnail": "renders/front.jpg", "ingested": []
	}`)
	wantInbox(t, url, `[]`)
	wantFiles(t, filepath.Join(drive, "_ingested", "ardanna v1.5"), contents)
}

func TestKitJSONInTheZipIsNotCopied(t *testing.T) {
	for _, path := range []string{"kit.json", "./kit.json", "ardanna/kit.json", "ardanna/KIT.json", "./ardanna/kit.json"} {
		drive := t.TempDir()
		url := startApp(t, drive)
		addZip(t, drive, "a.zip", files{path: "not the app's", strings.TrimSuffix(path, filepath.Base(path)) + "body.stl": "solid"})

		wantApproved(t, url, ardanna)

		kit := filepath.Join(drive, "library", "loot studios", "ardanna")
		wantFiles(t, kit, files{"body.stl": "solid"})
		wantFileJSON(t, filepath.Join(kit, "kit.json"), `{
			"name": "ardanna", "producer": "loot studios", "tags": [],
			"ingested": [{"file": "a.zip", "hash": "`+hashOf(t, filepath.Join(drive, "_ingested", "a.zip"))+`"}]
		}`)
	}
}

func TestZipThatPointsOutsideTheKitIsRefused(t *testing.T) {
	for _, test := range []struct{ path, message string }{
		{"../evil.stl", "../evil.stl points outside the kit's folder"},
		{"a/../../evil.stl", "a/../../evil.stl points outside the kit's folder"},
		{"a/./../../evil.stl", "a/../../evil.stl points outside the kit's folder"},
		{"./../evil.stl", "../evil.stl points outside the kit's folder"},
		{"/evil.stl", "/evil.stl points outside the kit's folder"},
		{`..\evil.stl`, "../evil.stl points outside the kit's folder"},
	} {
		for _, other := range []files{{}, {"body.stl": "solid"}, {"a/body.stl": "solid"}} {
			drive := t.TempDir()
			url := startApp(t, drive)
			addZip(t, drive, "a.zip", other, files{test.path: "evil"})
			before := readFiles(t, drive)

			status, body := approve(t, url, ardanna)

			wantRefused(t, status, body, 400, test.message)
			wantUnchanged(t, drive, before)
		}
	}
}

func TestOriginalGetsANumberWhenItsNameIsTaken(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	ingested := filepath.Join(drive, "_ingested")
	addFile(t, filepath.Join(ingested, "Rock.zip"), "first")
	addFile(t, filepath.Join(ingested, "Rock (2).zip"), "second")
	addFile(t, filepath.Join(ingested, "Rock v1.5", "body.stl"), "first")
	addZip(t, drive, "Rock.zip", files{"body.stl": "solid"})
	addFolder(t, drive, "Rock v1.5", files{"body.stl": "second"})
	zip := readFile(t, filepath.Join(drive, "_inbox", "Rock.zip"))

	call(t, "GET", url+"/api/inbox", "")
	call(t, "POST", url+"/api/inbox/0/approve", `{"producer": "loot studios", "name": "a"}`)
	call(t, "POST", url+"/api/inbox/1/approve", `{"producer": "loot studios", "name": "b"}`)

	wantFiles(t, ingested, files{
		"Rock.zip":               "first",
		"Rock (2).zip":           "second",
		"Rock (3).zip":           zip,
		"Rock v1.5/body.stl":     "first",
		"Rock v1.5 (2)/body.stl": "second",
	})
}
