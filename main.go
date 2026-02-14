package main

import (
	// "fiatjaf.com/nostr"
	// "fiatjaf.com/nostr/khatru"
	"fiatjaf.com/nostr/khatru/policies"
	"fmt"
	"net/http"
	"github.com/fiatjaf/eventstore/lmdb"
	"github.com/fiatjaf/khatru"
	"time"
	"context"
	"os"
)

func main(){

relay := khatru.NewRelay() // this creates a relay
relay.Info.Name = "Drizzle"
//relay.Info.PubKey = nostr.MustPubKeyFromHex("npub1uy47sgk9w3440vx09a8hk5lvkjh7hee7nrdcr9dy7ruqmqdm7n0qewlzlq")
relay.Info.Description = "A custom relay"
relay.Info.Icon = "https://avatars.githubusercontent.com/u/92255903?s=400&u=a6e34da59ef15df28ae5e222eb6a71bc4bd3f271&v=4"
db := lmdb.LMDBBackend{Path: "/tmp/khatru-lmdb-tmp"}
	os.MkdirAll(db.Path, 0o755)
	if err := db.Init(); err != nil {
		panic(err)
	}

	relay.StoreEvent = append(relay.StoreEvent, db.SaveEvent)
	relay.QueryEvents = append(relay.QueryEvents, db.QueryEvents)
	relay.CountEvents = append(relay.CountEvents, db.CountEvents)
	relay.DeleteEvent = append(relay.DeleteEvent, db.DeleteEvent)
	relay.ReplaceEvent = append(relay.ReplaceEvent, db.ReplaceEvent)


relay.OnEvent = func (ctx context.Context, event nostr.Event) (reject bool, msg string) {
	firstHexChar := event.PubKey.Hex()[0:1]
	if firstHexChar == "a" || firstHexChar == "b" || firstHexChar == "c" {
		return false, "" // allow
	}
	return true, "you're not allowed in this shard but dont worry I will let you"
}
relay.OnEvent = policies.SeqEvent(
	//policies.PreventLargeTags(120),
	policies.PreventTimestampsInThePast(time.Hour * 2),
	policies.PreventTimestampsInTheFuture(time.Minute * 30),
)
	fmt.Println("Running relay at port: 3232")
	http.ListenAndServe(":3232",relay)
}


