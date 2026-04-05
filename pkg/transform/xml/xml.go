// Package xml provides XML transformation utilities.
package xml

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transform"
)

// Transformer implements XML transformation.
type Transformer struct {
	opts *transform.Options
}

// New creates a new XML transformer.
func New(opts ...transform.Option) *Transformer {
	options := &transform.Options{
		InputFormat:  "application/xml",
		OutputFormat: "application/json",
		Parameters:   make(map[string]interface{}),
	}
	for _, opt := range opts {
		opt(options)
	}
	return &Transformer{opts: options}
}

// Name returns the transformer name.
func (t *Transformer) Name() string { return "xml" }

// SupportsContentType returns true for XML and JSON content types.
func (t *Transformer) SupportsContentType(contentType string) bool {
	return contentType == "application/xml" ||
		contentType == "text/xml" ||
		contentType == "application/json" ||
		contentType == "xml" || contentType == "json"
}

// Transform transforms between XML and JSON.
func (t *Transformer) Transform(ctx context.Context, msg *message.Message) (*message.Message, error) {
	var body []byte
	var err error
	var outContentType string

	isXMLInput := strings.Contains(msg.ContentType, "xml")

	if isXMLInput {
		// XML -> JSON
		m, err := XMLToMap(msg.Body)
		if err != nil {
			return nil, fmt.Errorf("xml parse error: %w", err)
		}
		m = applyFilters(m, t.opts.Parameters)
		body, err = json.MarshalIndent(m, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("json marshal error: %w", err)
		}
		outContentType = "application/json"
	} else {
		// JSON -> XML
		var m map[string]interface{}
		if err = json.Unmarshal(msg.Body, &m); err != nil {
			return nil, fmt.Errorf("json parse error: %w", err)
		}
		m = applyFilters(m, t.opts.Parameters)
		rootName := "root"
		if rn, ok := t.opts.Parameters["root"].(string); ok {
			rootName = rn
		}
		body, err = MapToXML(m, rootName)
		if err != nil {
			return nil, fmt.Errorf("xml marshal error: %w", err)
		}
		outContentType = "application/xml"
	}

	newMsg := &message.Message{
		ID:          msg.ID,
		Headers:     make(map[string]string),
		Body:        body,
		ContentType: outContentType,
		Timestamp:   msg.Timestamp,
		Metadata:    make(map[string]interface{}),
	}
	for k, v := range msg.Headers {
		newMsg.Headers[k] = v
	}
	for k, v := range msg.Metadata {
		newMsg.Metadata[k] = v
	}
	return newMsg, nil
}

func applyFilters(m map[string]interface{}, params map[string]interface{}) map[string]interface{} {
	if fields, ok := params["fields"].([]string); ok && len(fields) > 0 {
		filtered := make(map[string]interface{})
		for _, f := range fields {
			if v, exists := m[f]; exists {
				filtered[f] = v
			}
		}
		return filtered
	}
	if exclude, ok := params["exclude"].([]string); ok && len(exclude) > 0 {
		for _, f := range exclude {
			delete(m, f)
		}
	}
	return m
}

// xmlNode is used for generic XML parsing.
type xmlNode struct {
	XMLName  xml.Name
	Attrs    []xml.Attr `xml:",any,attr"`
	Content  string     `xml:",chardata"`
	Children []xmlNode  `xml:",any"`
}

// XMLToMap parses XML bytes into a map.
func XMLToMap(data []byte) (map[string]interface{}, error) {
	var node xmlNode
	if err := xml.Unmarshal(data, &node); err != nil {
		return nil, err
	}
	result := make(map[string]interface{})
	result[node.XMLName.Local] = nodeToValue(node)
	return result, nil
}

func nodeToValue(n xmlNode) interface{} {
	if len(n.Children) == 0 {
		return strings.TrimSpace(n.Content)
	}

	m := make(map[string]interface{})
	for _, child := range n.Children {
		name := child.XMLName.Local
		val := nodeToValue(child)
		if existing, ok := m[name]; ok {
			switch v := existing.(type) {
			case []interface{}:
				m[name] = append(v, val)
			default:
				m[name] = []interface{}{v, val}
			}
		} else {
			m[name] = val
		}
	}
	return m
}

// MapToXML converts a map to XML bytes with a root element.
func MapToXML(m map[string]interface{}, rootName string) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(xml.Header)
	buf.WriteString("<" + rootName + ">")
	if err := writeMapXML(&buf, m); err != nil {
		return nil, err
	}
	buf.WriteString("</" + rootName + ">")
	return buf.Bytes(), nil
}

func writeMapXML(w io.Writer, m map[string]interface{}) error {
	// Sort keys for deterministic output
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		v := m[k]
		switch val := v.(type) {
		case map[string]interface{}:
			fmt.Fprintf(w, "<%s>", k)
			if err := writeMapXML(w, val); err != nil {
				return err
			}
			fmt.Fprintf(w, "</%s>", k)
		case []interface{}:
			for _, item := range val {
				fmt.Fprintf(w, "<%s>", k)
				if sub, ok := item.(map[string]interface{}); ok {
					if err := writeMapXML(w, sub); err != nil {
						return err
					}
				} else {
					fmt.Fprintf(w, "%v", item)
				}
				fmt.Fprintf(w, "</%s>", k)
			}
		default:
			fmt.Fprintf(w, "<%s>%v</%s>", k, val, k)
		}
	}
	return nil
}
