package main

import (
	"fmt"
	"os"
	"strings"

	bolt "go.etcd.io/bbolt"
)

// usage: slim in.db out.db prefix1,prefix2  -> keep top-level buckets with those prefixes (+vulnerability, data-source)
func main() {
	in, out := os.Args[1], os.Args[2]
	keep := strings.Split(os.Args[3], ",")
	db, err := bolt.Open(in, 0o600, &bolt.Options{ReadOnly: true})
	if err != nil { panic(err) }
	var names []string
	db.View(func(tx *bolt.Tx) error {
		return tx.ForEach(func(n []byte, b *bolt.Bucket) error {
			names = append(names, string(n)); return nil })
	})
	db.Close()
	if len(os.Args) > 4 && os.Args[4] == "list" { fmt.Println(names); return }
	db, err = bolt.Open(in, 0o600, nil)
	if err != nil { panic(err) }
	err = db.Update(func(tx *bolt.Tx) error {
		for _, n := range names {
			ok := n == "vulnerability" || n == "data-source"
			for _, p := range keep { if strings.HasPrefix(n, p) { ok = true } }
			if !ok { if err := tx.DeleteBucket([]byte(n)); err != nil { return err } }
		}
		return nil
	})
	if err != nil { panic(err) }
	dst, err := bolt.Open(out, 0o600, nil)
	if err != nil { panic(err) }
	if err := bolt.Compact(dst, db, 65536); err != nil { panic(err) }
	dst.Close(); db.Close()
}
