package app

import (
	"archive/zip"
	"bytes"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestRichIsSafe(t *testing.T) {
	tag := regexp.MustCompile(`</?([a-z0-9]+)`)
	ok := "|p|br|a|strong|em|code|pre|ul|ol|li|h2|h3|h4|h5|hr|blockquote|table|tr|th|td|div|"
	for _, s := range []string{
		`<script>alert(1)</script>`, `[x](javascript:alert(1))`, `[x](https://a.b/"onmouseover="x)`, "`<img src=x onerror=y>`",
		"```\n<svg onload=x>\n", `**<b onclick=1>**`, "| <i>a</i> | b |\n|---|---|\n| <img> | [q](https://x.y/**z**) |", "# <iframe>", "> <style>", "[<u>](https://e.com)",
	} {
		h := string(Rich(s, 1, 3))
		for _, m := range tag.FindAllStringSubmatch(h, -1) {
			if !strings.Contains(ok, "|"+m[1]+"|") {
				t.Errorf("%q made <%s>: %s", s, m[1], h)
			}
		}
		if strings.Contains(h, `"onmouse`) || strings.Contains(h, `href="javascript`) {
			t.Errorf("unsafe attribute: %s", h)
		}
	}
}

func TestRich(t *testing.T) {
	for in, want := range map[string]string{
		"Yes [2], see [7].":          `<p>Yes <a class="cite" href="#s5-2">2</a>, see [7].</p>`,
		"- a\n- **b**\n\nc":          `<ul><li>a</li><li><strong>b</strong></li></ul><p>c</p>`,
		"1. a\n\n2. b":               `<ol><li value="1">a</li><li value="2">b</li></ol>`,
		"a | b\n--|--\n1 | 2\nend":   `<div class="scroll"><table><tr><th>a</th><th>b</th></tr><tr><td>1</td><td>2</td></tr></table></div><p>end</p>`,
		"2 * 3 * 4 and *so*":         `<p>2 * 3 * 4 and <em>so</em></p>`,
		"[site](https://a.b/?x=1&y)": `<p><a href="https://a.b/?x=1&amp;y" rel="noopener noreferrer nofollow" target="_blank">site</a></p>`,
	} {
		if got := string(Rich(in, 5, 3)); got != want {
			t.Errorf("%q:\n got %s\nwant %s", in, got, want)
		}
	}
}

func TestPassages(t *testing.T) {
	long := strings.Repeat("Größe zählt immer. ", 400)
	ps := Passages("Title\n\n" + long + "\n\n" + strings.Repeat("ü", 3000))
	if len(ps) < 8 {
		t.Fatal(len(ps))
	}
	n := 0
	for _, p := range ps {
		if len(p) > 1500 || !utf8.ValidString(p) {
			t.Errorf("bad passage of %d bytes", len(p))
		}
		n += strings.Count(p, "ü")
	}
	if n != 3000 {
		t.Error("lost text:", n)
	}
	if len(Passages(" \n\n ")) != 0 {
		t.Error("empty text")
	}
}

func TestExtract(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, _ := z.Create("word/document.xml")
	_, _ = w.Write([]byte(`<w:document xmlns:w="w"><w:body><w:p><w:r><w:t>Holiday</w:t></w:r><w:r><w:tab/><w:t>30 days</w:t></w:r></w:p><w:p><w:r><w:t>Next &amp; last</w:t></w:r></w:p></w:body></w:document>`))
	_ = z.Close()
	if s, err := Extract("a.DOCX", b.Bytes()); err != nil || s != "Holiday\t30 days\n\nNext & last" {
		t.Errorf("%q %v", s, err)
	}
	for name, data := range map[string]string{"a.pdf": "%PDF-1.4 broken", "a.docx": "x", "a.exe": "x", "a.txt": "a\x00b", "b.txt": "  "} {
		if _, err := Extract(name, []byte(data)); err == nil {
			t.Error("accepted", name)
		}
	}
}

func TestDiff(t *testing.T) {
	s := ""
	for _, r := range Diff("a\nb\nc", "a\nx\nc\nd") {
		s += r.S("kind") + ":" + r.S("text") + " "
	}
	if s != "same:a cut:b add:x same:c add:d " {
		t.Error(s)
	}
}

func TestQuery(t *testing.T) {
	if q := query(`How many "days" OR holidays* do we get? days`); q != `"days" OR "holidays"` {
		t.Error(q)
	}
}
