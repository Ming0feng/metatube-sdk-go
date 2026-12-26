package fc2ppvdb

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/gocolly/colly/v2"
	"golang.org/x/text/language"

	"github.com/metatube-community/metatube-sdk-go/common/parser"
	"github.com/metatube-community/metatube-sdk-go/model"
	"github.com/metatube-community/metatube-sdk-go/provider"
	"github.com/metatube-community/metatube-sdk-go/provider/fc2/fc2util"
	"github.com/metatube-community/metatube-sdk-go/provider/internal/scraper"
)

var _ provider.MovieProvider = (*FC2PPVDB)(nil)

const (
	Name     = "FC2PPVDB"
	Priority = 1000 - 2
)

const (
	baseURL  = "https://fc2cmadb.com/"
	movieURL = "https://fc2cmadb.com/articles/%s"

	inertiaComponent = "Articles/Show"
)

type FC2PPVDB struct {
	*scraper.Scraper
}

type inertiaArticle struct {
	ID          int            `json:"id"`
	Title       string         `json:"title"`
	VideoID     int            `json:"video_id"`
	ReleaseDate string         `json:"release_date"`
	Duration    string         `json:"duration"`
	ImageURL    string         `json:"image_url"`
	Writer      *inertiaWriter `json:"writer"`
	Tags        []inertiaTag   `json:"tags"`
}

type inertiaWriter struct {
	Name string `json:"name"`
}

type inertiaTag struct {
	Name string `json:"name"`
}

type inertiaActress struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// inertiaPage is the Inertia payload embedded in fc2cmadb pages.
type inertiaPage struct {
	Component string `json:"component"`
	Version   string `json:"version"`
	Props     struct {
		Article   *inertiaArticle  `json:"article"`
		Actresses []inertiaActress `json:"actresses"`
	} `json:"props"`
}

// inertiaPartial is the response of an Inertia partial reload request.
type inertiaPartial struct {
	Props struct {
		Actresses []inertiaActress `json:"actresses"`
	} `json:"props"`
}

func New() *FC2PPVDB {
	return &FC2PPVDB{scraper.NewDefaultScraper(Name, baseURL, Priority, language.Japanese)}
}

func (fc2ppvdb *FC2PPVDB) NormalizeMovieID(id string) string {
	return fc2util.ParseNumber(id)
}

func (fc2ppvdb *FC2PPVDB) GetMovieInfoByID(id string) (info *model.MovieInfo, err error) {
	return fc2ppvdb.GetMovieInfoByURL(fmt.Sprintf(movieURL, id))
}

func (fc2ppvdb *FC2PPVDB) ParseMovieIDFromURL(rawURL string) (string, error) {
	homepage, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	return path.Base(homepage.Path), nil
}

func (fc2ppvdb *FC2PPVDB) GetMovieInfoByURL(rawURL string) (info *model.MovieInfo, err error) {
	id, err := fc2ppvdb.ParseMovieIDFromURL(rawURL)
	if err != nil {
		return
	}

	info = &model.MovieInfo{
		ID:            id,
		Number:        fmt.Sprintf("FC2-%s", id),
		Provider:      fc2ppvdb.Name(),
		Homepage:      rawURL,
		Actors:        []string{},
		PreviewImages: []string{},
		Genres:        []string{},
	}

	c := fc2ppvdb.ClonedCollector()

	var version string
	var found bool
	c.OnXML(`//script[@type="application/json"]`, func(e *colly.XMLElement) {
		var page inertiaPage
		if json.Unmarshal([]byte(e.Text), &page) != nil {
			return
		}
		if page.Props.Article == nil {
			return
		}
		article := page.Props.Article
		if strconv.Itoa(article.VideoID) != id {
			return
		}
		if component := strings.TrimSpace(page.Component); component != "" && component != inertiaComponent {
			return
		}
		found = true
		version = strings.TrimSpace(page.Version)

		info.Title = strings.TrimSpace(article.Title)
		info.ReleaseDate = parser.ParseDate(article.ReleaseDate)
		info.Runtime = parser.ParseRuntime(article.Duration)
		info.CoverURL = article.ImageURL
		if article.Writer != nil {
			info.Maker = strings.TrimSpace(article.Writer.Name)
		}
		for _, tag := range article.Tags {
			if name := strings.TrimSpace(tag.Name); name != "" {
				info.Genres = append(info.Genres, name)
			}
		}
		appendActressNames(info, page.Props.Actresses)
	})

	err = c.Visit(info.Homepage)
	if err != nil {
		return
	}
	if !found {
		return nil, provider.ErrInfoNotFound
	}

	// Actresses are a deferred Inertia prop; request them with a partial reload.
	if version != "" {
		fc2ppvdb.fetchActresses(info, version)
	}
	return
}

func (fc2ppvdb *FC2PPVDB) fetchActresses(info *model.MovieInfo, version string) {
	if len(info.Actors) > 0 {
		return
	}
	d := fc2ppvdb.ClonedCollector()
	d.OnResponse(func(r *colly.Response) {
		var partial inertiaPartial
		if json.Unmarshal(r.Body, &partial) == nil {
			appendActressNames(info, partial.Props.Actresses)
		}
	})

	headers := http.Header{}
	headers.Set("X-Inertia", "true")
	headers.Set("X-Inertia-Version", version)
	headers.Set("X-Inertia-Partial-Component", inertiaComponent)
	headers.Set("X-Inertia-Partial-Data", "actresses")
	headers.Set("Accept", "text/html, application/xhtml+xml")
	headers.Set("Referer", info.Homepage)
	// Best effort: the page is still usable if the actress request fails.
	_ = d.Request(http.MethodGet, info.Homepage, nil, nil, headers)
}

func appendActressNames(info *model.MovieInfo, actresses []inertiaActress) {
	if len(actresses) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(info.Actors))
	for _, name := range info.Actors {
		seen[name] = struct{}{}
	}
	for _, actress := range actresses {
		name := strings.TrimSpace(actress.Name)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		info.Actors = append(info.Actors, name)
	}
}

func init() {
	provider.Register(Name, New)
}
