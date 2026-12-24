package fd2ppv

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fd2PPVArticleHTML = `<html>
	<h1 class="work-title">3780016 <span>copy</span></h1>
	<div class="work-brief">【#102】色白コスメ店員の作品タイトル</div>
	<div class="work-original-photos">
		https://storage.example/cover.jpg
		https://preview.example/ps1.webp
		https://preview.example/ps2.webp
	</div>
	<div class="work-meta-label">カテゴリ</div><div class="work-meta-value"><span>素人</span></div>
	<div class="work-meta-label">モザイク</div><div class="work-meta-value"><span>無</span></div>
	<div class="work-meta-label">顔出し</div><div class="work-meta-value"><span>○</span></div>
	<div class="work-meta-label">配信日</div><div class="work-meta-value">2023-09-07</div>
	<div class="work-meta-label">収録時間</div><div class="work-meta-value" id="duration">00:48:57</div>
	<div class="work-meta-label">販売者</div><div class="work-meta-value"><a href="/channels/test">趣味はめ</a></div>
	<h3 class="artist-name"><a href="/actresses/1669" class="artistUrl" data-actress="1669">中田ゆめ</a></h3>
</html>`

func TestFD2PPV_GetMovieInfoByURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(fd2PPVArticleHTML))
	}))
	defer server.Close()

	info, err := New().GetMovieInfoByURL(server.URL + "/articles/3780016")
	require.NoError(t, err)
	assert.Equal(t, "3780016", info.ID)
	assert.Equal(t, "FC2-3780016", info.Number)
	assert.Equal(t, "【#102】色白コスメ店員の作品タイトル", info.Title)
	assert.Equal(t, "https://storage.example/cover.jpg", info.CoverURL)
	assert.Equal(t, "https://storage.example/cover.jpg", info.ThumbURL)
	assert.Equal(t, []string{"https://preview.example/ps1.webp", "https://preview.example/ps2.webp"}, []string(info.PreviewImages))
	assert.Equal(t, "趣味はめ", info.Maker)
	assert.Equal(t, 48, info.Runtime)
	assert.Equal(t, "2023-09-07", time.Time(info.ReleaseDate).Format("2006-01-02"))
	assert.Equal(t, []string{"素人", "無修正", "顔出し"}, []string(info.Genres))
	assert.Equal(t, []string{"中田ゆめ"}, []string(info.Actors))
	assert.True(t, info.IsValid())
}

func TestFD2PPV_GetMovieInfoByURL_MismatchedWork(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<h1 class="work-title">3780017</h1><div class="work-brief">wrong work</div>`))
	}))
	defer server.Close()

	_, err := New().GetMovieInfoByURL(server.URL + "/articles/3780016")
	assert.Error(t, err)
}
