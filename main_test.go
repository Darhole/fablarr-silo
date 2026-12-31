package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	sdkmanifest "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/manifest"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/Darhole/fablarr-silo/internal/pretend"
)

const key = "made-up-key"

type answer struct {
	Error   string
	Me      struct{ Limit *struct{ Left int } }
	Request struct {
		ID     int
		Status string
	}
	Requests []struct{ Title, Status string }
	Books    []struct {
		ID        string
		Audiobook *struct {
			Status string
			Mine   bool
		}
	}
}

func settings(t *testing.T, url, key string) []*pluginv1.ConfigEntry {
	value, err := structpb.NewStruct(map[string]any{"url": url, "key": key})
	if err != nil {
		t.Fatal(err)
	}
	return []*pluginv1.ConfigEntry{{Key: "connection", Value: value}}
}

func start(t *testing.T, f *pretend.Fablarr) *plugin {
	f.Key = key
	if f.Now == nil {
		f.Now = time.Now
	}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	p := &plugin{}
	if err := p.configure(t.Context(), settings(t, server.URL, key)); err != nil {
		t.Fatal(err)
	}
	return p
}

// as makes the headers Silo sends for a signed-in person.
func as(account, profile, role string) map[string]string {
	return map[string]string{"X-Silo-User-Id": account, "X-Silo-Profile-Id": profile, "X-Silo-User-Role": role, "X-Silo-Profile-Name": "Zoë Ł"}
}

func send(t *testing.T, p *plugin, who map[string]string, method, path, query, body string) (int32, answer) {
	t.Helper()
	q, _ := structpb.NewStruct(map[string]any{"q": query})
	res, err := p.Handle(t.Context(), &pluginv1.HandleHTTPRequest{Method: method, Path: path, Headers: who, Query: q, Body: []byte(body)})
	if err != nil {
		t.Fatal(err)
	}
	var a answer
	if err := json.Unmarshal(res.GetBody(), &a); err != nil {
		t.Fatalf("%s: %v", res.GetBody(), err)
	}
	return res.GetStatusCode(), a
}

func TestAskFollowWithdraw(t *testing.T) {
	p, zoe, sam := start(t, &pretend.Fablarr{}), as("7", "p1", "user"), as("8", "p1", "user")

	_, found := send(t, p, zoe, "GET", "/api/find", "salt year", "")
	if len(found.Books) != 1 || found.Books[0].Audiobook != nil {
		t.Fatalf("found %+v", found)
	}
	code, asked := send(t, p, zoe, "POST", "/api/requests", "", `{"bookId":"b6","kind":"audiobook"}`)
	if code != 200 || asked.Request.Status != "looking" || asked.Me.Limit.Left != 9 {
		t.Fatalf("asked: %d %+v", code, asked)
	}
	// Sam has the same profile ID in another account, so must see it as someone else's, and may follow it for free.
	_, found = send(t, p, sam, "GET", "/api/find", "salt year", "")
	if b := found.Books[0].Audiobook; b == nil || b.Mine {
		t.Fatalf("Sam found %+v", b)
	}
	if _, a := send(t, p, sam, "POST", "/api/requests", "", `{"bookId":"b6","kind":"audiobook"}`); a.Me.Limit.Left != 10 {
		t.Fatalf("following cost Sam a place: %+v", a)
	}
	if code, a := send(t, p, sam, "DELETE", "/api/requests/1", "", ""); code != 404 || a.Error == "" {
		t.Fatalf("Sam withdrew Zoë's request: %d", code)
	}
	if code, a := send(t, p, zoe, "DELETE", "/api/requests/1", "", ""); code != 200 || a.Me.Limit.Left != 10 {
		t.Fatalf("withdrew: %d %+v", code, a)
	}
	if _, a := send(t, p, zoe, "GET", "/api/requests", "", ""); len(a.Requests) != 0 {
		t.Fatalf("still there: %+v", a)
	}
}

func TestLimit(t *testing.T) {
	now := time.Now()
	p, zoe := start(t, &pretend.Fablarr{Now: func() time.Time { return now }}), as("7", "p1", "user")
	asks := []string{"b2 ebook", "b3 ebook", "b4 audiobook", "b4 ebook", "b5 audiobook", "b5 ebook", "b6 audiobook", "b6 ebook", "b7 audiobook", "b7 ebook", "b8 ebook"}
	ask := func(who map[string]string, i int) int32 {
		id, kind, _ := strings.Cut(asks[i], " ")
		code, _ := send(t, p, who, "POST", "/api/requests", "", `{"bookId":"`+id+`","kind":"`+kind+`"}`)
		return code
	}
	for i := range 10 {
		if code := ask(zoe, i); code != 200 {
			t.Fatalf("request %d: %d", i+1, code)
		}
	}
	if code := ask(zoe, 10); code != 409 {
		t.Fatalf("the 11th: %d", code)
	}
	for i := range 11 {
		if code := ask(as("1", "p1", "admin"), i); code != 200 {
			t.Fatalf("the admin's request %d: %d", i+1, code)
		}
	}
	now = now.Add(7 * 24 * time.Hour)
	if code := ask(zoe, 10); code != 200 {
		t.Fatalf("a week later: %d", code)
	}
}

func TestWhoMayAsk(t *testing.T) {
	p := start(t, &pretend.Fablarr{AskFirst: true, NotIDs: []string{"silo:9:p1"}})
	ask := `{"bookId":"b6","kind":"ebook"}`
	for name, c := range map[string]struct {
		who    map[string]string
		code   int32
		status string
	}{
		"waits for the admin": {as("7", "p1", "user"), 200, "waiting"},
		"the admin":           {as("1", "p1", "admin"), 200, "looking"},
		"not allowed":         {as("9", "p1", "user"), 403, ""},
		"no profile":          {as("7", "", "user"), 403, ""},
		"nobody":              {nil, 403, ""},
	} {
		if code, a := send(t, p, c.who, "POST", "/api/requests", "", ask); code != c.code || a.Request.Status != c.status {
			t.Errorf("%s: %d %+v", name, code, a)
		}
	}
}

func TestProblemsAreExplained(t *testing.T) {
	zoe := as("7", "p1", "user")
	if code, a := send(t, &plugin{}, zoe, "GET", "/api/requests", "", ""); code != 502 || !strings.Contains(a.Error, "set up") {
		t.Errorf("no settings: %d %q", code, a.Error)
	}
	p := start(t, &pretend.Fablarr{})
	// 401 would tell the page that Silo's sign-in ran out, so a wrong key must not show up as one.
	bad := &plugin{}
	server := httptest.NewServer(&pretend.Fablarr{Key: "another"})
	defer server.Close()
	_ = bad.configure(t.Context(), settings(t, server.URL, key))
	if code, a := send(t, bad, zoe, "GET", "/api/requests", "", ""); code != 502 || strings.Contains(a.Error, "key") {
		t.Errorf("wrong key: %d %q", code, a.Error)
	}
	for _, c := range [][2]string{{"POST", "/api/find"}, {"GET", "/page/index.html"}, {"DELETE", "/api/requests/../check"}, {"DELETE", "/api/requests/-1"}} {
		if code, _ := send(t, p, zoe, c[0], c[1], "", ""); code != 404 {
			t.Errorf("%s: %d", c, code)
		}
	}
}

func TestCheckConnection(t *testing.T) {
	server := httptest.NewServer(&pretend.Fablarr{Key: key})
	defer server.Close()
	elsewhere := 0
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { elsewhere++ }))
	defer other.Close()
	redirect := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusFound))
	defer redirect.Close()

	for name, c := range map[string]struct {
		url, key string
		ok       bool
	}{
		"right":          {server.URL + "/", key, true},
		"wrong key":      {server.URL, "wrong", false},
		"no key":         {server.URL, "", false},
		"no address":     {"", key, false},
		"other scheme":   {"file:///etc/passwd", key, false},
		"nothing there":  {"http://127.0.0.1:1", key, false},
		"sent elsewhere": {redirect.URL, key, false},
	} {
		res, err := (&plugin{}).TestConfiguration(t.Context(), &pluginv1.TestConfigurationRequest{Config: settings(t, c.url, c.key)})
		if err != nil || res.GetOk() != c.ok || strings.Contains(res.GetMessage(), key) || (!c.ok && res.GetMessage() == "") {
			t.Errorf("%s: %v %v", name, res, err)
		}
	}
	if elsewhere != 0 {
		t.Error("the key followed a redirect")
	}
}

func TestManifest(t *testing.T) {
	m, err := sdkmanifest.Load(manifest)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range m.GetHttpRoutes() {
		if r.GetAccess() != "authenticated" {
			t.Errorf("%s is open to %s", r.GetPath(), r.GetAccess())
		}
	}
	for path, f := range files {
		if res, err := (&plugin{}).Handle(t.Context(), &pluginv1.HandleHTTPRequest{Method: "GET", Path: path}); err != nil || len(res.GetBody()) == 0 {
			t.Errorf("%s is missing: %v", f.name, err)
		}
	}
}
