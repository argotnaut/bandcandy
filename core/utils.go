package core

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"

	"github.com/creack/pty"
	"github.com/imroc/req/v3"
	"github.com/mattn/go-isatty"
	"github.com/nsf/termbox-go"
	"golang.org/x/net/html"
)

const (
	APP = "bandcandy"
)

type Empty struct{}

func GetElementWithClassFromHTML(doc *html.Node, class string) (output *html.Node, err error) {
	var parse func(*html.Node)
	parse = func(node *html.Node) {
		classAttrIdx := slices.IndexFunc(node.Attr, func(a html.Attribute) bool {
			return a.Key == "class"
		})

		// look for an element with the correct id
		if classAttrIdx > -1 && node.Attr[classAttrIdx].Val == class {
			output = node
			return // base case
		}
		// recurse
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			parse(child)
		}
	}
	parse(doc)
	if output == nil {
		err = fmt.Errorf("no elements with class '%s' found in HTML: %e", class, err)
	}
	return
}

func GetElementsWithTagFromHTML(doc *html.Node, data string) (output []*html.Node, err error) {
	var parse func(*html.Node)
	parse = func(node *html.Node) {
		if node.Data == data {
			output = append(output, node)
		}
		// recurse
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			parse(child)
		}
	}
	parse(doc)
	if len(output) < 1 {
		err = fmt.Errorf("no elements with tag name found in HTML")
	}
	return
}

func GetElementsWithAttributeFromHTML(doc *html.Node, attrName string) (output []*html.Node, err error) {
	var parse func(*html.Node)
	parse = func(node *html.Node) {
		if slices.ContainsFunc(node.Attr, func(a html.Attribute) bool { return a.Key == attrName }) {
			output = append(output, node)
		}
		// recurse
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			parse(child)
		}
	}
	parse(doc)
	if len(output) < 1 {
		err = fmt.Errorf("no elements with tag name found in HTML")
	}
	return
}

func GetValueFromAttribute(doc *html.Node, attrName string) (output string, err error) {
	var parse func(*html.Node)
	parse = func(node *html.Node) {
		// look for the given attribute on that element
		attrIdx := slices.IndexFunc(node.Attr, func(a html.Attribute) bool {
			return a.Key == attrName
		})
		if attrIdx > -1 {
			output = node.Attr[attrIdx].Val
			return // base case
		}
		// recurse
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			parse(child)
		}
	}
	parse(doc)
	if output == "" {
		return output, fmt.Errorf("no elements with attribute %s found in HTML: %e", attrName, err)
	}
	return
}

func GetElementWithIDFromHTML(doc *html.Node, id string) (output *html.Node, err error) {
	var parse func(*html.Node)
	parse = func(node *html.Node) {
		for _, attr := range node.Attr {
			if attr.Key == "id" && attr.Val == id {
				output = node
			}
		}
		// recurse
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			parse(child)
		}
	}
	parse(doc)
	if output == nil {
		err = fmt.Errorf("no elements with id '%s' found in HTML", id)
	}
	return
}

func GetTerminalSize() (width int, height int, err error) {
	cols := 80
	rows := 24

	OperatingSystem := runtime.GOOS
	switch OperatingSystem {
	case "windows":
		if err := termbox.Init(); err != nil {
			panic(err)
		}
		w, h := termbox.Size()
		termbox.Close()
		return w, h, nil
	default:
		if isatty.IsTerminal(os.Stdout.Fd()) {
			if rows, cols, err = pty.Getsize(os.Stdout); err != nil {
				return -1, -1, fmt.Errorf("failed to get the terminal size: %v", err)
			}
		}
	}
	return rows, cols, nil
}

func NilOr[T any](ptr *T, alt T) T {
	if ptr == nil {
		return alt
	}
	return *ptr
}

/*
Makes a web request and returns the response as an io.Reader
*/
func GetReaderFromURL(url string) (io.Reader, error) {
	client := req.C()
	client.ImpersonateFirefox()
	request := client.R()
	request.SetURL(url)

	resp, err := request.Get(url)
	if err != nil {
		return nil, fmt.Errorf("request failed: %e\n", err)
	}
	if !resp.IsSuccessState() {
		return nil, fmt.Errorf("blocked with Status Code: %d, response Body Snippet: %s", resp.StatusCode, resp.String()[:200])
	}
	return resp.Body, nil
}

/*
Makes a web request and returns the response as a byte slice
*/
func GetBytesFromURL(url string) ([]byte, error) {
	reader, err := GetReaderFromURL(url)
	if err != nil {
		return nil, err
	}
	respBytes, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("error reading bytes from response: %e", err)
	}
	return respBytes, nil
}
