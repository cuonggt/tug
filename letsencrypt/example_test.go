package letsencrypt_test

import (
	"log"

	"github.com/cuonggt/tug"
	"github.com/cuonggt/tug/letsencrypt"
)

// FromEnv gets a certificate from Let's Encrypt for each of TLS_DOMAINS,
// kept in CERTS_PATH, for an app that serves HTTPS itself, on :443, with
// HTTP on :80 sending each request there; without TLS_DOMAINS it's nil,
// which tug takes as none.
func ExampleFromEnv() {
	cfg := tug.ConfigFromEnv()
	var err error
	if cfg.TLS.Certificates, err = letsencrypt.FromEnv(); err != nil {
		log.Fatal(err)
	}
	app := tug.New(cfg)
	app.Get("/", func(c *tug.Ctx) error { return c.String(200, "home") })
	log.Fatal(app.Run())
}
