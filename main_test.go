package main

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	sdkmanifest "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/manifest"
	"google.golang.org/protobuf/types/known/structpb"
)

const key = "made-up-key"

// pretend stands in for Fablarr. It gives one answer and remembers the last call.
type pretend struct {
	status int
	answer string
	call   string // method, address and body
	from   http.Header
}

func (f *pretend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.call, f.from = strings.TrimSpace(r.Method+" "+r.URL.String()+" "+string(body)), r.Header
	w.WriteHeader(f.status)
	_, _ = io.WriteString(w, f.answer)
}

func start(t *testing.T, status int, answer string) (*plugin, *pretend) {
	f := &pretend{status: status, answer: answer}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	p := &plugin{}
	if err := p.configure(t.Context(), settings(server.URL, key)); err != nil {
		t.Fatal(err)
	}
	return p, f
}

func settings(url, key string) []*pluginv1.ConfigEntry {
	value, _ := structpb.NewStruct(map[string]any{"url": url, "key": key})
	return []*pluginv1.ConfigEntry{{Key: "connection", Value: value}}
}

// zoe is what Silo says about a signed-in person.
func zoe() map[string]string {
	return map[string]string{"X-Silo-User-Id": "7", "X-Silo-Profile-Id": "p1", "X-Silo-User-Role": "user", "X-Silo-Profile-Name": "Zoë", "X-Silo-User-Name": "sam", "Content-Type": "application/json"}
}

// send calls the plugin as Zoë's page does.
func send(t *testing.T, p *plugin, who map[string]string, method, path, body string) (int32, string) {
	t.Helper()
	query, _ := structpb.NewStruct(map[string]any{"q": "salt & year", "person": "silo:7:p1"})
	res, err := p.Handle(t.Context(), &pluginv1.HandleHTTPRequest{Method: method, Path: path, Headers: who, Query: query, Body: []byte(body)})
	if err != nil {
		t.Fatal(err)
	}
	return res.GetStatusCode(), string(res.GetBody())
}

func TestCallsReachFablarr(t *testing.T) {
	p, f := start(t, 200, `{"fine":true}`)
	for _, c := range []struct{ method, path, body, want string }{
		{"GET", "/api/find", "", "GET /api/requests/v1/find?q=salt+%26+year"},
		{"GET", "/api/requests", "", "GET /api/requests/v1/requests"},
		{"POST", "/api/requests", `{"bookId":"b6","kind":"ebook","admin":true}`, `POST /api/requests/v1/requests {"bookId":"b6","kind":"ebook"}`},
		{"DELETE", "/api/requests/41", "", "DELETE /api/requests/v1/requests/41"},
	} {
		if code, body := send(t, p, zoe(), c.method, c.path, c.body); code != 200 || body != f.answer || f.call != c.want {
			t.Errorf("%s %s: %d %s, called %s", c.method, c.path, code, body, f.call)
		}
	}
	for name, want := range map[string]string{"X-Api-Key": key, "X-Person-Id": "silo:7:p1", "X-Person-Name": "Zo%C3%AB%20%28sam%29", "X-Person-Admin": "false"} {
		if got := f.from.Get(name); got != want {
			t.Errorf("%s was %q", name, got)
		}
	}
	admin := zoe()
	admin["X-Silo-User-Role"] = "admin"
	if send(t, p, admin, "GET", "/api/requests", ""); f.from.Get("X-Person-Admin") != "true" {
		t.Error("the admin wasn't passed on")
	}
}

func TestLowercaseContentType(t *testing.T) {
	p, _ := start(t, 200, "{}")
	headers := zoe()
	delete(headers, "Content-Type")
	headers["content-type"] = "application/json"
	if code, _ := send(t, p, headers, "POST", "/api/requests", `{"bookId":"b6","kind":"ebook"}`); code != 200 {
		t.Fatalf("lowercase content-type returned %d", code)
	}
}

func TestCallsThatStopHere(t *testing.T) {
	p, f := start(t, 200, `{}`)
	noProfile, sam, plain := zoe(), zoe(), zoe()
	plain["Content-Type"] = "text/plain"
	delete(noProfile, "X-Silo-Profile-Id")
	sam["X-Silo-User-Id"] = "8" // has signed in since Zoë opened the page
	for _, c := range []struct {
		name         string
		who          map[string]string
		method, path string
		code         int32
	}{
		{"nobody", nil, "GET", "/api/requests", 403},
		{"no profile", noProfile, "GET", "/api/requests", 403},
		{"someone else", sam, "POST", "/api/requests", 409},
		{"unreadable", zoe(), "POST", "/api/requests", 400},
		{"not sent as JSON", plain, "POST", "/api/requests", 415},
		{"wrong method", zoe(), "POST", "/api/find", 404},
		{"not a page file", zoe(), "GET", "/page/index.html", 404},
		{"not a number", zoe(), "DELETE", "/api/requests/../check", 404},
	} {
		if code, body := send(t, p, c.who, c.method, c.path, ""); code != c.code || !strings.Contains(body, `"error"`) || f.call != "" {
			t.Errorf("%s: %d %s, called %q", c.name, code, body, f.call)
		}
	}
	if code, _ := send(t, &plugin{}, zoe(), "GET", "/api/requests", ""); code != 502 {
		t.Errorf("no settings: %d", code)
	}
}

func TestRefusals(t *testing.T) {
	for _, c := range []struct {
		status int
		answer string
		code   int32
		says   string
	}{
		{409, `{"error":"You've used all your requests"}`, 409, "used all"},
		// To the page, 401 means that Silo's sign-in ran out.
		{401, `{"error":"Request key needed"}`, 502, "isn't answering"},
		{500, "oops", 502, "isn't answering"},
		{302, "", 502, "isn't answering"},
		{200, "<html>", 502, "isn't answering"},
	} {
		p, _ := start(t, c.status, c.answer)
		if code, body := send(t, p, zoe(), "GET", "/api/requests", ""); code != c.code || !strings.Contains(body, c.says) {
			t.Errorf("%d %s: %d %s", c.status, c.answer, code, body)
		}
	}
}

func TestCheckConnection(t *testing.T) {
	const right = `{"app":"Fablarr","version":1}`
	for _, c := range []struct {
		name, answer string
		status       int
		says         string
	}{
		{"right", right, 200, ""},
		{"wrong key", `{"error":"Request key needed"}`, 401, "didn't accept"},
		{"another app", `{}`, 200, "isn't a version"},
	} {
		server := httptest.NewServer(&pretend{status: c.status, answer: c.answer})
		check(t, c.name, server.URL+"/", key, c.says)
		server.Close()
	}
	check(t, "no key", "http://fablarr:8787", " ", "key is missing")
	check(t, "no address", "", key, "should look like")
	check(t, "not a web address", "file:///etc/passwd", key, "should look like")
	check(t, "nothing there", "http://127.0.0.1:1", key, "couldn't reach")
}

func check(t *testing.T, name, url, key, says string) {
	t.Helper()
	res, err := (&plugin{}).TestConfiguration(t.Context(), &pluginv1.TestConfigurationRequest{Config: settings(url, key)})
	if err != nil || res.GetOk() != (says == "") || !strings.Contains(res.GetMessage(), says) {
		t.Errorf("%s: %v %v", name, res, err)
	}
}

func TestManifestAndPage(t *testing.T) {
	m, err := sdkmanifest.Load(manifest)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range m.GetHttpRoutes() {
		if r.GetAccess() != "authenticated" {
			t.Errorf("%s is open to %s", r.GetPath(), r.GetAccess())
		}
	}
	for path := range files {
		if code, body := send(t, &plugin{}, zoe(), "GET", path, ""); code != 200 || body == "" {
			t.Errorf("%s: %d", path, code)
		}
	}
	if _, body := send(t, &plugin{}, zoe(), "GET", "/", ""); !strings.Contains(body, `data-person="silo:7:p1"`) {
		t.Error("the page doesn't say whose it is")
	}
}

func TestKeyNeverEchoed(t *testing.T) {
	var logs strings.Builder
	before := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(before)
	for _, status := range []int{200, 401, 500} {
		answer := `{"error":"` + key + `"}`
		p, f := start(t, status, answer)
		code, body := send(t, p, zoe(), "GET", "/api/requests", "")
		if code != 502 || strings.Contains(body+logs.String(), key) {
			t.Fatal("an echoed key reached the page or log")
		}
		server := httptest.NewServer(f)
		check(t, "echoed key", server.URL, key, "wasn't usable")
		server.Close()
	}
}

func TestPrivateUpstreamData(t *testing.T) {
	for _, c := range []struct {
		status int
		body   string
	}{
		{200, `{"books":[{"title":"\u006dade-up-key"}]}`},
		{200, `{"\u006dade-up-key":"secret"}`},
		{500, `{"error":"private-marker"}`},
	} {
		p, f := start(t, c.status, c.body)
		code, body := send(t, p, zoe(), "GET", "/api/requests", "")
		if code != 502 || strings.Contains(body, "private-marker") {
			t.Fatal("unsafe answer reached Library Card")
		}
		server := httptest.NewServer(f)
		check(t, "private answer", server.URL, key, "wasn't usable")
		server.Close()
	}
}
