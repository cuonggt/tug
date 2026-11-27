package broadcast_test

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/cuonggt/tug/broadcast"
)

// A Hub carries events on channels to those that follow them, as the
// pages c.Events streams to: in memory, here, and with a Store, as the
// starters' table or Postgres's NOTIFY, on every instance of the app.
func ExampleHub() {
	var hub broadcast.Hub
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	events := hub.Subscribe(ctx, "posts")
	if err := hub.Publish(ctx, "posts", "created", map[string]any{"id": 7}); err != nil {
		panic(err)
	}
	e := <-events
	fmt.Println(e.Channel, e.Name, string(e.Data))
	// Output: posts created {"id":7}
}

// Enter follows a channel as Subscribe does, and keeps the member on it
// while it's followed, which Here says, as a page says who else has it
// open, each member's Data as the JSON it was kept as.
func ExampleHub_Enter() {
	var hub broadcast.Hub
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, m := range []broadcast.Member{{ID: "1", Data: "Ann"}, {ID: "2", Data: "Bob"}} {
		if _, err := hub.Enter(ctx, m, "posts.7"); err != nil {
			panic(err)
		}
	}
	here, err := hub.Here(ctx, "posts.7")
	if err != nil {
		panic(err)
	}
	var names []string
	for _, m := range here {
		names = append(names, fmt.Sprintf("%s %s", m.ID, m.Data))
	}
	slices.Sort(names)
	fmt.Println(strings.Join(names, ", "))
	// Output: 1 "Ann", 2 "Bob"
}
