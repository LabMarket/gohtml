package gohtml

import (
	"fmt"
	"strings"
)

var (
	indent = false
	escape = false
)

func Indent(value bool) {
	indent = value
}

func Escape(value bool) {
	escape = value
}

type Tag func() string

func Render(tags ...Tag) string {
	var b strings.Builder
	for _, t := range tags {
		b.WriteString(t())
	}
	return b.String()
}

func tag(tagName string, inner any, attrs ...any) Tag {
	return func() string {
		var b strings.Builder
		b.WriteString(fmt.Sprintf("<%s", tagName))
		for i := 0; i < len(attrs); i += 2 {
			k := attrs[i].(string)
			v := attrs[i+1]
			switch val := v.(type) {
			case bool:
				if val {
					b.WriteString(fmt.Sprintf(" %s", k))
				}
			case string:
				b.WriteString(fmt.Sprintf(` %s="%s"`, k, val))
			default:
				b.WriteString(fmt.Sprintf(` %s="%v"`, k, val))
			}
		}
		b.WriteString(">")

		if inner != nil {
			if indent {
				b.WriteString("\n")
			}
			switch v := inner.(type) {
			case string:
				if escape {
					b.WriteString(escapeHTML(v))
				} else {
					b.WriteString(v)
				}
			case Tag:
				b.WriteString(v())
			case []Tag:
				for _, t := range v {
					b.WriteString(t())
				}
			}
			if indent {
				b.WriteString("\n")
			}
			b.WriteString(fmt.Sprintf("</%s>", tagName))
		}

		if indent {
			b.WriteString("\n")
		}
		return b.String()
	}
}

func SoloTag(tagName string, attrs ...any) Tag {
	return tag(tagName, nil, attrs...)
}

func TagWithInner(tagName string, inner any, attrs ...any) Tag {
	return tag(tagName, inner, attrs...)
}

func A(inner any, attrs ...any) Tag {
	return TagWithInner("a", inner, attrs...)
}

func Abbr(inner any, attrs ...any) Tag {
	return TagWithInner("abbr", inner, attrs...)
}

func Address(inner any, attrs ...any) Tag {
	return TagWithInner("address", inner, attrs...)
}

func Area(attrs ...any) Tag {
	return SoloTag("area", attrs...)
}

func Article(inner any, attrs ...any) Tag {
	return TagWithInner("article", inner, attrs...)
}

func Aside(inner any, attrs ...any) Tag {
	return TagWithInner("aside", inner, attrs...)
}

func Audio(inner any, attrs ...any) Tag {
	return TagWithInner("audio", inner, attrs...)
}

func B(inner any, attrs ...any) Tag {
	return TagWithInner("b", inner, attrs...)
}

func Base(attrs ...any) Tag {
	return SoloTag("base", attrs...)
}

func Bdi(inner any, attrs ...any) Tag {
	return TagWithInner("bdi", inner, attrs...)
}

func Bdo(inner any, attrs ...any) Tag {
	return TagWithInner("bdo", inner, attrs...)
}

func Blockquote(inner any, attrs ...any) Tag {
	return TagWithInner("blockquote", inner, attrs...)
}

func Body(inner any, attrs ...any) Tag {
	return TagWithInner("body", inner, attrs...)
}

func Br(attrs ...any) Tag {
	return SoloTag("br", attrs...)
}

func Button(inner any, attrs ...any) Tag {
	return TagWithInner("button", inner, attrs...)
}

func Canvas(inner any, attrs ...any) Tag {
	return TagWithInner("canvas", inner, attrs...)
}

func Caption(inner any, attrs ...any) Tag {
	return TagWithInner("caption", inner, attrs...)
}

func Cite(inner any, attrs ...any) Tag {
	return TagWithInner("cite", inner, attrs...)
}

func Code(inner any, attrs ...any) Tag {
	return TagWithInner("code", inner, attrs...)
}

func Col(inner any, attrs ...any) Tag {
	return TagWithInner("col", inner, attrs...)
}

func Colgroup(inner any, attrs ...any) Tag {
	return TagWithInner("colgroup", inner, attrs...)
}

func Data(inner any, attrs ...any) Tag {
	return TagWithInner("data", inner, attrs...)
}

func Datalist(inner any, attrs ...any) Tag {
	return TagWithInner("datalist", inner, attrs...)
}

func Dd(inner any, attrs ...any) Tag {
	return TagWithInner("dd", inner, attrs...)
}

func Del(inner any, attrs ...any) Tag {
	return TagWithInner("del", inner, attrs...)
}

func Details(inner any, attrs ...any) Tag {
	return TagWithInner("details", inner, attrs...)
}

func Dfn(inner any, attrs ...any) Tag {
	return TagWithInner("dfn", inner, attrs...)
}

func Dialog(inner any, attrs ...any) Tag {
	return TagWithInner("dialog", inner, attrs...)
}

func Div(inner any, attrs ...any) Tag {
	return TagWithInner("div", inner, attrs...)
}

func Dl(inner any, attrs ...any) Tag {
	return TagWithInner("dl", inner, attrs...)
}

func Dt(inner any, attrs ...any) Tag {
	return TagWithInner("dt", inner, attrs...)
}

func Em(inner any, attrs ...any) Tag {
	return TagWithInner("em", inner, attrs...)
}

func Embed(inner any, attrs ...any) Tag {
	return TagWithInner("embed", inner, attrs...)
}

func Fieldset(inner any, attrs ...any) Tag {
	return TagWithInner("fieldset", inner, attrs...)
}

func Figcaption(inner any, attrs ...any) Tag {
	return TagWithInner("figcaption", inner, attrs...)
}

func Figure(inner any, attrs ...any) Tag {
	return TagWithInner("figure", inner, attrs...)
}

func Footer(inner any, attrs ...any) Tag {
	return TagWithInner("footer", inner, attrs...)
}

func Form(inner any, attrs ...any) Tag {
	return TagWithInner("form", inner, attrs...)
}

func H1(inner any, attrs ...any) Tag {
	return TagWithInner("h1", inner, attrs...)
}

func H2(inner any, attrs ...any) Tag {
	return TagWithInner("h2", inner, attrs...)
}

func H3(inner any, attrs ...any) Tag {
	return TagWithInner("h3", inner, attrs...)
}

func H4(inner any, attrs ...any) Tag {
	return TagWithInner("h4", inner, attrs...)
}

func H5(inner any, attrs ...any) Tag {
	return TagWithInner("h5", inner, attrs...)
}

func H6(inner any, attrs ...any) Tag {
	return TagWithInner("h6", inner, attrs...)
}

func Head(inner any, attrs ...any) Tag {
	return TagWithInner("head", inner, attrs...)
}

func Header(inner any, attrs ...any) Tag {
	return TagWithInner("header", inner, attrs...)
}

func Hr(attrs ...any) Tag {
	return SoloTag("hr", attrs...)
}

func Html(inner any, attrs ...any) Tag {
	return TagWithInner("html", inner, attrs...)
}

func I(inner any, attrs ...any) Tag {
	return TagWithInner("i", inner, attrs...)
}

func Iframe(inner any, attrs ...any) Tag {
	return TagWithInner("iframe", inner, attrs...)
}

func Img(attrs ...any) Tag {
	return SoloTag("img", attrs...)
}

func Input(attrs ...any) Tag {
	return SoloTag("input", attrs...)
}

func Ins(inner any, attrs ...any) Tag {
	return TagWithInner("ins", inner, attrs...)
}

func Kbd(inner any, attrs ...any) Tag {
	return TagWithInner("kbd", inner, attrs...)
}

func Label(inner any, attrs ...any) Tag {
	return TagWithInner("label", inner, attrs...)
}

func Legend(inner any, attrs ...any) Tag {
	return TagWithInner("legend", inner, attrs...)
}

func Li(inner any, attrs ...any) Tag {
	return TagWithInner("li", inner, attrs...)
}

func Link(attrs ...any) Tag {
	return SoloTag("link", attrs...)
}

func Main(inner any, attrs ...any) Tag {
	return TagWithInner("main", inner, attrs...)
}

func Map(inner any, attrs ...any) Tag {
	return TagWithInner("map", inner, attrs...)
}

func Mark(inner any, attrs ...any) Tag {
	return TagWithInner("mark", inner, attrs...)
}

func Meta(attrs ...any) Tag {
	return SoloTag("meta", attrs...)
}

func Nav(inner any, attrs ...any) Tag {
	return TagWithInner("nav", inner, attrs...)
}

func Noscript(inner any, attrs ...any) Tag {
	return TagWithInner("noscript", inner, attrs...)
}

func Object(inner any, attrs ...any) Tag {
	return TagWithInner("object", inner, attrs...)
}

func Ol(inner any, attrs ...any) Tag {
	return TagWithInner("ol", inner, attrs...)
}

func Optgroup(inner any, attrs ...any) Tag {
	return TagWithInner("optgroup", inner, attrs...)
}

func Option(inner any, attrs ...any) Tag {
	return TagWithInner("option", inner, attrs...)
}

func Output(inner any, attrs ...any) Tag {
	return TagWithInner("output", inner, attrs...)
}

func P(inner any, attrs ...any) Tag {
	return TagWithInner("p", inner, attrs...)
}

func Param(attrs ...any) Tag {
	return SoloTag("param", attrs...)
}

func Picture(inner any, attrs ...any) Tag {
	return TagWithInner("picture", inner, attrs...)
}

func Pre(inner any, attrs ...any) Tag {
	return TagWithInner("pre", inner, attrs...)
}

func Progress(inner any, attrs ...any) Tag {
	return TagWithInner("progress", inner, attrs...)
}

func Q(inner any, attrs ...any) Tag {
	return TagWithInner("q", inner, attrs...)
}

func Rp(inner any, attrs ...any) Tag {
	return TagWithInner("rp", inner, attrs...)
}

func Rt(inner any, attrs ...any) Tag {
	return TagWithInner("rt", inner, attrs...)
}

func Ruby(inner any, attrs ...any) Tag {
	return TagWithInner("ruby", inner, attrs...)
}

func S(inner any, attrs ...any) Tag {
	return TagWithInner("s", inner, attrs...)
}

func Samp(inner any, attrs ...any) Tag {
	return TagWithInner("samp", inner, attrs...)
}

func Script(inner any, attrs ...any) Tag {
	return TagWithInner("script", inner, attrs...)
}

func Section(inner any, attrs ...any) Tag {
	return TagWithInner("section", inner, attrs...)
}

func Select(inner any, attrs ...any) Tag {
	return TagWithInner("select", inner, attrs...)
}

func Small(inner any, attrs ...any) Tag {
	return TagWithInner("small", inner, attrs...)
}

func Source(attrs ...any) Tag {
	return SoloTag("source", attrs...)
}

func Span(inner any, attrs ...any) Tag {
	return TagWithInner("span", inner, attrs...)
}

func Strong(inner any, attrs ...any) Tag {
	return TagWithInner("strong", inner, attrs...)
}

func Style(inner any, attrs ...any) Tag {
	return TagWithInner("style", inner, attrs...)
}

func Sub(inner any, attrs ...any) Tag {
	return TagWithInner("sub", inner, attrs...)
}

func Summary(inner any, attrs ...any) Tag {
	return TagWithInner("summary", inner, attrs...)
}

func Sup(inner any, attrs ...any) Tag {
	return TagWithInner("sup", inner, attrs...)
}

func Svg(inner any, attrs ...any) Tag {
	return TagWithInner("svg", inner, attrs...)
}

func Table(inner any, attrs ...any) Tag {
	return TagWithInner("table", inner, attrs...)
}

func Tbody(inner any, attrs ...any) Tag {
	return TagWithInner("tbody", inner, attrs...)
}

func Td(inner any, attrs ...any) Tag {
	return TagWithInner("td", inner, attrs...)
}

func Template(inner any, attrs ...any) Tag {
	return TagWithInner("template", inner, attrs...)
}

func Textarea(inner any, attrs ...any) Tag {
	return TagWithInner("textarea", inner, attrs...)
}

func Tfoot(inner any, attrs ...any) Tag {
	return TagWithInner("tfoot", inner, attrs...)
}

func Th(inner any, attrs ...any) Tag {
	return TagWithInner("th", inner, attrs...)
}

func Thead(inner any, attrs ...any) Tag {
	return TagWithInner("thead", inner, attrs...)
}

func Time(inner any, attrs ...any) Tag {
	return TagWithInner("time", inner, attrs...)
}

func Title(inner any, attrs ...any) Tag {
	return TagWithInner("title", inner, attrs...)
}

func Tr(inner any, attrs ...any) Tag {
	return TagWithInner("tr", inner, attrs...)
}

func Track(attrs ...any) Tag {
	return SoloTag("track", attrs...)
}

func U(inner any, attrs ...any) Tag {
	return TagWithInner("u", inner, attrs...)
}

func Ul(inner any, attrs ...any) Tag {
	return TagWithInner("ul", inner, attrs...)
}

func Var(inner any, attrs ...any) Tag {
	return TagWithInner("var", inner, attrs...)
}

func Video(inner any, attrs ...any) Tag {
	return TagWithInner("video", inner, attrs...)
}

func Wbr(attrs ...any) Tag {
	return SoloTag("wbr", attrs...)
}

func escapeHTML(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
