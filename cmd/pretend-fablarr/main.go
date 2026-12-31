// Command pretend-fablarr stands in for Fablarr while trying the plugin.
// PRETEND_KEY is the request key. ASK_FIRST=1 makes requests wait.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Darhole/fablarr-silo/internal/pretend"
)

func main() {
	f := &pretend.Fablarr{
		Key: os.Getenv("PRETEND_KEY"), AskFirst: os.Getenv("ASK_FIRST") == "1",
		StageTime: 2 * time.Minute, Now: time.Now,
	}
	log.Fatal(http.ListenAndServe(":8787", f))
}
