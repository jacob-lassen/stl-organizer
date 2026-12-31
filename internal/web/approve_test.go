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
		"id": 1, "name": "Ardanna", "producer": "Loot Studios", "collection": "Vampires",
		"tags": ["miniature", "fantasy"], "thumbnail": "/api/kits/1/pictures/0",
		"pictures": ["/api/kits/1/pictures/0", "/api/kits/1/pictures/1"]
	}`)
	kit := filepath.Join(drive, "library", "Loot Studios", "Vampires", "Ardanna")
	wantFiles(t, kit, files{"body.stl": "solid", "renders/b.jpg": "b", "renders/a.png": "a"})
	wantFileJSON(t, filepath.Join(kit, "kit.json"), `{
		"name": "Ardanna", "producer": "Loot Studios", "collection": "Vampires",
		"tags": ["miniature", "fantasy"], "thumbnail": "renders/a.png",
		"ingested": [{"file": "STL_Ardanna.zip", "hash": "`+hash+`"}]
	}`)
	wantInbox(t, url, `[]`)
	wantFiles(t, filepath.Join(drive, "_ingested"), files{"STL_Ardanna.zip": zip})
}

func TestKitWithoutCollectionTagsOrPicture(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "Bug Lord.zip", files{"body.stl": "solid"})

	status, body := approve(t, url, `{"producer": " Puppets War ", "collection": " ", "name": " Bug Lord "}`)

	if status != 201 {
		t.Errorf("status is %d, want 201", status)
	}
	wantJSON(t, body, `{
		"id": 1, "name": "Bug Lord", "producer": "Puppets War", "collection": "", "tags": [], "pictures": []
	}`)
	kit := filepath.Join(drive, "library", "Puppets War", "Bug Lord")
	wantFiles(t, kit, files{"body.stl": "solid"})
	kitJSON := readFile(t, filepath.Join(kit, "kit.json"))
	for _, field := range []string{"collection", "thumbnail"} {
		if strings.Contains(kitJSON, field) {
			t.Errorf("kit.json has a %s: %s", field, kitJSON)
		}
	}
}

func TestApprovingWithoutProducerOrNameIsRefused(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "Ardanna.zip", files{"body.stl": "solid"})
	before := readFiles(t, drive)

	for _, test := range []struct{ kit, message string }{
		{`{"name": "Ardanna"}`, "A kit needs a producer and a name"},
		{`{"producer": "Loot Studios", "name": " "}`, "A kit needs a producer and a name"},
		{`Ardanna`, "The request is not valid JSON"},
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
	addZip(t, drive, "Bugs.zip", files{"body.stl": "solid"})
	call(t, "GET", url+"/api/inbox", "")
	removeFromInbox(t, drive, "Bugs.zip")

	for _, id := range []string{"0", "7", "x"} {
		status, body := call(t, "POST", url+"/api/inbox/"+id+"/approve", ardanna)

		wantRefused(t, status, body, 404, "This Inbox item or its picture is gone")
	}
}

// A zip that can't be read shows what is checked before the app looks inside.
func TestApprovingIsRefusedBeforeTheZipIsRead(t *testing.T) {
	drive := t.TempDir()
	addKit(t, drive, "Loot Studios/Bugs", `{"name": "Bugs", "producer": "Loot Studios", "tags": []}`)
	addFile(t, filepath.Join(drive, "library", "Loot Studios", "Dragon", "notes.txt"), "mine")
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
		{"0", `{"name": "Ardanna"}`, 400, "A kit needs a producer and a name"},
		{"1", `{"name": "Ardanna"}`, 400, "A kit needs a producer and a name"},
		{"1", `{"producer": "Loot Studios", "name": "Bugs"}`, 404, "This Inbox item or its picture is gone"},
		{"0", `{"producer": "Loot Studios", "name": "Bugs"}`, 409, "Loot Studios already has a kit named Bugs"},
		{"0", `{"producer": "Loot Studios", "name": "Dragon"}`, 409,
			"The folder Loot Studios/Dragon already exists in the library"},
		{"0", `{"producer": "Loot Studios", "collection": "Bugs", "name": "Beetle"}`, 409,
			"The folder Loot Studios/Bugs/Beetle would be inside another kit"},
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

	wantRefused(t, status, body, 409, "Ærlig Studios already has a kit named Ardanna")
	wantUnchanged(t, drive, before)

	// The same name in another collection is another kit.
	wantApproved(t, url, `{"producer": "Ærlig Studios", "name": "Ardanna"}`)
}

func TestFolderThatIsTakenIsRefused(t *testing.T) {
	drive := t.TempDir()
	addFile(t, filepath.Join(drive, "library", "Loot Studios", "Ardanna", "notes.txt"), "mine")
	addFile(t, filepath.Join(drive, "library", "Loot Studios", "Bugs", "kit.json"), `{
		"name": "Bugs", "producer": "Loot Studios", "tags": [], "ingested": []
	}`)
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{"body.stl": "solid"})
	before := readFiles(t, drive)

	status, body := approve(t, url, ardanna)
	wantRefused(t, status, body, 409, "The folder Loot Studios/Ardanna already exists in the library")

	status, body = approve(t, url, `{"producer": "Loot Studios", "collection": "Bugs", "name": "Beetle"}`)
	wantRefused(t, status, body, 409, "The folder Loot Studios/Bugs/Beetle would be inside another kit")

	wantUnchanged(t, drive, before)
}

func TestCharactersWindowsDoesNotAllowAreOnlyReplacedInTheFolder(t *testing.T) {
	for _, test := range []struct{ name, folder string }{
		{`Orc: "Boss" 1/2`, "Orc- -Boss- 1-2"},
		{`<a>|b\\c?*`, "-a--b-c--"},
		{"J.R.", "J.R-"},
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
		{"one root folder", files{"Ardanna/body.stl": "solid", "Ardanna/renders/front.jpg": "front"}, want},
		{"root folder beside __MACOSX", files{
			"Ardanna/body.stl": "solid", "Ardanna/renders/front.jpg": "front", "__MACOSX/Ardanna/._body.stl": "mac",
		}, want},
		{"only one is left out", files{"a/b/body.stl": "solid", "a/b/parts.zip": "zip"},
			files{"b/body.stl": "solid", "b/parts.zip": "zip"}},
		{"two root folders", files{"a/body.stl": "a", "b/body.stl": "b"}, files{"a/body.stl": "a", "b/body.stl": "b"}},
		{"a file beside the folder", files{"a/body.stl": "a", "b.stl": "b"}, files{"a/body.stl": "a", "b.stl": "b"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			drive := t.TempDir()
			url := startApp(t, drive)
			addZip(t, drive, "Ardanna.zip", test.zip)
			addFolder(t, drive, "Bugs", test.zip)

			wantApproved(t, url, ardanna)
			status, body := call(t, "POST", url+"/api/inbox/1/approve", `{"producer": "Loot Studios", "name": "Bugs"}`)

			if status != 201 {
				t.Errorf("status is %d, want 201: %s", status, body)
			}
			wantFiles(t, filepath.Join(drive, "library", "Loot Studios", "Ardanna"), test.want)
			wantFiles(t, filepath.Join(drive, "library", "Loot Studios", "Bugs"), test.want)
		})
	}
}

func TestDotFoldersInZipPathsAreIgnored(t *testing.T) {
	drive := t.TempDir()
	url := startApp(t, drive)
	addZip(t, drive, "a.zip", files{
		"./": "", "./Ardanna/": "", "./Ardanna/body.stl": "solid", "./Ardanna/./renders/front.jpg": "front",
		"./__MACOSX/Ardanna/._body.stl": "mac",
	})

	wantApproved(t, url, ardanna)

	wantFiles(t, filepath.Join(drive, "library", "Loot Studios", "Ardanna"), files{
		"body.stl": "solid", "renders/front.jpg": "front",
	})
}

func TestApprovedFolderIsCopiedAndThenMoved(t *testing.T) {
	contents := files{"Ardanna/body.stl": "solid", "Ardanna/renders/front.jpg": "front"}
	drive := t.TempDir()
	url := startApp(t, drive)
	addFolder(t, drive, "Ardanna v1.5", contents)

	wantApproved(t, url, ardanna)

	kit := filepath.Join(drive, "library", "Loot Studios", "Ardanna")
	wantFiles(t, kit, files{"body.stl": "solid", "renders/front.jpg": "front"})
	wantFileJSON(t, filepath.Join(kit, "kit.json"), `{
		"name": "Ardanna", "producer": "Loot Studios", "tags": [], "thumbnail": "renders/front.jpg", "ingested": []
	}`)
	wantInbox(t, url, `[]`)
	wantFiles(t, filepath.Join(drive, "_ingested", "Ardanna v1.5"), contents)
}

func TestKitJSONInTheZipIsNotCopied(t *testing.T) {
	for _, path := range []string{"kit.json", "./kit.json", "Ardanna/kit.json", "Ardanna/KIT.json", "./Ardanna/kit.json"} {
		drive := t.TempDir()
		url := startApp(t, drive)
		addZip(t, drive, "a.zip", files{path: "not the app's", strings.TrimSuffix(path, filepath.Base(path)) + "body.stl": "solid"})

		wantApproved(t, url, ardanna)

		kit := filepath.Join(drive, "library", "Loot Studios", "Ardanna")
		wantFiles(t, kit, files{"body.stl": "solid"})
		wantFileJSON(t, filepath.Join(kit, "kit.json"), `{
			"name": "Ardanna", "producer": "Loot Studios", "tags": [],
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
	call(t, "POST", url+"/api/inbox/0/approve", `{"producer": "Loot Studios", "name": "a"}`)
	call(t, "POST", url+"/api/inbox/1/approve", `{"producer": "Loot Studios", "name": "b"}`)

	wantFiles(t, ingested, files{
		"Rock.zip":               "first",
		"Rock (2).zip":           "second",
		"Rock (3).zip":           zip,
		"Rock v1.5/body.stl":     "first",
		"Rock v1.5 (2)/body.stl": "second",
	})
}
