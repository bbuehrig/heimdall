package post

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"time"
)

func ParseMessage(uid uint32, raw []byte) (Message, error) {
	msg := Message{UID: uid, Raw: append([]byte(nil), raw...)}
	parsed, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return msg, err
	}
	msg.MessageID = strings.TrimSpace(parsed.Header.Get("Message-Id"))
	msg.Subject = decodeHeader(parsed.Header.Get("Subject"))
	msg.From = decodeHeader(parsed.Header.Get("From"))
	if addr, err := mail.ParseAddress(parsed.Header.Get("From")); err == nil {
		msg.FromEmail = strings.ToLower(strings.TrimSpace(addr.Address))
		if msg.From == "" {
			msg.From = addr.String()
		}
	}
	if t, err := parsed.Header.Date(); err == nil {
		msg.Date = t
	} else {
		msg.Date = time.Now()
	}
	mediaType, params, _ := mime.ParseMediaType(parsed.Header.Get("Content-Type"))
	body, _ := io.ReadAll(parsed.Body)
	body = decodeTransfer(parsed.Header.Get("Content-Transfer-Encoding"), body)
	if strings.HasPrefix(mediaType, "multipart/") {
		plain, html, atts := parseMultipart(body, params["boundary"])
		msg.Text = plain
		msg.HTML = html
		msg.Attachments = atts
	} else if strings.HasPrefix(strings.ToLower(mediaType), "text/html") {
		msg.HTML = decodeTextPart(body, mediaType, params)
	} else if strings.HasPrefix(strings.ToLower(mediaType), "text/") || mediaType == "" {
		msg.Text = decodeTextPart(body, firstNonEmpty(mediaType, "text/plain"), params)
	} else {
		msg.Text = string(body)
	}
	if strings.TrimSpace(msg.Text) == "" && msg.HTML != "" {
		msg.Text = stripHTML(stripStyleBlocks(msg.HTML))
	}
	return msg, nil
}

func parseMultipart(body []byte, boundary string) (plain, html string, atts []Attachment) {
	if boundary == "" {
		return string(body), "", nil
	}
	r := multipart.NewReader(bytes.NewReader(body), boundary)
	var plains []string
	var htmls []string
	for {
		part, err := r.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}
		data, _ := io.ReadAll(part)
		data = decodeTransfer(part.Header.Get("Content-Transfer-Encoding"), data)
		mediaType, params, _ := mime.ParseMediaType(part.Header.Get("Content-Type"))
		disp, dispParams, _ := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
		filename := firstNonEmpty(dispParams["filename"], params["name"])
		filename = decodeHeader(filename)
		if strings.HasPrefix(mediaType, "multipart/") {
			nestedPlain, nestedHTML, nested := parseMultipart(data, params["boundary"])
			if nestedPlain != "" {
				plains = append(plains, nestedPlain)
			}
			if nestedHTML != "" {
				htmls = append(htmls, nestedHTML)
			}
			atts = append(atts, nested...)
			continue
		}
		if filename != "" || strings.EqualFold(disp, "attachment") {
			if filename == "" {
				filename = "anhang"
			}
			atts = append(atts, Attachment{Filename: filename, ContentType: mediaType, Data: data})
			continue
		}
		switch {
		case strings.HasPrefix(strings.ToLower(mediaType), "text/html"):
			htmls = append(htmls, decodeTextPart(data, mediaType, params))
		case mediaType == "" || strings.HasPrefix(strings.ToLower(mediaType), "text/"):
			plains = append(plains, decodeTextPart(data, firstNonEmpty(mediaType, "text/plain"), params))
		}
	}
	return strings.Join(plains, "\n"), strings.Join(htmls, "\n"), atts
}

func decodeTransfer(enc string, data []byte) []byte {
	switch strings.ToLower(strings.TrimSpace(enc)) {
	case "base64":
		out, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, bytes.NewReader(bytes.Map(func(r rune) rune {
			if r == '\r' || r == '\n' || r == ' ' || r == '\t' {
				return -1
			}
			return r
		}, data))))
		if err == nil {
			return out
		}
	case "quoted-printable":
		out, err := io.ReadAll(quotedprintable.NewReader(bytes.NewReader(data)))
		if err == nil {
			return out
		}
	}
	return data
}

func decodeHeader(s string) string {
	dec := mime.WordDecoder{}
	out, err := dec.DecodeHeader(s)
	if err != nil {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(out)
}
