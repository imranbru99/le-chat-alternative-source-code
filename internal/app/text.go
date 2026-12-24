package app

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/imranbru99/le-chat-alternative-source-code/internal/agent"
	"github.com/imranbru99/le-chat-alternative-source-code/internal/platform"
	"github.com/ledongthuc/pdf"
)

const maxText = 2 << 20 // characters kept from one file

// Extract returns the text of an uploaded file.
func Extract(name string, b []byte) (string, error) {
	var s string
	var err error
	switch strings.ToLower(filepath.Ext(name)) {
	case ".txt", ".md", ".markdown", ".csv", ".json", ".log", ".yaml", ".yml", ".xml":
		if bytes.IndexByte(b, 0) >= 0 {
			return "", platform.UserError("This file is not plain text. Save it as UTF-8 and try again.")
		}
		s = string(b)
	case ".html", ".htm":
		s = agent.Text(string(b))
	case ".docx":
		s, err = word(b)
	case ".pdf":
		s, err = pdfText(b)
	default:
		return "", platform.UserError("This file type is not supported. Use PDF, DOCX, Markdown, text, CSV, JSON or HTML.")
	}
	if err != nil {
		var ue platform.UserError
		if errors.As(err, &ue) {
			return "", err
		}
		return "", platform.UserError("This file could not be read. It may be damaged or protected.")
	}
	s = strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(strings.TrimPrefix(s, "\ufeff"), ""), "\r", ""))
	if s == "" {
		return "", platform.UserError("No text was found in this file. Scanned pages need text recognition first.")
	}
	return clip(s, maxText), nil
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func word(b []byte) (string, error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return "", err
	}
	f, err := z.Open("word/document.xml")
	if err != nil {
		return "", err
	}
	defer f.Close()
	d := xml.NewDecoder(io.LimitReader(f, 40<<20)) // a small archive can unpack to gigabytes
	var out strings.Builder
	in := false
	for out.Len() < maxText {
		t, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		switch x := t.(type) {
		case xml.StartElement:
			switch x.Name.Local {
			case "t":
				in = true
			case "tab":
				out.WriteByte('\t')
			case "br":
				out.WriteByte('\n')
			}
		case xml.EndElement:
			switch x.Name.Local {
			case "t":
				in = false
			case "p":
				out.WriteString("\n\n")
			}
		case xml.CharData:
			if in {
				out.Write(x)
			}
		}
	}
	return out.String(), nil
}

var pdfSlots = make(chan struct{}, 2)

// pdfText reads a PDF outside the request, because damaged files can make the reader slow.
func pdfText(b []byte) (string, error) {
	select {
	case pdfSlots <- struct{}{}:
	case <-time.After(10 * time.Second):
		return "", platform.UserError("Other PDF files are being read. Try again in a minute.")
	}
	type result struct {
		s   string
		err error
	}
	ch := make(chan result, 1)
	go func() {
		var out strings.Builder
		var err error
		defer func() {
			if recover() != nil {
				err = errors.New("damaged pdf")
			}
			<-pdfSlots
			ch <- result{out.String(), err}
		}()
		r, e := pdf.NewReader(bytes.NewReader(b), int64(len(b)))
		if e != nil {
			err = e
			return
		}
		for i := 1; i <= r.NumPage() && i <= 2000 && out.Len() < maxText; i++ {
			p := r.Page(i)
			if p.V.IsNull() {
				continue
			}
			rows, e := p.GetTextByRow()
			if e != nil {
				err = e
				return
			}
			for _, row := range rows {
				for _, w := range row.Content {
					out.WriteString(w.S)
				}
				out.WriteByte('\n')
			}
			out.WriteByte('\n')
		}
	}()
	select {
	case r := <-ch:
		return r.s, r.err
	case <-time.After(25 * time.Second):
		return "", platform.UserError("This PDF takes too long to read. Try to split it.")
	}
}

// Passages cuts a text into pieces of about 600 characters at headings, paragraphs or sentence ends.
func Passages(s string) []string {
	const size = 600
	out := []string{}
	cur := ""
	flush := func() {
		if t := strings.TrimSpace(cur); t != "" {
			out = append(out, t)
		}
		cur = ""
	}
	for _, p := range strings.Split(s, "\n\n") {
		if p = strings.TrimSpace(p); p == "" {
			continue
		}
		heading := strings.HasPrefix(p, "#") && !strings.Contains(p, "\n")
		if (heading && len(cur) > 120) || (len(cur)+len(p) > size && len(cur) > 200) {
			flush()
		}
		for len(p) > size+300 {
			at := strings.LastIndexAny(p[:size], ".!?\n")
			if at < size/3 {
				if at = strings.LastIndexByte(p[:size], ' '); at < size/3 {
					at = len(clip(p, size)) - 1
				}
			}
			cur += p[:at+1]
			flush()
			p = strings.TrimSpace(p[at+1:])
		}
		cur += p + "\n\n"
	}
	flush()
	return out
}

var stop = map[string]bool{}

func init() {
	for _, w := range strings.Fields("a about after all also am an and any are as at be been but by can could did do does for from get give had has have he her him his how i if in into is it its just like make many may me more most much must my no not of on one or our out over please she should so some such tell than that the their them then there these they this those to up us was we were what when where which who why will with would you your") {
		stop[w] = true
	}
}

// query turns a question into a full-text search that matches any of its words.
func query(q string) string {
	seen, out := map[string]bool{}, []string{}
	for _, w := range strings.FieldsFunc(strings.ToLower(q), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) }) {
		if len(w) < 2 || stop[w] || seen[w] || len(out) >= 24 {
			continue
		}
		seen[w] = true
		out = append(out, `"`+w+`"`)
	}
	return strings.Join(out, " OR ")
}

// Diff compares two texts line by line. Every row has a kind: same, add or cut.
func Diff(a, b string) []Row {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	if len(x) > 1500 || len(y) > 1500 {
		return []Row{{"kind": "same", "text": "This page is too long to compare."}}
	}
	w := len(y) + 1
	t := make([]int32, (len(x)+1)*w)
	for i := len(x) - 1; i >= 0; i-- {
		for j := len(y) - 1; j >= 0; j-- {
			if x[i] == y[j] {
				t[i*w+j] = t[(i+1)*w+j+1] + 1
			} else {
				t[i*w+j] = max(t[(i+1)*w+j], t[i*w+j+1])
			}
		}
	}
	out := []Row{}
	add := func(k, s string) { out = append(out, Row{"kind": k, "text": s}) }
	i, j := 0, 0
	for i < len(x) || j < len(y) {
		switch {
		case i < len(x) && j < len(y) && x[i] == y[j]:
			add("same", x[i])
			i, j = i+1, j+1
		case j == len(y) || (i < len(x) && t[(i+1)*w+j] >= t[i*w+j+1]):
			add("cut", x[i])
			i++
		default:
			add("add", y[j])
			j++
		}
	}
	return out
}
