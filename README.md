# gohtml

`gohtml` is a fast, minimalist HTML generator for Go.

It is an alternative to templating engines, like `html/template`,
for use with, e.g., [htmx](https://htmx.org/).

**Pros:**

- use familiar Go syntax
- use efficient string building techniques
- optional automatic indentation

## Installation

```bash
go get github.com/LabMarket/gohtml
```

## Tutorial

A tag is created by calling a function of the corresponding name,
and rendered using `Render`:

```go
package main

import (
	"fmt"
	"github.com/LabMarket/gohtml"
)

func main() {
	fmt.Println(gohtml.Render(gohtml.P("text")))
}
```

Tag attributes are specified using key-value pairs:

```go
package main

import (
	"fmt"
	"github.com/LabMarket/gohtml"
)

func main() {
	fmt.Println(gohtml.Render(gohtml.Br("id", 1)))
}
```

The innerHTML can be a slice of tags:

```go
package main

import (
	"fmt"
	"github.com/LabMarket/gohtml"
)

func main() {
	fmt.Println(gohtml.Render(
		gohtml.Div([]gohtml.Tag{
			gohtml.Span("item 1"),
			gohtml.Span("item 2"),
		}),
	))
}
```

## Options

By default, the inner string of a tag is not escaped.
To escape the inner string, use the `Escape` function:

```go
package main

import (
	"fmt"
	"github.com/LabMarket/gohtml"
)

func main() {
	gohtml.Escape(true)
	defer gohtml.Escape(false)
	fmt.Println(gohtml.Render(gohtml.P("<bold>text</bold>")))
}
```

When debugging your code, you can set global variable `indent` to `true`
to obtain HTML with tag indentation, e.g.,

```go
package main

import (
	"fmt"
	"github.com/LabMarket/gohtml"
)

func main() {
	gohtml.Indent(true)
	defer gohtml.Indent(false)
	fmt.Println(gohtml.Render(
		gohtml.Div("text\n", []gohtml.Tag{
			gohtml.Span("item 1"),
			gohtml.Span("item 2"),
		}),
	))
}
```

```