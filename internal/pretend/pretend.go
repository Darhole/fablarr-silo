// Package pretend is a stand-in for Fablarr that follows API.md, with made-up
// books. It keeps everything in memory and contacts nothing.
package pretend

import (
	"cmp"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	limit = 10
	week  = 7 * 24 * time.Hour
)

type Fablarr struct {
	Key       string
	AskFirst  bool             // requests wait for the admin
	NotIDs    []string         // people who may not ask
	StageTime time.Duration    // how long a book is looked for, then downloaded. 0 stands still
	Now       func() time.Time // the clock, so tests can move it

	mu       sync.Mutex
	requests []request
	lastID   int
}

type where struct {
	Status string `json:"status"`
	Mine   bool   `json:"mine"`
}

type book struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Subtitle  *string  `json:"subtitle"`
	Authors   []string `json:"authors"`
	Narrators []string `json:"narrators"`
	Series    *string  `json:"series"`
	SeriesNo  *string  `json:"seriesNo"`
	Year      int      `json:"year"`
	Cover     *string  `json:"cover"`
	Audiobook *where   `json:"audiobook"`
	Ebook     *where   `json:"ebook"`
}

type request struct {
	ID          int      `json:"id"`
	Kind        string   `json:"kind"`
	Title       string   `json:"title"`
	Authors     []string `json:"authors"`
	Cover       *string  `json:"cover"`
	Status      string   `json:"status"`
	Reason      *string  `json:"reason"`
	AskedAt     int64    `json:"askedAt"`
	CanWithdraw bool     `json:"canWithdraw"`

	person, bookID string
	counts         bool
}

type me struct {
	Name   string     `json:"name"`
	CanAsk bool       `json:"canAsk"`
	Limit  *allowance `json:"limit"`
}

type allowance struct {
	Max    int    `json:"max"`
	Days   int    `json:"days"`
	Left   int    `json:"left"`
	NextAt *int64 `json:"nextAt"`
}

func (f *Fablarr) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	path, ours := strings.CutPrefix(r.URL.Path, "/api/requests/v1")
	person := r.Header.Get("X-Person-Id")
	id, one := strings.CutPrefix(path, "/requests/")
	switch {
	case !ours:
		refuse(w, 404, "Not found")
	case f.Key == "" || r.Header.Get("X-Api-Key") != f.Key:
		refuse(w, 401, "Wrong key")
	case r.Method == "GET" && path == "/check":
		answer(w, map[string]any{"app": "Fablarr", "version": 1})
	case person == "":
		refuse(w, 400, "Nobody is asking")
	case r.Method == "GET" && path == "/find":
		f.find(w, r)
	case r.Method == "GET" && path == "/requests":
		answer(w, map[string]any{"me": f.me(r), "requests": f.of(person)})
	case r.Method == "POST" && path == "/requests":
		f.ask(w, r)
	case r.Method == "DELETE" && one:
		f.withdraw(w, r, id)
	default:
		refuse(w, 404, "Not found")
	}
}

func (f *Fablarr) find(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if q == "" || len(q) > 200 {
		refuse(w, 400, "Type a title or an author")
		return
	}
	found := []book{}
	for _, b := range books {
		text := b.Title + " " + strings.Join(b.Authors, " ")
		if b.Series != nil {
			text += " " + *b.Series
		}
		if strings.Contains(strings.ToLower(text), q) {
			b.Audiobook = f.where(b, "audiobook", r.Header.Get("X-Person-Id"))
			b.Ebook = f.where(b, "ebook", r.Header.Get("X-Person-Id"))
			found = append(found, b)
		}
	}
	answer(w, map[string]any{"books": found})
}

func (f *Fablarr) ask(w http.ResponseWriter, r *http.Request) {
	var want struct{ BookID, Kind string }
	if json.NewDecoder(r.Body).Decode(&want) != nil || (want.Kind != "audiobook" && want.Kind != "ebook") {
		refuse(w, 400, "Choose audiobook or ebook")
		return
	}
	at := slices.IndexFunc(books, func(b book) bool { return b.ID == want.BookID })
	if at < 0 {
		refuse(w, 404, "That search has expired. Search again.")
		return
	}
	b, person := books[at], r.Header.Get("X-Person-Id")
	for _, q := range f.of(person) {
		if q.bookID == b.ID && q.Kind == want.Kind {
			answer(w, map[string]any{"request": q, "me": f.me(r)})
			return
		}
	}
	m := f.me(r)
	joins := f.where(b, want.Kind, person) != nil
	if !m.CanAsk {
		refuse(w, 403, "You can't ask for books here. Ask the server's admin.")
		return
	}
	if !joins && m.Limit != nil && m.Limit.Left == 0 {
		refuse(w, 409, "You've used all your requests for now.")
		return
	}
	f.lastID++
	q := request{
		ID: f.lastID, Kind: want.Kind, Title: b.Title, Authors: b.Authors, Cover: b.Cover, Status: "looking",
		AskedAt: f.Now().UnixMilli(), person: person, bookID: b.ID, counts: !joins,
	}
	if f.AskFirst && !joins && r.Header.Get("X-Person-Admin") != "true" {
		q.Status = "waiting"
	}
	f.requests = append(f.requests, q)
	answer(w, map[string]any{"request": f.now(q), "me": f.me(r)})
}

func (f *Fablarr) withdraw(w http.ResponseWriter, r *http.Request, id string) {
	at := slices.IndexFunc(f.requests, func(q request) bool {
		return strconv.Itoa(q.ID) == id && q.person == r.Header.Get("X-Person-Id")
	})
	if at < 0 {
		refuse(w, 404, "That request isn't there any more.")
		return
	}
	if !f.now(f.requests[at]).CanWithdraw {
		refuse(w, 409, "It's too late to withdraw that one.")
		return
	}
	f.requests = slices.Delete(f.requests, at, at+1)
	answer(w, map[string]any{"me": f.me(r)})
}

// now works out how far a request has come.
func (f *Fablarr) now(q request) request {
	stages := []string{"looking", "downloading", "available"}
	if w := library[q.bookID+" "+q.Kind]; w != "" {
		q.Status = w
	} else if q.Status == "looking" && f.StageTime > 0 {
		q.Status = stages[min(2, f.Now().Sub(time.UnixMilli(q.AskedAt))/f.StageTime)]
	}
	q.CanWithdraw = q.Status == "waiting" || q.Status == "looking"
	return q
}

// of lists one person's requests, newest first.
func (f *Fablarr) of(person string) []request {
	mine := []request{}
	for _, q := range slices.Backward(f.requests) {
		if q.person == person {
			mine = append(mine, f.now(q))
		}
	}
	return mine
}

func (f *Fablarr) where(b book, kind, person string) *where {
	var found *where
	if s := library[b.ID+" "+kind]; s != "" {
		found = &where{Status: s}
	}
	for _, q := range f.requests {
		if q.bookID != b.ID || q.Kind != kind {
			continue
		}
		if q.person == person {
			return &where{Status: f.now(q).Status, Mine: true}
		}
		if s := f.now(q).Status; s != "waiting" && s != "declined" {
			found = &where{Status: s}
		}
	}
	return found
}

func (f *Fablarr) me(r *http.Request) me {
	person := r.Header.Get("X-Person-Id")
	name, _ := url.PathUnescape(r.Header.Get("X-Person-Name"))
	m := me{Name: cmp.Or(name, "Reader"), CanAsk: !slices.Contains(f.NotIDs, person)}
	if r.Header.Get("X-Person-Admin") == "true" {
		return m
	}
	m.Limit = &allowance{Max: limit, Days: 7, Left: limit}
	for _, q := range f.requests { // oldest first
		if q.person != person || !q.counts || f.Now().Sub(time.UnixMilli(q.AskedAt)) >= week {
			continue
		}
		if m.Limit.NextAt == nil {
			m.Limit.NextAt = new(q.AskedAt + week.Milliseconds())
		}
		m.Limit.Left--
	}
	return m
}

func answer(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func refuse(w http.ResponseWriter, status int, sentence string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": sentence})
}
