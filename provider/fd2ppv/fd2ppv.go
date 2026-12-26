package fd2ppv

import (
	"bytes"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/gocolly/colly/v2"
	"golang.org/x/text/language"

	"github.com/metatube-community/metatube-sdk-go/common/parser"
	"github.com/metatube-community/metatube-sdk-go/model"
	"github.com/metatube-community/metatube-sdk-go/provider"
	"github.com/metatube-community/metatube-sdk-go/provider/fc2/fc2util"
	"github.com/metatube-community/metatube-sdk-go/provider/internal/scraper"
)

var _ provider.MovieProvider = (*FD2PPV)(nil)

const (
	Name     = "FD2PPV"
	Priority = 1000 - 3
)

const (
	baseURL  = "https://fd2ppv.cc/"
	movieURL = "https://fd2ppv.cc/articles/%s"
)

var numberPattern = regexp.MustCompile(`\d{5,10}`)

type FD2PPV struct {
	*scraper.Scraper
}

func New() *FD2PPV {
	return &FD2PPV{scraper.NewDefaultScraper(Name, baseURL, Priority, language.Japanese,
		scraper.WithHeaders(map[string]string{
			"Accept-Language": "ja,en-US;q=0.9,en;q=0.8",
			"Referer":         baseURL,
		}),
	)}
}

func (fd2ppv *FD2PPV) NormalizeMovieID(id string) string {
	return fc2util.ParseNumber(id)
}

func (fd2ppv *FD2PPV) GetMovieInfoByID(id string) (info *model.MovieInfo, err error) {
	return fd2ppv.GetMovieInfoByURL(fmt.Sprintf(movieURL, id))
}

func (fd2ppv *FD2PPV) ParseMovieIDFromURL(rawURL string) (string, error) {
	homepage, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	return path.Base(strings.TrimRight(homepage.Path, "/")), nil
}

func (fd2ppv *FD2PPV) GetMovieInfoByURL(rawURL string) (info *model.MovieInfo, err error) {
	id, err := fd2ppv.ParseMovieIDFromURL(rawURL)
	if err != nil {
		return
	}
	id = fc2util.ParseNumber(id)
	if id == "" {
		return nil, provider.ErrInvalidURL
	}

	info = &model.MovieInfo{
		ID:            id,
		Number:        fmt.Sprintf("FC2-%s", id),
		Provider:      fd2ppv.Name(),
		Homepage:      rawURL,
		Actors:        []string{},
		PreviewImages: []string{},
		Genres:        []string{},
	}

	c := fd2ppv.ClonedCollector()
	var parseErr error
	c.OnResponse(func(r *colly.Response) {
		parseErr = parseMovieHTML(r.Body, info)
	})

	if err = c.Visit(info.Homepage); err != nil {
		return
	}
	if parseErr != nil {
		return nil, parseErr
	}
	return
}

// parseMovieHTML extracts metadata from a fd2ppv article page.
func parseMovieHTML(body []byte, info *model.MovieInfo) error {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return err
	}

	// The work title holds the FC2 video id; validate it against the request.
	workTitle := strings.TrimSpace(doc.Find(".work-title").First().Text())
	if numberPattern.FindString(workTitle) != info.ID {
		return provider.ErrInfoNotFound
	}

	title := strings.TrimSpace(doc.Find(".work-brief").First().Text())
	if title == "" {
		return provider.ErrInfoNotFound
	}
	info.Title = title

	photos := parsePhotoURLs(doc.Find(".work-original-photos").First().Text())
	if len(photos) > 0 {
		info.CoverURL = photos[0]
		info.ThumbURL = photos[0]
		if len(photos) > 1 {
			info.PreviewImages = append(info.PreviewImages[:0], photos[1:]...)
		}
	}

	doc.Find(".work-meta-label").Each(func(_ int, s *goquery.Selection) {
		label := strings.TrimSpace(s.Text())
		value := strings.TrimSpace(s.Next().Text())
		if value == "" {
			return
		}
		switch label {
		case "配信日":
			info.ReleaseDate = parser.ParseDate(value)
		case "収録時間":
			info.Runtime = parser.ParseRuntime(value)
		case "販売者":
			info.Maker = value
		case "カテゴリ":
			appendUnique(&info.Genres, value)
		case "モザイク":
			switch value {
			case "無":
				appendUnique(&info.Genres, "無修正")
			case "有":
				appendUnique(&info.Genres, "有碼")
			}
		case "顔出し":
			if value == "○" {
				appendUnique(&info.Genres, "顔出し")
			}
		}
	})

	doc.Find(`a[href*="/actresses/"], a[data-actress]`).Each(func(_ int, s *goquery.Selection) {
		if name := strings.TrimSpace(s.Text()); name != "" {
			appendUnique(&info.Actors, name)
		}
	})
	return nil
}

func parsePhotoURLs(text string) []string {
	var photos []string
	seen := make(map[string]struct{})
	for _, raw := range strings.Fields(text) {
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			continue
		}
		switch strings.ToLower(path.Ext(u.Path)) {
		case ".jpg", ".jpeg", ".png", ".webp":
		default:
			continue
		}
		if _, ok := seen[raw]; ok {
			continue
		}
		seen[raw] = struct{}{}
		photos = append(photos, raw)
	}
	return photos
}

func appendUnique[T ~[]string](list *T, value string) {
	for _, v := range *list {
		if v == value {
			return
		}
	}
	*list = append(*list, value)
}

func init() {
	provider.Register(Name, New)
}
