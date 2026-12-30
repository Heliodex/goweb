//go:build js && wasm

package main

import "syscall/js"

type (
	Attrs map[string]any

	Element interface {
		Render() js.Value
	}

	Elements []Element

	TagElement struct {
		name string
		attrs Attrs
		events map[string]func()
		children Elements
	}

	ComputedElement struct {
		Computed[TagElement]
	}

	TextNode struct {
		Text string
	}
)

func NewComputedElement(compute Compute[TagElement]) *ComputedElement {
	c := NewComputed(compute)

	return &ComputedElement{
		Computed: *c,
	}
}

func (e TagElement) Attr(key string, value any) TagElement {
	if e.attrs == nil {
		e.attrs = make(Attrs, 1)
	}

	e.attrs[key] = value

	return e
}

func (e TagElement) Children(children ...Element) TagElement {
	e.children = children

	return e
}

func (e TagElement) On(event string, handler func()) TagElement {
	if e.events == nil {
		e.events = make(map[string]func(), 1)
	}

	e.events[event] = handler

	return e
}

func (e TagElement) Render() js.Value {
	doc := js.Global().Get("document")
	el := doc.Call("createElement", e.name)

	for k, v := range e.attrs {
		el.Set(k, v)
	}

	for event, handler := range e.events {
		el.Call("addEventListener", event, MakeFunc(handler))
	}

	for _, child := range e.children {
		el.Call("appendChild", renderElement(child))
	}

	return el
}

func (n TextNode) Render() js.Value {
	doc := js.Global().Get("document")

	return doc.Call("createTextNode", n.Text)
}

func (e *ComputedElement) Render() js.Value {
	node := TagElement(e.compute(nilNotifier)).Render()

	node.Call("setAttribute", "data-dynamic-id", e.ID)

	doc := js.Global().Get("document")

	// if an element with the same ID already exists, replace it
	if existing := doc.Call("querySelector", "[data-dynamic-id='"+e.ID+"']"); existing.Truthy() {
		existing.Call("replaceWith", node)
	}

	return node
}

func e(name string) TagElement {
	return TagElement{
		name: name,
	}
}
