package app

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAllianceLogoSaveServeRemove(t *testing.T) {
	setupMobileTestDB(t)
	put := func(body []byte) int {
		w := httptest.NewRecorder()
		saveAllianceLogo(w, asTestAdmin(httptest.NewRequest("PUT", "/api/alliance-logo", bytes.NewReader(body))))
		return w.Code
	}
	get := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		getAllianceLogo(w, httptest.NewRequest("GET", "/api/alliance-logo", nil))
		return w
	}
	png := []byte("\x89PNG\r\n\x1a\nrest")
	if got := put([]byte("<svg onload=alert(1)>")); got != http.StatusBadRequest {
		t.Errorf("a file that is no picture answered %d", got)
	}
	if got := put(png); got != http.StatusNoContent {
		t.Fatalf("save answered %d", got)
	}
	if w := get(); w.Header().Get("Content-Type") != "image/png" || !bytes.Equal(w.Body.Bytes(), png) {
		t.Errorf("served %q as %q", w.Body.Bytes(), w.Header().Get("Content-Type"))
	}
	put(nil)
	if got := get().Code; got != http.StatusNotFound {
		t.Errorf("after removing it the logo answered %d", got)
	}
}
