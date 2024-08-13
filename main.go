package main

import (
	"encoding/xml"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/la5nta/wl2k-go/fbb"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	var ef ExportFile
	err := xml.NewDecoder(os.Stdin).Decode(&ef)
	check(err)

	for _, msg := range ef.MessageList {
		b2fFile, err := os.Create(msg.ID + ".b2f")
		check(err)
		defer b2fFile.Close()

		mailMsg, err := mail.ReadMessage(strings.NewReader(msg.MessageContents))
		check(err)

		fbbMsg := newFBBMessage(msg)

		mediaType, params, err := mime.ParseMediaType(mailMsg.Header.Get(fbb.HEADER_CONTENT_TYPE))
		check(err)

		if strings.HasPrefix(mediaType, "multipart/") {
			err := handleMultipartMessage(fbbMsg, mailMsg.Body, params["boundary"])
			check(err)
		} else {
			// assume body is just plaintext and set as the body
			body, err := io.ReadAll(mailMsg.Body)
			check(err)

			fbbMsg.SetBody(string(body))
		}

		err = fbbMsg.Write(b2fFile)
		check(err)
	}
}

func newFBBMessage(msg Message) *fbb.Message {
	fbbMsg := &fbb.Message{
		Header: make(fbb.Header),
	}

	fbbMsg.Header.Set(fbb.HEADER_MID, msg.ID)
	fbbMsg.SetDate(time.Time(msg.Time))
	fbbMsg.SetFrom(msg.Sender)
	fbbMsg.Header.Set(fbb.HEADER_MBO, msg.Sender)
	fbbMsg.Header.Set(fbb.HEADER_TYPE, string(fbb.Private))

	return fbbMsg
}

func handleMultipartMessage(fbbMsg *fbb.Message, body io.Reader, boundary string) error {
	mr := multipart.NewReader(body, boundary)
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}

		if err != nil {
			return err
		}

		// check p.Header for Content-Disposition attachment with the name param
		// if none, assume this is the body of the message
		if p.Header.Get("Content-Disposition") == "" {
			body, err := io.ReadAll(p)
			if err != nil {
				return err
			}

			fbbMsg.SetBody(string(body))
			continue
		}

		disp, params, err := mime.ParseMediaType(p.Header.Get("Content-Disposition"))
		if err != nil {
			return err
		}

		if disp != "attachment" {
			continue
		}

		attachment, err := io.ReadAll(p)
		if err != nil {
			return err
		}

		fbbFile := fbb.NewFile(params["name"], attachment)
		fbbMsg.AddFile(fbbFile)
	}

	return nil
}
