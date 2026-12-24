package app

import (
	"fmt"
	"html/template"
	"regexp"
	"strconv"
	"strings"
)

var (
	reLink   = regexp.MustCompile(`\[([^\]\n]+)\]\((https?://[^\s()]+)\)`)
	reBold   = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)
	reItalic = regexp.MustCompile(`(^|[\s(])\*([^*\s][^*\n]*)\*`)
	reCite   = regexp.MustCompile(`\[(\d{1,2})\]`)
	reHead   = regexp.MustCompile(`^(#{1,6})\s+(.+)$`)
	reBullet = regexp.MustCompile(`^\s*[-*+]\s+(.+)$`)
	reNumber = regexp.MustCompile(`^\s*(\d{1,4})[.)]\s+(.+)$`)
	reRule   = regexp.MustCompile(`^\s*\|?[\s:|-]*-{2,}[\s:|-]*$`)
)

// Rich renders Markdown as safe HTML. Numbers in brackets up to n become links to the sources of the given line.
func Rich(s string, line int64, n int) template.HTML {
	var b strings.Builder
	ls := strings.Split(strings.ReplaceAll(s, "\r", ""), "\n")
	list, para := "", []string{}
	emph := func(t string) string {
		t = template.HTMLEscapeString(t)
		t = reBold.ReplaceAllString(t, "<strong>$1</strong>")
		t = reItalic.ReplaceAllString(t, "$1<em>$2</em>")
		return reCite.ReplaceAllStringFunc(t, func(m string) string {
			if k, _ := strconv.Atoi(m[1 : len(m)-1]); k >= 1 && k <= n {
				return fmt.Sprintf(`<a class="cite" href="#s%d-%d">%d</a>`, line, k, k)
			}
			return m
		})
	}
	inline := func(t string) string {
		var o strings.Builder
		parts := strings.Split(t, "`")
		for i, p := range parts {
			if i%2 == 1 && i < len(parts)-1 {
				o.WriteString("<code>" + template.HTMLEscapeString(p) + "</code>")
				continue
			}
			if i%2 == 1 {
				p = "`" + p
			}
			last := 0
			for _, m := range reLink.FindAllStringSubmatchIndex(p, -1) {
				o.WriteString(emph(p[last:m[0]]))
				o.WriteString(`<a href="` + template.HTMLEscapeString(p[m[4]:m[5]]) + `" rel="noopener noreferrer nofollow" target="_blank">` + template.HTMLEscapeString(p[m[2]:m[3]]) + `</a>`)
				last = m[1]
			}
			o.WriteString(emph(p[last:]))
		}
		return o.String()
	}
	endPara := func() {
		if len(para) > 0 {
			b.WriteString("<p>" + strings.Join(para, "<br>") + "</p>")
			para = para[:0]
		}
	}
	setList := func(k string) {
		endPara()
		if list != k {
			if list != "" {
				b.WriteString("</" + list + ">")
			}
			if k != "" {
				b.WriteString("<" + k + ">")
			}
			list = k
		}
	}
	cells := func(l string) []string {
		out := strings.Split(strings.Trim(strings.TrimSpace(l), "|"), "|")
		for i := range out {
			out[i] = inline(strings.TrimSpace(out[i]))
		}
		return out
	}
	for i := 0; i < len(ls); i++ {
		l := ls[i]
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") {
			setList("")
			b.WriteString("<pre><code>")
			for i++; i < len(ls) && !strings.HasPrefix(strings.TrimSpace(ls[i]), "```"); i++ {
				b.WriteString(template.HTMLEscapeString(ls[i]) + "\n")
			}
			b.WriteString("</code></pre>")
			continue
		}
		if strings.Contains(t, "|") && i+1 < len(ls) && strings.Contains(ls[i+1], "|") && reRule.MatchString(ls[i+1]) {
			setList("")
			b.WriteString(`<div class="scroll"><table><tr><th>` + strings.Join(cells(l), "</th><th>") + "</th></tr>")
			for i += 2; i < len(ls) && strings.Contains(ls[i], "|"); i++ {
				b.WriteString("<tr><td>" + strings.Join(cells(ls[i]), "</td><td>") + "</td></tr>")
			}
			b.WriteString("</table></div>")
			i--
			continue
		}
		if m := reHead.FindStringSubmatch(t); m != nil {
			setList("")
			h := strconv.Itoa(min(len(m[1])+1, 5))
			b.WriteString("<h" + h + ">" + inline(m[2]) + "</h" + h + ">")
		} else if m := reBullet.FindStringSubmatch(l); m != nil {
			setList("ul")
			b.WriteString("<li>" + inline(m[1]) + "</li>")
		} else if m := reNumber.FindStringSubmatch(l); m != nil {
			setList("ol")
			b.WriteString(`<li value="` + m[1] + `">` + inline(m[2]) + "</li>")
		} else if t == "---" || t == "***" {
			setList("")
			b.WriteString("<hr>")
		} else if q, ok := strings.CutPrefix(t, ">"); ok {
			setList("")
			q = inline(strings.TrimSpace(q))
			for ; i+1 < len(ls) && strings.HasPrefix(strings.TrimSpace(ls[i+1]), ">"); i++ {
				q += "<br>" + inline(strings.TrimSpace(strings.TrimSpace(ls[i+1])[1:]))
			}
			b.WriteString("<blockquote>" + q + "</blockquote>")
		} else if t == "" {
			if len(para) > 0 {
				endPara()
			}
		} else {
			if list != "" {
				setList("")
			}
			para = append(para, inline(t))
		}
	}
	setList("")
	return template.HTML(b.String())
}

// cited returns the source numbers used in an answer.
func cited(s string, n int) map[int]bool {
	out := map[int]bool{}
	for _, m := range reCite.FindAllStringSubmatch(s, -1) {
		if k, _ := strconv.Atoi(m[1]); k >= 1 && k <= n {
			out[k] = true
		}
	}
	return out
}
