package main

import (
	"context"
	"fmt"
	"log"

	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/transform"
	"github.com/htunn/simple-service-bus/pkg/transform/json"
	"github.com/htunn/simple-service-bus/pkg/transform/template"
	"github.com/htunn/simple-service-bus/pkg/transform/xml"
)

func main() {
	fmt.Println("Simple Service Bus - Transform Example")
	fmt.Println("=======================================")
	fmt.Println()

	ctx := context.Background()

	demonstrateJSON(ctx)
	demonstrateXML(ctx)
	demonstrateTemplate(ctx)

	fmt.Println("Transform example completed!")
}

func demonstrateJSON(ctx context.Context) {
	fmt.Println("1. JSON Transformation")
	fmt.Println("----------------------")

	t := json.New(transform.WithParameters(map[string]interface{}{
		"mappings": map[string]string{
			"customer_name": "name",
			"order_total":   "total",
		},
	}))

	msg := message.NewMessage([]byte(`{"customer_name":"Alice","order_total":99.99,"internal_id":"x"}`))
	msg.ContentType = "application/json"

	result, err := t.Transform(ctx, msg)
	if err != nil {
		log.Fatalf("json transform: %v", err)
	}
	fmt.Printf("Input:  %s\n", string(msg.Body))
	fmt.Printf("Output: %s\n\n", string(result.Body))
}

func demonstrateXML(ctx context.Context) {
	fmt.Println("2. XML to JSON Transformation")
	fmt.Println("-----------------------------")

	toXML := xml.New(
		transform.WithInputFormat("json"),
		transform.WithOutputFormat("xml"),
		transform.WithParameters(map[string]interface{}{"root": "order"}),
	)

	msg := message.NewMessage([]byte(`{"id":"123","item":"Widget","qty":5}`))
	msg.ContentType = "application/json"

	result, err := toXML.Transform(ctx, msg)
	if err != nil {
		log.Fatalf("to XML: %v", err)
	}
	fmt.Printf("JSON to XML:\n%s\n", string(result.Body))

	toJSON := xml.New(
		transform.WithInputFormat("xml"),
		transform.WithOutputFormat("json"),
	)

	result2, err := toJSON.Transform(ctx, result)
	if err != nil {
		log.Fatalf("to JSON: %v", err)
	}
	fmt.Printf("XML to JSON:\n%s\n\n", string(result2.Body))
}

func demonstrateTemplate(ctx context.Context) {
	fmt.Println("3. Template Transformation")
	fmt.Println("--------------------------")

	tmpl := `{"greeting": "Hello {{.body.name}}!", "source": "{{.headers.X-Source}}"}`
	t := template.New(template.WithTemplateString(tmpl))

	msg := message.NewMessage([]byte(`{"name":"Bob"}`))
	msg.ContentType = "application/json"
	msg.Headers["X-Source"] = "example-app"

	result, err := t.Transform(ctx, msg)
	if err != nil {
		log.Fatalf("template: %v", err)
	}
	fmt.Printf("Template: %s\n", tmpl)
	fmt.Printf("Output:   %s\n\n", string(result.Body))
}
