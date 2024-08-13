package main

import (
	"encoding/xml"
	"time"
)

type ExportFile struct {
	XMLName          xml.Name         `xml:"Winlink_Express_message_export"`
	ExportParameters ExportParameters `xml:"export_parameters"`
	MessageList      []Message        `xml:"message_list>message"`
}

const ExportParametersTimeFormat = "20060102150405"

type ExportParametersTime time.Time

func (e *ExportParametersTime) UnmarshalText(text []byte) error {
	t, err := time.Parse(ExportParametersTimeFormat, string(text))
	if err != nil {
		return err
	}

	*e = ExportParametersTime(t)

	return nil
}

func (e ExportParametersTime) MarshalText() ([]byte, error) {
	t := time.Time(e)
	return []byte(t.Format(ExportParametersTimeFormat)), nil
}

type ExportParameters struct {
	FileVersion           string               `xml:"xml_file_version"`
	WinlinkExpressVersion string               `xml:"winlink_express_version"`
	ExportTimestamp       ExportParametersTime `xml:"export_datetime_utc"`
	ExporterCallsign      string               `xml:"callsign"`
}

const MessageTimeFormat = "2006/01/02 15:04"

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
