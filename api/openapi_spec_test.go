package api

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestOpenAPISpecIsValid(t *testing.T) {
	spec := loadSpec(t)
	if err := spec.Validate(context.Background()); err != nil {
		t.Fatalf("spec is not valid OpenAPI: %v", err)
	}
}

func TestOpenAPISpecCoversPilotEndpoints(t *testing.T) {
	spec := loadSpec(t)
	pilot := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/v1/sdk/sessions"},
		{http.MethodGet, "/v1/partner/config"},
		{http.MethodPost, "/v1/ad-requests"},
		{http.MethodPost, "/v1/engagement-sessions"},
		{http.MethodPost, "/v1/engagements/{engagementId}/complete"},
		{http.MethodGet, "/v1/credits/balance"},
		{http.MethodGet, "/v1/credits/transactions"},
		{http.MethodPost, "/v1/redemptions"},
		{http.MethodPost, "/v1/redemptions/{redemptionId}/confirm"},
		{http.MethodPost, "/v1/redemptions/{redemptionId}/cancel"},
		{http.MethodPost, "/v1/events:batch"},
	}
	for _, endpoint := range pilot {
		t.Run(endpoint.method+" "+endpoint.path, func(t *testing.T) {
			item := spec.Paths.Find(endpoint.path)
			if item == nil {
				t.Fatalf("path missing")
			}
			if item.GetOperation(endpoint.method) == nil {
				t.Fatalf("method missing")
			}
		})
	}
}

func TestEveryOperationHasSuccessAndErrorShapes(t *testing.T) {
	spec := loadSpec(t)
	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			t.Run(method+" "+path, func(t *testing.T) {
				if op.OperationID == "" {
					t.Error("missing operationId")
				}
				hasSuccess := false
				for status, ref := range op.Responses.Map() {
					if strings.HasPrefix(status, "2") {
						hasSuccess = true
						continue
					}
					if !usesErrorSchema(ref) {
						t.Errorf("response %s does not use the Error schema", status)
					}
				}
				if !hasSuccess {
					t.Error("no 2xx response")
				}
			})
		}
	}
}

func TestSdkOnlyOperationsRequireSdkHeaders(t *testing.T) {
	spec := loadSpec(t)
	sdkHeaders := []string{"X-SDK-Version", "X-Platform", "X-Device-Id"}
	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			if !isSdkOnly(op) {
				continue
			}
			t.Run(method+" "+path, func(t *testing.T) {
				for _, name := range sdkHeaders {
					param := op.Parameters.GetByInAndName(openapi3.ParameterInHeader, name)
					if param == nil || !param.Required {
						t.Errorf("required header %s missing", name)
					}
				}
			})
		}
	}
}

func TestDesignBusinessCodesAreInContract(t *testing.T) {
	spec := loadSpec(t)
	codes := enumStrings(spec.Components.Schemas["ErrorCode"].Value)
	codes = append(codes, enumStrings(spec.Components.Schemas["AdResponse"].Value.Properties["emptyReason"].Value)...)
	designCodes := []string{"NO_GIGS", "DAILY_CAP_REACHED", "SESSION_EXPIRED", "FRAUD_DETECTED", "BUDGET_EXHAUSTED", "SDK_VERSION_UNSUPPORTED"}
	for _, code := range designCodes {
		if !slices.Contains(codes, code) {
			t.Errorf("business code %s is not in the contract", code)
		}
	}
}
