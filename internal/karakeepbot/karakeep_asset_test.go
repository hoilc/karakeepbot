package karakeepbot

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Madh93/go-karakeep"
)

func TestCreateAssetUsesContentLength(t *testing.T) {
	const fileContent = "fake png data"

	var receivedContent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST request, got %s", r.Method)
		}
		if r.URL.Path != "/api/v1/assets" {
			t.Errorf("expected path /api/v1/assets, got %s", r.URL.Path)
		}
		// A chunked request has ContentLength -1 and a Transfer-Encoding of
		// "chunked". Karakeep 0.34.x fails to parse those.
		if r.ContentLength <= 0 {
			t.Errorf("expected a positive Content-Length, got %d", r.ContentLength)
		}
		if len(r.TransferEncoding) > 0 {
			t.Errorf("expected no Transfer-Encoding, got %v", r.TransferEncoding)
		}

		file, _, err := r.FormFile("file")
		if err != nil {
			t.Errorf("failed to read file part: %v", err)
		} else {
			defer func() {
				_ = file.Close()
			}()
			data, err := io.ReadAll(file)
			if err != nil {
				t.Errorf("failed to read file content: %v", err)
			}
			receivedContent = string(data)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, `{"assetId":"asset-1","contentType":"image/png","fileName":"test.png","size":13}`)
	}))
	defer server.Close()

	client, err := karakeep.NewClientWithResponses(server.URL + "/api/v1")
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	filePath := filepath.Join(t.TempDir(), "test.png")
	if err := os.WriteFile(filePath, []byte(fileContent), 0o600); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	k := Karakeep{ClientWithResponses: client}
	asset, err := k.CreateAsset(context.Background(), filePath, "image/png")
	if err != nil {
		t.Fatalf("CreateAsset returned an error: %v", err)
	}
	if asset.AssetId != "asset-1" {
		t.Errorf("expected asset ID asset-1, got %s", asset.AssetId)
	}
	if receivedContent != fileContent {
		t.Errorf("expected file content %q, got %q", fileContent, receivedContent)
	}
}
