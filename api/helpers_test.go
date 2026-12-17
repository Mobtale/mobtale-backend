package api

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func loadSpec(t *testing.T) *openapi3.T {
	t.Helper()
	spec, err := openapi3.NewLoader().LoadFromData(OpenAPISpec())
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	return spec
}

func usesErrorSchema(ref *openapi3.ResponseRef) bool {
	media := ref.Value.Content.Get("application/json")
	return media != nil && media.Schema != nil && media.Schema.Ref == "#/components/schemas/Error"
}

func isSdkOnly(op *openapi3.Operation) bool {
	if op.Security == nil || len(*op.Security) != 1 {
		return false
	}
	_, ok := (*op.Security)[0]["sdkSession"]
	return ok
}

func enumStrings(schema *openapi3.Schema) []string {
	values := make([]string, 0, len(schema.Enum))
	for _, v := range schema.Enum {
		if s, ok := v.(string); ok {
			values = append(values, s)
		}
	}
	return values
}
