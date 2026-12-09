package nexus

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestStorageUsesRepositoryRelativeAssetPaths(t *testing.T) {
	const repository = "rocks"
	wantFiles := []string{"example-1.0.0-1.rockspec", "example-1.0.0-1.src.rock"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const downloadPrefix = "/repository/" + repository + "/"
		var response any
		switch r.URL.Path {
		case "/service/rest/v1/repositories/" + repository:
			response = Repository{Name: repository, Format: RawRepositoryFormat}
		case "/service/rest/v1/assets":
			downloadURL := "http://" + r.Host + downloadPrefix
			response = AssetList{Items: []Asset{
				{Path: "/" + wantFiles[0], DownloadUrl: downloadURL + wantFiles[0]},
				{Path: wantFiles[1], DownloadUrl: downloadURL + wantFiles[1]},
			}}
		case downloadPrefix + wantFiles[0], downloadPrefix + wantFiles[1]:
			if _, err := io.WriteString(w, r.URL.Path[len(downloadPrefix):]); err != nil {
				t.Errorf("write asset response: %v", err)
			}
			return
		default:
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("write Nexus response: %v", err)
		}
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client, err := NewHTTPClient(&HTTPClientConfig{Address: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	storage, err := NewStorage(ctx, client, WithStorageConfig(StorageConfig{RepositoryName: repository}))
	if err != nil {
		t.Fatal(err)
	}

	checkAssets := func(t *testing.T) {
		files, err := storage.List(ctx)
		if err != nil {
			t.Fatal(err)
		}
		slices.Sort(files)
		if !slices.Equal(files, wantFiles) {
			t.Errorf("List() = %q, want %q", files, wantFiles)
		}
		for _, filename := range wantFiles {
			if err := storage.Exists(ctx, filename); err != nil {
				t.Errorf("Exists(%q): %v", filename, err)
			}
			file, err := storage.Get(ctx, filename)
			if err != nil {
				t.Errorf("Get(%q): %v", filename, err)
				continue
			}
			contents, err := io.ReadAll(file)
			file.Close()
			if err != nil || string(contents) != filename {
				t.Errorf("Get(%q) read %q, err %v", filename, contents, err)
			}
		}
	}

	t.Run("startup", checkAssets)
	if err := storage.BuildIndex(ctx); err != nil {
		t.Fatal(err)
	}
	t.Run("refresh", checkAssets)
}
