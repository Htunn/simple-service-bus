package xml

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/htunn/simple-service-bus/pkg/message"
)

func TestXMLToMap(t *testing.T) {
	xmlData := []byte(`<root><name>Alice</name><age>30</age></root>`)
	m, err := XMLToMap(xmlData)
	if err != nil {
		t.Fatal(err)
	}
	root, ok := m["root"].(map[string]interface{})
	if !ok {
		t.Fatal("expected root map")
	}
	if root["name"] != "Alice" {
		t.Errorf("expected Alice, got %v", root["name"])
	}
}

func TestMapToXML(t *testing.T) {
	m := map[string]interface{}{
		"name": "Bob",
		"age":  "25",
	}
	data, err := MapToXML(m, "person")
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if !strings.Contains(s, "<name>Bob</name>") {
		t.Errorf("expected <name>Bob</name>, got %s", s)
	}
}

func TestTransformXMLToJSON(t *testing.T) {
	tr := New()
	msg := &message.Message{
		ID:          "1",
		Headers:     map[string]string{},
		Body:        []byte(`<root><key>value</key></root>`),
		ContentType: "application/xml",
		Metadata:    map[string]interface{}{},
	}

	result, err := tr.Transform(context.Background(), msg)
	if err != nil {
		t.Fatal(err)
	}

	if result.ContentType != "application/json" {
		t.Errorf("expected application/json, got %s", result.ContentType)
	}

	var m map[string]interface{}
	if err := json.Unmarshal(result.Body, &m); err != nil {
		t.Fatal(err)
	}
}

func TestTransformJSONToXML(t *testing.T) {
	tr := New()
	msg := &message.Message{
		ID:          "1",
		Headers:     map[string]string{},
		Body:        []byte(`{"name":"Alice","age":"30"}`),
		ContentType: "application/json",
		Metadata:    map[string]interface{}{},
	}

	result, err := tr.Transform(context.Background(), msg)
	if err != nil {
		t.Fatal(err)
	}

	if result.ContentType != "application/xml" {
		t.Errorf("expected application/xml, got %s", result.ContentType)
	}
	if !strings.Contains(string(result.Body), "<name>Alice</name>") {
		t.Errorf("expected Alice in XML, got %s", result.Body)
	}
}

func TestTransformInvalidXML(t *testing.T) {
	tr := New()
	msg := &message.Message{
		ID:          "1",
		Headers:     map[string]string{},
		Body:        []byte(`not xml`),
		ContentType: "application/xml",
		Metadata:    map[string]interface{}{},
	}

	_, err := tr.Transform(context.Background(), msg)
	if err == nil {
		t.Error("expected error for invalid XML")
	}
}

func TestName(t *testing.T) {
	tr := New()
	if tr.Name() != "xml" {
		t.Errorf("expected xml, got %s", tr.Name())
	}
}

func TestSupportsContentType(t *testing.T) {
	tr := New()
	if !tr.SupportsContentType("application/xml") {
		t.Error("should support application/xml")
	}
	if !tr.SupportsContentType("application/json") {
		t.Error("should support application/json")
	}
	if tr.SupportsContentType("text/plain") {
		t.Error("should not support text/plain")
	}
}

func TestXMLArrayElements(t *testing.T) {
	xmlData := []byte(`<root><item>a</item><item>b</item><item>c</item></root>`)
	m, err := XMLToMap(xmlData)
	if err != nil {
		t.Fatal(err)
	}
	root := m["root"].(map[string]interface{})
	items, ok := root["item"].([]interface{})
	if !ok {
		t.Fatal("expected array for repeated elements")
	}
	if len(items) != 3 {
		t.Errorf("expected 3 items, got %d", len(items))
	}
}
