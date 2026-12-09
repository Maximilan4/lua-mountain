package nexus

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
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

func TestStoragePutFindsRawAssetWithLeadingSlash(t *testing.T) {
	const filename = "example-1.0.0-1.rockspec"
	var searches atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPut && r.URL.Path == "/repository/rocks/"+filename:
			w.WriteHeader(http.StatusCreated)
		case r.Method == http.MethodGet && r.URL.Path == "/service/rest/v1/search":
			result := SearchList{}
			if r.URL.Query().Get("name") == "/"+filename && searches.Add(1) > 1 {
				result.Items = []SearchItem{{Assets: []Asset{{Path: "/" + filename, Id: "example-id"}}}}
			}
			if err := json.NewEncoder(w).Encode(result); err != nil {
				t.Errorf("write Nexus response: %v", err)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewHTTPClient(&HTTPClientConfig{Address: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	storage := &Storage{
		Client: client,
		Index:  NewAssetIndex(),
		logger: slog.Default(),
		cfg:    StorageConfig{RepositoryName: "rocks"},
	}
	if err := storage.Put(context.Background(), filename, strings.NewReader("rockspec")); err != nil {
		t.Fatal(err)
	}
	if asset := storage.Index.Get(filename); asset == nil || asset.Id != "example-id" {
		t.Errorf("index entry for %q = %#v, want example-id", filename, asset)
	}
}
