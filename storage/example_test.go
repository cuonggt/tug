package storage_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http/httptest"
	"os"
	"strings"
	"time"

	"github.com/cuonggt/tug/session"
	"github.com/cuonggt/tug/storage"
)

// A Local disk keeps files in a directory of the app's, under keys as a
// bucket does, and serves them at its BaseURL, by links signed with the
// app's keys, until they expire.
func ExampleLocal() {
	dir, err := os.MkdirTemp("", "files")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	ctx := context.Background()
	// An app's keys come from APP_KEY, by session.KeysFromEnv.
	files := &storage.Local{Dir: dir, BaseURL: "/files", Keys: [][]byte{make([]byte, 32)}}

	body := "Hello"
	if err := files.Put(ctx, "notes/hello.txt", strings.NewReader(body), int64(len(body)), "text/plain"); err != nil {
		panic(err)
	}
	if err := files.Move(ctx, "notes/hello.txt", "notes/greeting.txt"); err != nil {
		panic(err)
	}
	for entry, err := range files.List(ctx, "notes") {
		if err != nil {
			panic(err)
		}
		fmt.Println(entry.Key, entry.Size)
	}
	r, err := files.Open(ctx, "notes/greeting.txt")
	if err != nil {
		panic(err)
	}
	read, _ := io.ReadAll(r)
	r.Close()
	fmt.Println(string(read))

	// The disk is the handler of its route, as
	// app.Get("/files/{key...}", tug.WrapHandler(files)), which lets
	// through a link it signed, and nothing else.
	link, err := files.URL(ctx, "notes/greeting.txt", time.Now().Add(time.Hour))
	if err != nil {
		panic(err)
	}
	for _, target := range []string{link, "/files/notes/greeting.txt"} {
		rec := httptest.NewRecorder()
		files.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
		fmt.Println(rec.Code, strings.TrimSpace(rec.Body.String()))
	}
	// Output:
	// notes/greeting.txt 5
	// Hello
	// 200 Hello
	// 403 this link has expired, or isn't one of the app's
}

// FromEnv is the disk the environment names, as Laravel's variables do: an
// S3, or any service that speaks its API, with FILESYSTEM_DISK=s3, on the
// keys AWS_ACCESS_KEY_ID names or the role the app runs as, and otherwise
// the local disk it's given.
func ExampleFromEnv() {
	keys, err := session.KeysFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	disk, err := storage.FromEnv(&storage.Local{Dir: "files", BaseURL: "/files", Keys: keys})
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	if err := disk.Put(ctx, "photos/ann.jpg", strings.NewReader("..."), 3, "image/jpeg"); err != nil {
		log.Fatal(err)
	}
	link, err := disk.URL(ctx, "photos/ann.jpg", time.Now().Add(time.Hour))
	if err != nil {
		log.Fatal(err)
	}
	log.Println(link)
}
