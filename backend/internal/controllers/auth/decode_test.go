package authcontroller

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeRejectsOversizedAndTrailingJSON(t *testing.T) {
	for _, tc := range []struct {
		body   string
		status int
	}{
		{`{"email":"` + strings.Repeat("a", 17<<10) + `"}`, http.StatusRequestEntityTooLarge},
		{`{} {}`, http.StatusBadRequest},
		{`{}`, http.StatusOK},
	} {
		w := httptest.NewRecorder()
		var value credentials
		ok := decode(w, httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(tc.body)), &value)
		if w.Code != tc.status || ok != (tc.status == http.StatusOK) {
			t.Errorf("status=%d ok=%v want=%d", w.Code, ok, tc.status)
		}
	}
}
