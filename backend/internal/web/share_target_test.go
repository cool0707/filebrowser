package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

func TestShareTargetHandlerRedirectsToApp(t *testing.T) {
	prev := settings.Config.Http.BaseURL
	settings.Config.Http.BaseURL = "/testing/"
	t.Cleanup(func() { settings.Config.Http.BaseURL = prev })

	rec := httptest.NewRecorder()
	shareTargetHandler(rec, httptest.NewRequest(http.MethodPost, "/testing/share-target", strings.NewReader("files")))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/testing/receive" {
		t.Fatalf("got %d to %q", rec.Code, rec.Header().Get("Location"))
	}
}
