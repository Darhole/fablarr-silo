// Fablarr for Silo adds Library Card to Silo: a page where people ask for
// audiobooks and ebooks. Fablarr keeps the requests and decides what is allowed.
package main

import (
	"bytes"
	"cmp"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log"
	"mime"
	"strconv"
	"strings"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/httproute"
	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"

	"github.com/Darhole/fablarr-silo/internal/fablarr"
)

//go:embed manifest.json
var manifest []byte

//go:embed page
var page embed.FS

// The files that make up the page, by address.
var files = map[string]struct{ name, contentType string }{
	"/":         {"page/index.html", "text/html; charset=utf-8"},
	"/page.css": {"page/page.css", "text/css; charset=utf-8"},
	"/page.js":  {"page/page.js", "text/javascript; charset=utf-8"},
}

type plugin struct {
	pluginv1.UnimplementedHttpRoutesServer
	pluginv1.UnimplementedConfigurationChecksServer
	fablarr *fablarr.Client // nil until the settings are filled in
}

func main() {
	p := &plugin{}
	runtime.ServeManifestWithOptions(manifest, "",
		runtime.CapabilityServers{HttpRoutes: p},
		runtime.WithConfigure(p.configure),
		runtime.WithConfigurationChecks(p))
}

func connect(entries []*pluginv1.ConfigEntry) (*fablarr.Client, error) {
	for _, e := range entries {
		if e.GetKey() == "connection" {
			fields := e.GetValue().GetFields()
			return fablarr.New(fields["url"].GetStringValue(), fields["key"].GetStringValue())
		}
	}
	return nil, errors.New("Enter Fablarr's address and request key")
}

// configure runs once as the plugin starts, before any page request. Silo
// restarts the plugin when the settings change.
func (p *plugin) configure(_ context.Context, entries []*pluginv1.ConfigEntry) error {
	client, err := connect(entries)
	if err != nil {
		log.Printf("Not connected: %v", err)
		return nil // An error here would keep the plugin from starting at all.
	}
	p.fablarr = client
	return nil
}

// TestConfiguration is Check Connection on the settings page.
func (p *plugin) TestConfiguration(ctx context.Context, req *pluginv1.TestConfigurationRequest) (*pluginv1.TestConfigurationResponse, error) {
	client, err := connect(req.GetConfig())
	if err == nil {
		err = client.Check(ctx)
	}
	if no, ok := errors.AsType[*fablarr.Refusal](err); ok && no.Status == 401 {
		err = errors.New("Fablarr didn't accept the request key")
	}
	if err != nil {
		return &pluginv1.TestConfigurationResponse{Message: err.Error()}, nil
	}
	return &pluginv1.TestConfigurationResponse{Ok: true}, nil
}

// Handle answers the page's requests. Silo has already checked who is signed in.
func (p *plugin) Handle(ctx context.Context, req *pluginv1.HandleHTTPRequest) (*pluginv1.HandleHTTPResponse, error) {
	viewer, _ := httproute.ViewerOf(req)
	id := fmt.Sprintf("silo:%d:%s", viewer.UserID, viewer.ProfileID)
	if f, ok := files[req.GetPath()]; ok && req.GetMethod() == "GET" {
		content, err := page.ReadFile(f.name)
		content = bytes.Replace(content, []byte("{{person}}"), []byte(html.EscapeString(id)), 1)
		return respond(200, f.contentType, content), err
	}
	answer, err := p.api(ctx, req, viewer, id)
	if err == nil {
		return respond(200, "application/json", answer), nil
	}
	no, ok := errors.AsType[*fablarr.Refusal](err)
	if !ok || no.Message == "" || no.Status == 401 {
		log.Print("Library Card could not get a usable answer from Fablarr")
		no = &fablarr.Refusal{Status: 502, Message: "Fablarr isn't answering right now. Try again in a moment."}
	}
	text, err := json.Marshal(map[string]string{"error": no.Message})
	return respond(int32(no.Status), "application/json", text), err
}

func (p *plugin) api(ctx context.Context, req *pluginv1.HandleHTTPRequest, viewer httproute.Viewer, id string) (json.RawMessage, error) {
	if viewer.ProfileID == "" {
		return nil, &fablarr.Refusal{Status: 403, Message: "Choose a profile in Silo first, then come back."}
	}
	// Silo's tabs share one sign-in, so a tab opened by one person could otherwise ask as the next.
	if req.GetQuery().GetFields()["person"].GetStringValue() != id {
		return nil, &fablarr.Refusal{Status: 409, Message: "Someone else is using Silo in this browser now. Reload this page."}
	}
	if p.fablarr == nil {
		return nil, &fablarr.Refusal{Status: 502, Message: "Library Card isn't set up yet."}
	}
	// People pick their own profile names, so the username shows whose account it is.
	name := cmp.Or(viewer.ProfileName, viewer.UserName)
	if viewer.UserName != "" && !strings.EqualFold(name, viewer.UserName) {
		name += " (" + viewer.UserName + ")"
	}
	person := fablarr.Person{ID: id, Name: name, Admin: viewer.Admin}

	switch number, one := strings.CutPrefix(req.GetPath(), "/api/requests/"); {
	case req.GetMethod() == "GET" && req.GetPath() == "/api/find":
		return p.fablarr.Find(ctx, person, req.GetQuery().GetFields()["q"].GetStringValue())
	case req.GetMethod() == "GET" && req.GetPath() == "/api/requests":
		return p.fablarr.Requests(ctx, person)
	case req.GetMethod() == "POST" && req.GetPath() == "/api/requests":
		// Another website can't send JSON here without the browser asking Silo first.
		var contentType string
		for header, value := range req.GetHeaders() {
			if strings.EqualFold(header, "Content-Type") {
				contentType = value
				break
			}
		}
		if kind, _, err := mime.ParseMediaType(contentType); err != nil || kind != "application/json" {
			return nil, &fablarr.Refusal{Status: 415, Message: "Expected JSON."}
		}
		var ask struct{ BookID, Kind string }
		if json.Unmarshal(req.GetBody(), &ask) != nil {
			return nil, &fablarr.Refusal{Status: 400, Message: "That request couldn't be read."}
		}
		return p.fablarr.Ask(ctx, person, ask.BookID, ask.Kind)
	case req.GetMethod() == "DELETE" && one:
		if request, err := strconv.ParseUint(number, 10, 63); err == nil {
			return p.fablarr.Withdraw(ctx, person, request)
		}
	}
	return nil, &fablarr.Refusal{Status: 404, Message: "Not found"}
}

func respond(status int32, contentType string, body []byte) *pluginv1.HandleHTTPResponse {
	return &pluginv1.HandleHTTPResponse{
		StatusCode: status,
		Headers:    map[string]string{"Content-Type": contentType, "Cache-Control": "no-store"},
		Body:       body,
	}
}
