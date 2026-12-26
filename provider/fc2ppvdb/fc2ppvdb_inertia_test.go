package fc2ppvdb

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFC2PPVDB_GetMovieInfoByURL(t *testing.T) {
	var partialRequested bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Inertia") == "true" {
			partialRequested = true
			assert.Equal(t, "v1", r.Header.Get("X-Inertia-Version"))
			assert.Equal(t, "Articles/Show", r.Header.Get("X-Inertia-Partial-Component"))
			assert.Equal(t, "actresses", r.Header.Get("X-Inertia-Partial-Data"))
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"component":"Articles/Show","props":{"actresses":[{"id":1,"name":"テスト女優"}]}}`))
			return
		}
		page := `{"component":"Articles/Show","version":"v1","props":{"article":{"id":10,"title":"テストタイトル","video_id":3780016,"release_date":"2023-09-07","duration":"00:48:57","image_url":"https://example.com/cover.jpg","writer":{"name":"テスト販売者"},"tags":[{"name":"タグ1"},{"name":"タグ2"}]},"actresses":[]}}`
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprintf(w, `<html><body><script data-page="app" type="application/json">%s</script></body></html>`, page)
	}))
	defer server.Close()

	info, err := New().GetMovieInfoByURL(server.URL + "/articles/3780016")
	require.NoError(t, err)
	assert.True(t, partialRequested)
	assert.Equal(t, "3780016", info.ID)
	assert.Equal(t, "FC2-3780016", info.Number)
	assert.Equal(t, "テストタイトル", info.Title)
	assert.Equal(t, "https://example.com/cover.jpg", info.CoverURL)
	assert.Equal(t, "テスト販売者", info.Maker)
	assert.Equal(t, 48, info.Runtime)
	assert.Equal(t, "2023-09-07", time.Time(info.ReleaseDate).Format("2006-01-02"))
	assert.Equal(t, []string{"タグ1", "タグ2"}, []string(info.Genres))
	assert.Equal(t, []string{"テスト女優"}, []string(info.Actors))
	assert.True(t, info.IsValid())
}

func TestFC2PPVDB_GetMovieInfoByURL_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><script data-page="app" type="application/json">{"component":"Error","props":{}}</script></html>`))
	}))
	defer server.Close()

	_, err := New().GetMovieInfoByURL(server.URL + "/articles/4137487")
	assert.Error(t, err)
}
