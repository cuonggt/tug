package lang_test

import (
	"fmt"
	"testing/fstest"

	"github.com/cuonggt/tug/lang"
)

// A catalog is the app's languages, a file each, of texts under their
// English, as tug lang writes them in lang/; a text a language has no
// words for says itself.
func Example() {
	catalog, err := lang.Load(fstest.MapFS{"es.json": {Data: []byte(`{
		"Hello, :name": "Hola, :name",
		"One post|:count posts": "Una entrada|:count entradas"
	}`)}}, "en")
	if err != nil {
		panic(err)
	}
	for _, locale := range []string{"en", "es"} {
		words := catalog.In(locale)
		fmt.Println(words.T("Hello, :name", "name", "Ann"), words.Choice("One post|:count posts", 1200), words.T("Goodbye"))
	}
	// Output:
	// Hello, Ann 1,200 posts Goodbye
	// Hola, Ann 1.200 entradas Goodbye
}

// Number and Decimal write a number the way a language of the app's does,
// between its thousands and before its fraction, and Dir says which way
// the language is written. A language the app has no file of is English.
func ExampleWords_Number() {
	catalog, err := lang.Load(fstest.MapFS{
		"de.json": {Data: []byte(`{}`)},
		"vi.json": {Data: []byte(`{}`)},
		"ar.json": {Data: []byte(`{}`)},
	}, "en")
	if err != nil {
		panic(err)
	}
	for _, locale := range []string{"en", "de", "vi", "ar", "fr"} {
		words := catalog.In(locale)
		fmt.Println(words.Locale(), words.Number(1234567), words.Decimal(19.9, 2), words.Dir())
	}
	// Output:
	// en 1,234,567 19.90 ltr
	// de 1.234.567 19,90 ltr
	// vi 1.234.567 19,90 ltr
	// ar 1,234,567 19.90 rtl
	// en 1,234,567 19.90 ltr
}

// Dir says which way a language is written, for <html dir>, by its
// script when its tag names one.
func ExampleDir() {
	for _, locale := range []string{"en", "ar", "he", "fa", "az-Arab"} {
		fmt.Println(locale, lang.Dir(locale))
	}
	// Output:
	// en ltr
	// ar rtl
	// he rtl
	// fa rtl
	// az-Arab rtl
}
