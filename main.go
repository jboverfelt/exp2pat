package main

import (
	"encoding/xml"
	"os"

	"git.sr.ht/~jboverfelt/exp2pat/export"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	var ef export.File
	err := xml.NewDecoder(os.Stdin).Decode(&ef)
	check(err)

	msgs, err := ef.ToFBB()
	check(err)

	for _, msg := range msgs {
		f, err := os.Create(msg.MID() + ".b2f")
		check(err)

		err = msg.Write(f)
		check(err)

		check(f.Sync())
		err = f.Close()
		check(err)
	}
}
