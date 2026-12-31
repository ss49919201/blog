//go:build js && wasm

package main

import (
	"database/sql"
	"log"

	"github.com/syumai/workers-go"
	_ "github.com/syumai/workers-go/cloudflare/d1"

	"github.com/ss49919201/blog/apps/admin/web"
	"github.com/ss49919201/blog/internal/post"
)

func main() {
	db, err := sql.Open("d1", "DB")
	if err != nil {
		log.Fatal(err)
	}
	workers.Serve(web.NewHandler(post.NewStore(db)))
}
