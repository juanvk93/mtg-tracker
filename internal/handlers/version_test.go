package handlers

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"mtg-tracker/internal/version"
)

func TestVersion(t *testing.T) {
	rec := httptest.NewRecorder()
	(&AppHandlers{}).Version(rec, httptest.NewRequest("GET", "/version", nil))

	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q: el aviso de versión nueva necesita la respuesta sin caché", cc)
	}
	var cuerpo struct{ Version string }
	if err := json.Unmarshal(rec.Body.Bytes(), &cuerpo); err != nil {
		t.Fatalf("no es JSON: %v (%s)", err, rec.Body.String())
	}
	if cuerpo.Version != version.Version {
		t.Errorf("versión %q, quiero %q", cuerpo.Version, version.Version)
	}
}
