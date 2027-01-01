package web_test

import (
	"net/url"
	"path/filepath"
	"testing"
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
