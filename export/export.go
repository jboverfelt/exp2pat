package export

import (
	"encoding/base64"
	"encoding/xml"
	"io"
	"iter"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"time"

	"github.com/la5nta/wl2k-go/fbb"
)

const ParametersTimeFormat = "20060102150405"
const MessageTimeFormat = "2006/01/02 15:04"

type File struct {
	XMLName     xml.Name   `xml:"Winlink_Express_message_export"`
	Parameters  Parameters `xml:"export_parameters"`
	MessageList []Message  `xml:"message_list>message"`
}

type ParametersTime time.Time

func (p *ParametersTime) UnmarshalText(text []byte) error {
	t, err := time.Parse(ParametersTimeFormat, string(text))
	if err != nil {
		return err
	}

	*p = ParametersTime(t)

	return nil
}

func (p ParametersTime) MarshalText() ([]byte, error) {
	t := time.Time(p)
	return []byte(t.Format(ParametersTimeFormat)), nil
}

type MessageTime time.Time

func (m *MessageTime) UnmarshalText(text []byte) error {
	t, err := time.Parse(MessageTimeFormat, string(text))
	if err != nil {
		return err
	}

	*m = MessageTime(t)

	return nil
}

func (m MessageTime) MarshalText() ([]byte, error) {
	t := time.Time(m)
	return []byte(t.Format(MessageTimeFormat)), nil
}

type Parameters struct {
	FileVersion           string         `xml:"xml_file_version"`
	WinlinkExpressVersion string         `xml:"winlink_express_version"`
	Timestamp             ParametersTime `xml:"export_datetime_utc"`
	Callsign              string         `xml:"callsign"`
}

type Message struct {
	XMLName           xml.Name    `xml:"message"`
	ID                string      `xml:"id"`
	FolderType        string      `xml:"foldertype"`
	Folder            string      `xml:"folder"`
	Subject           string      `xml:"subject"`
	Time              MessageTime `xml:"time"`
	Sender            string      `xml:"sender"`
	Acknowledged      bool        `xml:"acknowledged"`
	AttachmentsOpened bool        `xml:"attachmentsopened"`
	Replied           bool        `xml:"replied"`
	RMSOriginator     string      `xml:"rmsoriginator"`
	RMSDestination    string      `xml:"rmsdestination"`
	RMSPath           string      `xml:"rmspath"`
	Location          string      `xml:"location"`
	CompressedSize    int64       `xml:"csize"`
	DownloadServer    string      `xml:"downloadserver"`
	Forwarded         bool        `xml:"forwarded"`
	MessageServer     string      `xml:"messageserver"`
	Precedence        string      `xml:"precedence"`
	PeerToPeer        bool        `xml:"peertopeer"`
	RoutingFlag       string      `xml:"routingflag"`
	Source            string      `xml:"source"`
	Unread            bool        `xml:"unread"`
	Flags             string      `xml:"flags"`
	// MessageOptions is really a series of booleans
	// but I don't need them and thus don't parse them
	MessageOptions string `xml:"messageoptions"`
	// MessageContents is the mail-encoded email contents
	// with all the relevant headers, body, and attachments
	MessageContents string `xml:"mime"`
}

func (ef File) ToFBB() ([]*fbb.Message, error) {
	var outputMsgs []*fbb.Message

	for _, exportMsg := range ef.MessageList {
		// set basic fields
		fbbMsg := newFBBMessage(exportMsg)

		mailMsg, err := mail.ReadMessage(strings.NewReader(exportMsg.MessageContents))
		if err != nil {
			return nil, err
		}

		// add To addresses
		toHdrs := mailMsg.Header["To"]
		for _, hdr := range toHdrs {
			addrs := strings.Split(hdr, ",")
			for _, addr := range addrs {
				// remove any leading or trailing spaces and remove
				// winlink.org suffix as the f2b format uses callsigns as shorthand
				cleaned := strings.TrimSuffix(strings.TrimSpace(addr), "@winlink.org")
				fbbMsg.AddTo(cleaned)
			}
		}

		// add subject
		fbbMsg.SetSubject(exportMsg.Subject)

		// add location if specified
		if exportMsg.Location != "" {
			fbbMsg.Header.Set("X-Location", exportMsg.Location)
		}

		// add body and attachments
		err = fillBodyAndAttachments(fbbMsg, mailMsg)
		if err != nil {
			return nil, err
		}

		err = fbbMsg.Validate()
		if err != nil {
			return nil, err
		}

		outputMsgs = append(outputMsgs, fbbMsg)
	}

	return outputMsgs, nil
}

func newFBBMessage(msg Message) *fbb.Message {
	fbbMsg := &fbb.Message{
		Header: make(fbb.Header),
	}

	fbbMsg.Header.Set(fbb.HEADER_MID, msg.ID)
	fbbMsg.SetDate(time.Time(msg.Time))
	fbbMsg.SetFrom(msg.Sender)
	fbbMsg.Header.Set(fbb.HEADER_MBO, msg.Sender)

	return fbbMsg
}

func allParts(mr *multipart.Reader) iter.Seq2[*multipart.Part, error] {
	return func(yield func(*multipart.Part, error) bool) {
		for {
			p, err := mr.NextPart()
			if err == io.EOF {
				return
			}

			cont := yield(p, err)

			// per the implementation, this can
			// never actually return an error
			_ = p.Close()

			if !cont {
				return
			}
		}
	}
}

func handleMultipartMessage(fbbMsg *fbb.Message, body io.Reader, boundary string) error {
	mr := multipart.NewReader(body, boundary)
	for p, err := range allParts(mr) {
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

			err = fbbMsg.SetBody(string(body))
			if err != nil {
				return err
			}

			continue
		}

		disp, _, err := mime.ParseMediaType(p.Header.Get("Content-Disposition"))
		if err != nil {
			return err
		}

		if disp != "attachment" {
			continue
		}

		// winlink exports base64 encoded attachments but Pat expects
		// raw bytes
		var partReader io.Reader = p

		cte := p.Header.Get("Content-Transfer-Encoding")
		if cte == "base64" {
			partReader = base64.NewDecoder(base64.StdEncoding, p)
		}

		attachment, err := io.ReadAll(partReader)
		if err != nil {
			return err
		}

		fbbFile := fbb.NewFile(p.FileName(), attachment)
		fbbMsg.AddFile(fbbFile)
	}

	return nil
}

func fillBodyAndAttachments(fbbMsg *fbb.Message, mailMsg *mail.Message) error {
	mediaType, params, err := mime.ParseMediaType(mailMsg.Header.Get(fbb.HEADER_CONTENT_TYPE))
	if err != nil {
		return err
	}

	if strings.HasPrefix(mediaType, "multipart/") {
		err := handleMultipartMessage(fbbMsg, mailMsg.Body, params["boundary"])
		if err != nil {
			return err
		}
	} else {
		// assume body is just plaintext and set it
		body, err := io.ReadAll(mailMsg.Body)
		if err != nil {
			return err
		}

		err = fbbMsg.SetBody(string(body))
		if err != nil {
			return err
		}
	}

	return nil
}
