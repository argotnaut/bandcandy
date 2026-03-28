package core

import (
	"fmt"
	"slices"

	"golang.org/x/net/html"
)

const APP = "bandcandy"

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
