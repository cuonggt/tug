package crypt_test

import (
	"errors"
	"fmt"

	"github.com/cuonggt/tug/crypt"
)

// A Box seals the app's own values under a key for its purpose alone,
// bound to their owner: what's sealed for one user doesn't open for
// another, nor in another box.
func ExampleBox() {
	// An app's keys come from APP_KEY, by session.KeysFromEnv.
	keys := [][]byte{make([]byte, 32)}
	notes, err := crypt.New(keys, "notes")
	if err != nil {
		panic(err)
	}
	sealed := notes.Seal([]byte("the safe's code"), "user", "42")

	opened, err := notes.Open(sealed, "user", "42")
	fmt.Printf("%s %v\n", opened, err)
	_, err = notes.Open(sealed, "user", "7")
	fmt.Println(errors.Is(err, crypt.ErrOpen))
	other, _ := crypt.New(keys, "tokens")
	_, err = other.Open(sealed, "user", "42")
	fmt.Println(errors.Is(err, crypt.ErrOpen))
	// Output:
	// the safe's code <nil>
	// true
	// true
}
