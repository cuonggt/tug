package validate_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/cuonggt/tug/lang"
	"github.com/cuonggt/tug/validate"
)

// Struct checks a struct by its validate tags, and says what's wrong with
// each field, named by its key, in English, or in a language of the
// app's.
func ExampleStruct() {
	type Signup struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"min=8"`
	}
	err := validate.Struct(Signup{Email: "ann", Password: "short"})
	errs := err.(validate.Errors)
	for _, field := range slices.Sorted(maps.Keys(errs)) {
		fmt.Println(field+":", errs[field])
	}

	// In Spanish, from the app's lang/es.json, which tug lang writes.
	catalog, err := lang.Load(fstest.MapFS{"es.json": {Data: []byte(`{
		":field is required": ":field es obligatorio",
		"email": "correo"
	}`)}}, "en")
	if err != nil {
		panic(err)
	}
	fmt.Println(validate.Struct(Signup{Password: "a long one"}, catalog.In("es")))
	// Output:
	// email: email must be a valid email address
	// password: password must be at least 8 characters
	// correo es obligatorio
}

// Rule adds a tag of the app's own, with its message, which a language's
// file translates as it does tug's.
func ExampleRule() {
	validate.Rule("slug", func(s string, _ string) bool {
		return s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyz0123456789-") == ""
	}, ":field must be lower case letters, digits and dashes")

	type Post struct {
		Slug string `json:"slug" validate:"slug"`
	}
	fmt.Println(validate.Struct(Post{Slug: "hello-world"}))
	fmt.Println(validate.Struct(Post{Slug: "Hello World"}))
	// Output:
	// <nil>
	// slug must be lower case letters, digits and dashes
}
