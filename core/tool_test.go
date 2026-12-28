//go:build unit

// Copyright 2025 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/googleapis/mcp-toolbox-sdk-go/core/transport"
	mcp "github.com/googleapis/mcp-toolbox-sdk-go/core/transport/mcp/v20250618"
	"golang.org/x/oauth2"
)

// Dummy transport for tests
type dummyTransport struct {
	baseURL string
}

func (d *dummyTransport) BaseURL() string { return d.baseURL }
func (d *dummyTransport) GetTool(ctx context.Context, name string, h map[string]string) (*transport.ManifestSchema, error) {
	return nil, nil
}
func (d *dummyTransport) ListTools(ctx context.Context, set string, h map[string]string) (*transport.ManifestSchema, error) {
	return nil, nil
}
func (d *dummyTransport) InvokeTool(ctx context.Context, name string, p map[string]any, sp map[string]any, h map[string]string) (any, error) {
	return nil, nil
}

func TestToolboxTool_Getters(t *testing.T) {
	sampleParams := []ParameterSchema{
		{Name: "param_one", Type: "string"},
		{Name: "param_two", Type: "integer"},
	}

	tool := &ToolboxTool{
		name:        "my-test-tool",
		description: "A tool specifically for testing purposes.",
		parameters:  sampleParams,
		transport:   &dummyTransport{baseURL: "http://example.com"},
	}

	t.Run("Name Method Returns Correct Value", func(t *testing.T) {
		expected := "my-test-tool"
		if got := tool.Name(); got != expected {
			t.Fatalf("Expected Name() to be '%s', but got '%s'", expected, got)
		}
	})

	t.Run("Description Method Returns Correct Value", func(t *testing.T) {
		expected := "A tool specifically for testing purposes."
		if got := tool.Description(); got != expected {
			t.Fatalf("Expected Description() to be '%s', but got '%s'", expected, got)
		}
	})

	t.Run("Parameters Method Behavior", func(t *testing.T) {
		t.Run("Returns Correct Slice Content", func(t *testing.T) {
			params := tool.Parameters()
			if !reflect.DeepEqual(params, sampleParams) {
				t.Fatalf("Parameters() returned incorrect slice.\nExpected: %+v\nGot: %+v", sampleParams, params)
			}
		})

		t.Run("Returns A Safe Copy, Not a Reference", func(t *testing.T) {
			paramsFromMethod := tool.Parameters()

			paramsFromMethod[0].Name = "MODIFIED"

			internalParams := tool.parameters
			if internalParams[0].Name == "MODIFIED" {
				t.Fatalf("Parameters() returned a direct reference to the internal slice, not a copy. Modifying the returned slice dangerously changed the tool's internal state.")
			}
		})

		t.Run("Handles Case With No Parameters", func(t *testing.T) {
			emptyTool := &ToolboxTool{
				parameters: []ParameterSchema{},
				transport:  &dummyTransport{baseURL: "http://example.com"},
			}

			params := emptyTool.Parameters()

			if params == nil {
				t.Fatalf("Parameters() should return a non-nil, empty slice for a tool with no parameters, but got nil.")
			}
			if len(params) != 0 {
				t.Fatalf("Expected an empty slice from Parameters(), but got a slice of length %d", len(params))
			}
		})
	})
}

func TestDescribeParameters(t *testing.T) {
	testCases := []struct {
		name     string
		tool     *ToolboxTool
		expected string
	}{
		{
			name:     "Tool with no parameters",
			tool:     &ToolboxTool{parameters: []ParameterSchema{}},
			expected: "",
		},
		{
			name: "Tool with one parameter",
			tool: &ToolboxTool{
				parameters: []ParameterSchema{
					{Name: "city", Type: "string"},
				},
			},
			expected: "'city' (type: string, description: )",
		},
		{
			name: "Tool with multiple parameters",
			tool: &ToolboxTool{
				parameters: []ParameterSchema{
					{Name: "location", Type: "string"},
					{Name: "days", Type: "integer"},
					{Name: "include_extended", Type: "boolean"},
				},
			},
			expected: "'location' (type: string, description: ), 'days' (type: integer, description: ), 'include_extended' (type: boolean, description: )",
		},
		{
			name: "Tool with empty parameter slice",
			tool: &ToolboxTool{
				parameters: nil,
			},
			expected: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Action
			result := tc.tool.DescribeParameters()

			// Assert
			if result != tc.expected {
				t.Errorf("expected %q, but got %q", tc.expected, result)
			}
		})
	}
}

func TestToolFrom(t *testing.T) {
	// Base tool used for creating test instances.
	baseTool := &ToolboxTool{
		name:        "weather",
		description: "gets the weather",
		parameters: []ParameterSchema{
			{Name: "city", Type: "string"},
			{Name: "days", Type: "integer"},
		},
		boundParams: map[string]any{
			"units": "celsius", // Parameter already bound on the parent
		},
		authTokenSources: map[string]oauth2.TokenSource{
			"google": &mockTokenSource{}, // Auth source already set on parent
		},
		transport: &dummyTransport{baseURL: "http://example.com"},
	}

	getTestTool := func() *ToolboxTool {
		return baseTool.cloneToolboxTool()
	}

	t.Run("Binding a new parameter - Success", func(t *testing.T) {
		tool := getTestTool()
		newTool, err := tool.ToolFrom(WithBindParamString("city", "London"))
		if err != nil {
			t.Fatalf("ToolFrom failed unexpectedly: %v", err)
		}
		if val, ok := newTool.boundParams["city"]; !ok || val != "London" {
			t.Errorf("Expected 'city' to be bound to 'London', but it was not")
		}
		if len(newTool.parameters) != 1 || newTool.parameters[0].Name != "days" {
			t.Error("Expected 'city' to be removed from the unbound parameters list")
		}
	})

	t.Run("Negative Test - fails when overriding an existing bound parameter", func(t *testing.T) {
		tool := getTestTool()
		_, err := tool.ToolFrom(WithBindParamString("units", "fahrenheit"))
		if err == nil {
			t.Fatal("Expected an error when overriding 'units' parameter, but got nil")
		}
		if !strings.Contains(err.Error(), "cannot override existing bound parameter: 'units'") {
			t.Errorf("Incorrect error message for override. Got: %v", err)
		}
	})

	t.Run("Negative Test - fails when overriding an existing auth source", func(t *testing.T) {
		tool := getTestTool()
		_, err := tool.ToolFrom(WithAuthTokenString("google", "new-token"))
		if err == nil {
			t.Fatal("Expected an error when overriding 'google' auth source, but got nil")
		}
		if !strings.Contains(err.Error(), "cannot override existing auth token source: 'google'") {
			t.Errorf("Incorrect error message for override. Got: %v", err)
		}
	})

	t.Run("Negative Test - fails when using WithStrict option", func(t *testing.T) {
		tool := getTestTool()
		_, err := tool.ToolFrom(WithStrict(true))
		if err == nil {
			t.Fatal("Expected an error when using WithStrict, but got nil")
		}
		if !strings.Contains(err.Error(), "WithStrict option is not applicable") {
			t.Errorf("Incorrect error message for WithStrict. Got: %v", err)
		}
	})

	t.Run("Negative Test - binding a completely unknown parameter", func(t *testing.T) {
		tool := getTestTool()
		_, err := tool.ToolFrom(WithBindParamString("country", "UK"))
		if err == nil {
			t.Fatal("Expected an error when binding an unknown parameter, but got nil")
		}
		if !strings.Contains(err.Error(), "no parameter named 'country'") {
			t.Errorf("Incorrect error message for unknown parameter. Got: %q", err.Error())
		}
	})

	t.Run("Negative Test - conflicting options are provided", func(t *testing.T) {
		tool := getTestTool()
		_, err := tool.ToolFrom(
			WithBindParamString("city", "A"),
			WithBindParamString("city", "B"),
		)
		if err == nil {
			t.Fatal("Expected an error from a duplicate option, but got nil")
		}
		if !strings.Contains(err.Error(), "duplicate parameter binding") {
			t.Errorf("Incorrect error message for conflicting options. Got: %q", err.Error())
		}
	})
}

func TestCloneToolboxTool(t *testing.T) {
	// 1. Setup an original tool with populated maps and slices to test deep copying.
	originalTransport := &dummyTransport{baseURL: "http://example.com"}
	originalTool := &ToolboxTool{
		name:        "original_tool",
		description: "An original tool to be cloned.",
		transport:   originalTransport,
		parameters: []ParameterSchema{
			{Name: "p1", Type: "string"},
		},
		boundParams: map[string]any{
			"b1":        "value1",
			"callbacks": []string{"original_func"},
		},
		authTokenSources: map[string]oauth2.TokenSource{
			"auth1": &mockTokenSource{},
		},
		requiredAuthnParams: map[string][]string{
			"req1": {"google", "github"},
		},
		requiredAuthzTokens: []string{"system_token"},
		clientHeaderSources: map[string]oauth2.TokenSource{
			"header1": &mockTokenSource{},
		},
		boundParamSchemas: make(map[string]ParameterSchema),
	}

	clone := originalTool.cloneToolboxTool()

	if originalTool == clone {
		t.Fatal("Clone should not be the same instance (pointer) as the original")
	}
	if !reflect.DeepEqual(originalTool, clone) {
		t.Fatal("Initial clone is not deeply equal to the original")
	}

	if clone.transport != originalTool.transport {
		t.Error("Clone should share the same transport reference")
	}

	t.Run("Negative Test - modifying clone's boundParams map", func(t *testing.T) {
		clone.boundParams["b2"] = "newValue"
		delete(clone.boundParams, "b1")

		if _, exists := originalTool.boundParams["b2"]; exists {
			t.Error("Modifying clone's boundParams added a key to the original's map")
		}
		if _, exists := originalTool.boundParams["b1"]; !exists {
			t.Error("Modifying clone's boundParams deleted a key from the original's map")
		}
	})

	t.Run("Negative Test - modifying clone's parameters slice", func(t *testing.T) {
		clone.parameters = append(clone.parameters, ParameterSchema{Name: "p2"})

		if len(originalTool.parameters) != 1 {
			t.Errorf("Appending to clone's parameters slice changed the length of the original. Got length %d, want 1", len(originalTool.parameters))
		}
	})

	t.Run("Negative Test - modifying nested slice in requiredAuthnParams map", func(t *testing.T) {
		clone.requiredAuthnParams["req1"][0] = "overwritten_value"
		clone.requiredAuthnParams["req1"] = append(clone.requiredAuthnParams["req1"], "new_service")

		originalSlice := originalTool.requiredAuthnParams["req1"]
		if originalSlice[0] != "google" {
			t.Errorf("Modifying a nested slice in the clone's map changed a value in the original's slice. Got %q, want 'google'", originalSlice[0])
		}
		if len(originalSlice) != 2 {
			t.Errorf("Appending to a nested slice in the clone's map changed the length of the original's slice. Got length %d, want 2", len(originalSlice))
		}
	})

	t.Run("Negative Test - modifying a slice within boundParams map", func(t *testing.T) {
		// This test verifies that reference types within the boundParams map are not shared.
		// Note: The current cloneToolboxTool implementation performs a shallow copy of this map's
		// values, so this test would fail unless the clone function is updated to deep copy them.

		// Action: Modify the slice inside the clone's map.
		clonedSlice := clone.boundParams["callbacks"].([]string)
		clonedSlice[0] = "modified_func"

		// Assert: Check if the original tool's slice was affected.
		originalSlice := originalTool.boundParams["callbacks"].([]string)
		if originalSlice[0] != "original_func" {
			t.Error("Modifying a slice in the clone's boundParams affected the original (shallow copy bug)")
		}
	})

	t.Run("Negative Test - modifying clone's authTokenSources map", func(t *testing.T) {
		clone.authTokenSources["auth2"] = &mockTokenSource{}

		if len(originalTool.authTokenSources) != 1 {
			t.Errorf("Modifying clone's authTokenSources map changed the length of the original. Got length %d, want 1", len(originalTool.authTokenSources))
		}
	})
}

func TestValidateAndBuildPayload(t *testing.T) {
	// A base tool where some parameters are unbound and others are bound.
	baseTool := &ToolboxTool{
		parameters: []ParameterSchema{
			{Name: "city", Type: "string"},
			{Name: "days", Type: "integer"},
			// "units" and "api_key" are NOT in this slice because they are bound.
		},
		boundParams: map[string]any{
			"units": "metric", // A static bound parameter
			"api_key": func() (string, error) { // A function-based bound parameter
				return "secret-key", nil
			},
		},
	}

	t.Run("Happy Path - combines user input and bound params", func(t *testing.T) {
		input := map[string]any{
			"city": "London",
			"days": 5,
		}

		payload, err := baseTool.validateAndBuildPayload(input)
		if err != nil {
			t.Fatalf("validateAndBuildPayload failed unexpectedly: %v", err)
		}

		expectedPayload := map[string]any{
			"city":    "London",
			"days":    5,
			"units":   "metric",
			"api_key": "secret-key",
		}

		if !reflect.DeepEqual(payload, expectedPayload) {
			t.Errorf("Payload mismatch.\nExpected: %v\nGot:      %v", expectedPayload, payload)
		}
	})

	t.Run("Happy Path - resolves map and map function bound parameters", func(t *testing.T) {
		toolWithMaps := &ToolboxTool{
			parameters: []ParameterSchema{
				{Name: "query", Type: "string"},
			},
			boundParams: map[string]any{
				"static_map": map[string]string{"key": "value"},
				"func_map": func() (map[string]int, error) {
					return map[string]int{"count": 42}, nil
				},
			},
		}

		input := map[string]any{
			"query": "test query",
		}

		payload, err := toolWithMaps.validateAndBuildPayload(input)
		if err != nil {
			t.Fatalf("validateAndBuildPayload failed unexpectedly: %v", err)
		}

		expectedPayload := map[string]any{
			"query":      "test query",
			"static_map": map[string]string{"key": "value"},
			"func_map":   map[string]int{"count": 42},
		}

		if !reflect.DeepEqual(payload, expectedPayload) {
			t.Errorf("Payload mismatch.\nExpected: %v\nGot:      %v", expectedPayload, payload)
		}
	})

	t.Run("Negative Test - fails on type validation error", func(t *testing.T) {
		input := map[string]any{
			"city": "Paris",
			"days": "five", // Incorrect type
		}

		_, err := baseTool.validateAndBuildPayload(input)

		if err == nil {
			t.Fatal("Expected a type validation error, but got nil")
		}
		if !strings.Contains(err.Error(), "expects an integer, but got string") {
			t.Errorf("Incorrect error message for type mismatch. Got: %v", err)
		}
	})

	t.Run("Negative Test - fails on extra parameter provided in input", func(t *testing.T) {
		input := map[string]any{
			"city":        "Tokyo",
			"extra_param": "this should now cause an error",
		}

		_, err := baseTool.validateAndBuildPayload(input)

		if err == nil {
			t.Fatal("Expected an error for extra parameter, but got nil")
		}
		if !strings.Contains(err.Error(), "unexpected parameter 'extra_param' provided") {
			t.Errorf("Incorrect error message for extra parameter. Got: %v", err)
		}
	})

	t.Run("Success on nested object in payload", func(t *testing.T) {
		// Create a tool with an object (map) parameter
		toolWithMap := &ToolboxTool{
			parameters: []ParameterSchema{
				{Name: "metadata", Type: "object"},
			},
		}

		// Try to provide a nested map as the value for the object parameter
		input := map[string]any{
			"metadata": map[string]any{
				"inner": map[string]any{"nested": "value"},
			},
		}

		_, err := toolWithMap.validateAndBuildPayload(input)
		if err != nil {
			t.Fatalf("Expected nested maps to be accepted for object parameters, but got an error: %v", err)
		}
	})

	t.Run("Success - bound map can contain nested structures", func(t *testing.T) {
		toolWithNestedMap := &ToolboxTool{
			boundParams: map[string]any{
				"invalid_map": map[string]any{
					"nested_key": map[string]string{"k": "v"},
				},
			},
		}

		_, err := toolWithNestedMap.validateAndBuildPayload(map[string]any{})
		if err != nil {
			t.Fatalf("Expected nested maps to be accepted for object parameters, but got an error: %v", err)
		}
	})

	t.Run("Negative Test - fails when bound function returns an error", func(t *testing.T) {
		toolWithFailingFunc := &ToolboxTool{
			boundParams: map[string]any{
				"api_key": func() (string, error) {
					return "", errors.New("failed to retrieve key")
				},
			},
		}

		_, err := toolWithFailingFunc.validateAndBuildPayload(map[string]any{})

		if err == nil {
			t.Fatal("Expected an error from a failing bound function, but got nil")
		}
		if !strings.Contains(err.Error(), "failed to resolve bound parameter function for 'api_key'") {
			t.Errorf("Incorrect error message for function resolution failure. Got: %v", err)
		}
	})

	t.Run("Negative Test - fails when user input targets a bound parameter", func(t *testing.T) {
		// This test ensures that if a parameter is bound, the user cannot
		// attempt to provide a value for it.
		toolWithBoundUnits := &ToolboxTool{
			parameters: []ParameterSchema{{Name: "city", Type: "string"}},
			boundParams: map[string]any{
				"units": "metric",
			},
		}

		input := map[string]any{
			"city":  "UserCity",
			"units": "imperial", // User tries to provide a value for a bound param
		}

		_, err := toolWithBoundUnits.validateAndBuildPayload(input)

		if err == nil {
			t.Fatal("Expected an error when providing input for a bound parameter, but got nil")
		}
		if !strings.Contains(err.Error(), "unexpected parameter 'units' provided") {
			t.Errorf("Incorrect error message for bound parameter override. Got: %v", err)
		}
	})

	t.Run("Default parameter is injected when not provided", func(t *testing.T) {
		toolWithDefault := &ToolboxTool{
			parameters: []ParameterSchema{
				{Name: "city", Type: "string"},
				{Name: "units", Type: "string", Default: "metric"},
			},
			boundParams: map[string]any{},
		}

		input := map[string]any{
			"city": "London",
		}

		payload, err := toolWithDefault.validateAndBuildPayload(input)
		if err != nil {
			t.Fatalf("validateAndBuildPayload failed unexpectedly: %v", err)
		}

		expectedPayload := map[string]any{
			"city":  "London",
			"units": "metric", // Injected default
		}

		if !reflect.DeepEqual(payload, expectedPayload) {
			t.Errorf("Payload mismatch.\nExpected: %v\nGot:      %v", expectedPayload, payload)
		}
	})

	t.Run("User input overrides default parameter", func(t *testing.T) {
		toolWithDefault := &ToolboxTool{
			parameters: []ParameterSchema{
				{Name: "city", Type: "string"},
				{Name: "units", Type: "string", Default: "metric"},
			},
			boundParams: map[string]any{},
		}

		input := map[string]any{
			"city":  "New York",
			"units": "imperial", // User overrides default
		}

		payload, err := toolWithDefault.validateAndBuildPayload(input)
		if err != nil {
			t.Fatalf("validateAndBuildPayload failed unexpectedly: %v", err)
		}

		expectedPayload := map[string]any{
			"city":  "New York",
			"units": "imperial", // User input wins
		}

		if !reflect.DeepEqual(payload, expectedPayload) {
			t.Errorf("Payload mismatch.\nExpected: %v\nGot:      %v", expectedPayload, payload)
		}
	})

	t.Run("Missing required parameter with default is valid", func(t *testing.T) {
		toolWithRequiredDefault := &ToolboxTool{
			parameters: []ParameterSchema{
				// Required is true, but it has a default, so it's okay if missing from input
				{Name: "format", Type: "string", Required: true, Default: "json"},
			},
			boundParams: map[string]any{},
		}

		// Input is completely empty
		input := map[string]any{}

		payload, err := toolWithRequiredDefault.validateAndBuildPayload(input)
		if err != nil {
			t.Fatalf("validateAndBuildPayload failed unexpectedly: %v", err)
		}

		expectedPayload := map[string]any{
			"format": "json", // Injected default
		}

		if !reflect.DeepEqual(payload, expectedPayload) {
			t.Errorf("Payload mismatch.\nExpected: %v\nGot:      %v", expectedPayload, payload)
		}
	})
}

type errorReader struct{}

func (er *errorReader) Read(p []byte) (n int, err error) {
	return 0, errors.New("simulated read error")
}

// failingTransport is a custom transport to inject a failing reader
type failingTransport struct{}

func (ft *failingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(&errorReader{}),
	}, nil
}

// JSON-RPC Structures
type jsonRPCRequest struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	ID      any    `json:"id,omitempty"`
	Params  any    `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   any             `json:"error,omitempty"`
}

type mcpToolCallParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

func TestToolboxTool_Invoke(t *testing.T) {
	// A base tool for successful invocations
	createBaseTool := func(httpClient *http.Client, baseURL string) *ToolboxTool {
		tr, _ := mcp.New(baseURL, httpClient, "test-client", "1.0.0")

		return &ToolboxTool{
			name:        "weather",
			description: "Get the weather",
			transport:   tr,
			parameters: []ParameterSchema{
				{Name: "city", Type: "string"},
			},
			boundParams: map[string]any{
				"units": "metric",
			},
			authTokenSources: map[string]oauth2.TokenSource{
				"weather_api": oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "api-token-123"}),
			},
			clientHeaderSources: map[string]oauth2.TokenSource{
				"X-Client-Version": oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "v1.0.0"}),
			},
			requiredAuthzTokens: []string{"weather_api"},
		}
	}

	// MCP Mock Server Factory
	newMockMCPServer := func(handler func(req jsonRPCRequest) (any, error)) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Basic header validation
			if r.Header.Get("Content-Type") != "application/json" {
				http.Error(w, "invalid content type", http.StatusBadRequest)
				return
			}

			// Read body
			body, _ := io.ReadAll(r.Body)
			var req jsonRPCRequest
			_ = json.Unmarshal(body, &req)

			// Handle Handshake
			if req.Method == "initialize" {
				res := map[string]any{
					"protocolVersion": "2025-06-18",
					"capabilities":    map[string]any{"tools": map[string]any{}},
					"serverInfo":      map[string]any{"name": "mock", "version": "1"},
				}
				resp, _ := json.Marshal(res)
				_ = json.NewEncoder(w).Encode(jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: resp})
				return
			}
			if req.Method == "notifications/initialized" {
				w.WriteHeader(http.StatusOK)
				return
			}

			// Invoke custom handler for 'tools/call'
			res, err := handler(req)
			w.Header().Set("Content-Type", "application/json")

			resp := jsonRPCResponse{JSONRPC: "2.0", ID: req.ID}
			if err != nil {
				// MCP error struct
				resp.Error = map[string]any{
					"code":    -32000,
					"message": err.Error(),
				}
			} else {
				resBytes, _ := json.Marshal(res)
				resp.Result = resBytes
			}
			_ = json.NewEncoder(w).Encode(resp)

		}))
	}

	t.Run("Successful invocation", func(t *testing.T) {
		server := newMockMCPServer(func(req jsonRPCRequest) (any, error) {
			var params mcpToolCallParams
			argsBytes, _ := json.Marshal(req.Params)
			_ = json.Unmarshal(argsBytes, &params)

			// Validate payload
			if params.Name != "weather" {
				return nil, fmt.Errorf("unexpected tool name: %s", params.Name)
			}
			city, _ := params.Arguments["city"].(string)
			units, _ := params.Arguments["units"].(string)

			if city != "London" || units != "metric" {
				return nil, fmt.Errorf("incorrect args")
			}

			return map[string]any{
				"content": []map[string]string{
					{"type": "text", "text": "sunny"},
				},
			}, nil
		})
		defer server.Close()

		tool := createBaseTool(server.Client(), server.URL)
		result, err := tool.Invoke(context.Background(), map[string]any{"city": "London"})

		if err != nil {
			t.Fatalf("Invoke failed unexpectedly: %v", err)
		}
		if result != "sunny" {
			t.Errorf("Expected result 'sunny', got '%v'", result)
		}
	})

	t.Run("Applies correct _token suffix to auth headers but not client headers", func(t *testing.T) {
		checkHeaders := func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Custom-Header") != "client-val" {
				t.Errorf("Expected client header 'X-Custom-Header' to be 'client-val', got %q", r.Header.Get("X-Custom-Header"))
			}

			// Assert auth token header is present with suffix
			if r.Header.Get("my_auth_token") != "auth-val" {
				t.Errorf("Expected auth header 'my_auth_token' to be 'auth-val', got %q", r.Header.Get("my_auth_token"))
			}

			// Assert auth token header is NOT present without suffix
			if r.Header.Get("my_auth") != "" {
				t.Errorf("Auth header 'my_auth' should not exist, but it does")
			}
		}

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			checkHeaders(w, r)
			// Respond to handshake/call minimally
			body, _ := io.ReadAll(r.Body)
			var req jsonRPCRequest
			_ = json.Unmarshal(body, &req)

			if req.Method == "initialize" {
				res, _ := json.Marshal(map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{"tools": map[string]any{}}, "serverInfo": map[string]any{"name": "mock", "version": "1"}})
				_ = json.NewEncoder(w).Encode(jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: res})
				return
			}
			if req.Method == "notifications/initialized" {
				w.WriteHeader(http.StatusOK)
				return
			}
			// tools/call
			res, _ := json.Marshal(map[string]any{"content": []map[string]string{{"type": "text", "text": "ok"}}})
			_ = json.NewEncoder(w).Encode(jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: res})

		}))
		defer server.Close()

		tool := createBaseTool(server.Client(), server.URL)
		// Add the specific headers for this test
		tool.clientHeaderSources["X-Custom-Header"] = oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "client-val"})
		tool.authTokenSources["my_auth"] = oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "auth-val"})

		_, err := tool.Invoke(context.Background(), map[string]any{"city": "London"})
		if err != nil {
			t.Fatalf("Invoke failed unexpectedly: %v", err)
		}
	})

	t.Run("Auth token headers overwrite client headers with the same final name", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("special_api_token") != "auth_value_should_win" {
				t.Errorf("Expected header 'special_api_token' to be overwritten by auth token source, but it was not. Got: %q", r.Header.Get("special_api_token"))
			}
			// Respond OK
			body, _ := io.ReadAll(r.Body)
			var req jsonRPCRequest
			_ = json.Unmarshal(body, &req)
			if req.Method == "initialize" {
				res, _ := json.Marshal(map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{"tools": map[string]any{}}, "serverInfo": map[string]any{"name": "mock", "version": "1"}})
				_ = json.NewEncoder(w).Encode(jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: res})
				return
			}
			if req.Method == "notifications/initialized" {
				w.WriteHeader(http.StatusOK)
				return
			}
			res, _ := json.Marshal(map[string]any{"content": []map[string]string{{"type": "text", "text": "ok"}}})
			_ = json.NewEncoder(w).Encode(jsonRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: res})
		}))

		defer server.Close()

		tool := createBaseTool(server.Client(), server.URL)
		tool.clientHeaderSources["special_api_token"] = oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "client_value_should_lose"})
		tool.authTokenSources["special_api"] = oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "auth_value_should_win"})

		_, err := tool.Invoke(context.Background(), map[string]any{"city": "London"})
		if err != nil {
			t.Fatalf("Invoke failed unexpectedly: %v", err)
		}
	})

	t.Run("Negative Test - Fails when required auth is missing", func(t *testing.T) {
		tool := createBaseTool(http.DefaultClient, "")
		tool.requiredAuthzTokens = []string{"required_service"} // This service is not in authTokenSources

		_, err := tool.Invoke(context.Background(), nil)

		if err == nil {
			t.Fatal("Expected an error for missing auth service, but got nil")
		}
		if !strings.Contains(err.Error(), "permission error: auth service 'required_service' is required") {
			t.Errorf("Incorrect error message for missing auth. Got: %v", err)
		}
	})

	t.Run("Negative Test - Fails when payload validation fails", func(t *testing.T) {
		tool := createBaseTool(http.DefaultClient, "")

		// Pass an extra parameter, which should be rejected
		_, err := tool.Invoke(context.Background(), map[string]any{"extra": "param"})

		if err == nil {
			t.Fatal("Expected an error from payload validation, but got nil")
		}
		if !strings.Contains(err.Error(), "unexpected parameter 'extra' provided") {
			t.Errorf("Incorrect error message for payload validation. Got: %v", err)
		}
	})

	t.Run("Negative Test - Fails when server returns an error status", func(t *testing.T) {
		server := newMockMCPServer(func(req jsonRPCRequest) (any, error) {
			return nil, errors.New("invalid city format")
		})
		defer server.Close()

		tool := createBaseTool(server.Client(), server.URL)
		_, err := tool.Invoke(context.Background(), map[string]any{"city": "London"})

		if err == nil {
			t.Fatal("Expected an error from a non-200 server response, but got nil")
		}
		// Updated error message expectation for MCP transport
		if !strings.Contains(err.Error(), "invalid city format") {
			t.Errorf("Incorrect error message for server error. Got: %v", err)
		}
	})

	t.Run("Success Path - Handles non-json successful response", func(t *testing.T) {
		server := newMockMCPServer(func(req jsonRPCRequest) (any, error) {
			return map[string]any{
				"content": []map[string]string{
					{"type": "text", "text": "Plain text success message"},
				},
			}, nil
		})
		defer server.Close()

		tool := createBaseTool(server.Client(), server.URL)
		result, err := tool.Invoke(context.Background(), map[string]any{"city": "London"})

		if err != nil {
			t.Fatalf("Invoke failed unexpectedly for plain text response: %v", err)
		}
		if result != "Plain text success message" {
			t.Errorf("Expected plain text result, got '%v'", result)
		}
	})

	t.Run("Negative Test - Fails when required AuthN (param-level) is missing", func(t *testing.T) {
		tool := createBaseTool(http.DefaultClient, "")
		// This tool requires a 'google' token for one of its parameters.
		tool.requiredAuthnParams = map[string][]string{
			"user_location": {"google"},
		}
		// The base tool does not provide the 'google' token source.

		_, err := tool.Invoke(context.Background(), map[string]any{"city": "London"})

		if err == nil {
			t.Fatal("Expected an error for missing AuthN service, but got nil")
		}
		if !strings.Contains(err.Error(), "permission error: auth service 'google' is required") {
			t.Errorf("Incorrect error message for missing param-level auth. Got: %v", err)
		}
	})

	t.Run("Negative Test - Fails when required AuthZ (tool-level) is missing", func(t *testing.T) {
		tool := createBaseTool(http.DefaultClient, "")
		tool.requiredAuthzTokens = []string{"required_service"} // This service is not in authTokenSources

		_, err := tool.Invoke(context.Background(), nil)

		if err == nil {
			t.Fatal("Expected an error for missing auth service, but got nil")
		}
		if !strings.Contains(err.Error(), "permission error: auth service 'required_service' is required") {
			t.Errorf("Incorrect error message for missing tool-level auth. Got: %v", err)
		}
	})

	t.Run("Success Path - One of several alternative auth services added with ToolFrom", func(t *testing.T) {
		server := newMockMCPServer(func(req jsonRPCRequest) (any, error) {
			return map[string]any{
				"content": []map[string]string{{"type": "text", "text": "ok"}},
			}, nil
		})
		defer server.Close()

		tool := createBaseTool(server.Client(), server.URL)
		tool.requiredAuthnParams = map[string][]string{"user_location": {"google", "okta"}}
		tool.requiredAuthzTokens = []string{"google", "okta"}

		authedTool, err := tool.ToolFrom(WithAuthTokenString("google", "google-token"))
		if err != nil {
			t.Fatalf("ToolFrom failed unexpectedly: %v", err)
		}
		if _, err := authedTool.Invoke(context.Background(), map[string]any{"city": "London"}); err != nil {
			t.Errorf("Invoke failed although one of the alternative auth services was provided: %v", err)
		}

		_, err = tool.Invoke(context.Background(), map[string]any{"city": "London"})
		if err == nil || !strings.Contains(err.Error(), "permission error: auth service 'google' or 'okta' is required") {
			t.Errorf("Incorrect error when no alternative auth service is provided. Got: %v", err)
		}
	})

	t.Run("Negative Test - Fails when server returns an error status with non-JSON body", func(t *testing.T) {
		// MCP server returns 500
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("Internal Server Error"))
		}))
		defer server.Close()

		tool := createBaseTool(server.Client(), server.URL)
		_, err := tool.Invoke(context.Background(), map[string]any{"city": "London"})

		if err == nil {
			t.Fatal("Expected an error from a non-200 server response, but got nil")
		}
		if !strings.Contains(err.Error(), "API request failed with status 500") {
			t.Errorf("Incorrect error message for non-JSON server error. Got: %v", err)
		}
	})

	t.Run("Negative Test - Fails when API call itself fails", func(t *testing.T) {
		// Create a server and immediately close it to simulate a network error
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		server.Close()

		tool := createBaseTool(server.Client(), server.URL)
		_, err := tool.Invoke(context.Background(), map[string]any{"city": "London"})

		if err == nil {
			t.Fatal("Expected an error from a failed API call, but got nil")
		}
		if !strings.Contains(err.Error(), "http request failed") {
			t.Errorf("Incorrect error message for failed API call. Got: %v", err)
		}
	})

	t.Run("Negative Test - Fails when reading response body fails", func(t *testing.T) {
		// The mock server for this test case is intentionally minimal,
		// as the failure is injected via the custom http.Client.
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK) // Needed to pass status check in doRPC
		}))
		defer server.Close()

		failingClient := &http.Client{Transport: &failingTransport{}}
		tool := createBaseTool(failingClient, server.URL)

		_, err := tool.Invoke(context.Background(), map[string]any{"city": "London"})
		if err == nil {
			t.Fatal("Expected an error from a failing response body read, but got nil")
		}
		if !strings.Contains(err.Error(), "read body failed") {
			t.Errorf("Incorrect error message for failed body read. Got: %v", err)
		}
	})

}
func TestToolboxTool_Invoke_HttpsWarning(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(nil)
	mockTokenSource := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "secret-token"})

	tests := []struct {
		name          string
		baseURL       string
		expectWarning bool
	}{
		{
			name:          "Warning triggered for HTTP",
			baseURL:       "http://api.example.com",
			expectWarning: true,
		},
		{
			name:          "No warning for HTTPS",
			baseURL:       "https://api.example.com",
			expectWarning: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			tr, _ := mcp.New(tt.baseURL, http.DefaultClient, "test-client", "1.0.0")

			tool := &ToolboxTool{
				name:      "test-tool",
				transport: tr,
				authTokenSources: map[string]oauth2.TokenSource{
					"service_a": mockTokenSource,
				},
				boundParams: make(map[string]any),
			}

			_, _ = tool.Invoke(context.Background(), nil)

			logOutput := buf.String()
			hasWarning := strings.Contains(logOutput, "WARNING: This connection is using HTTP. To prevent credential exposure, please ensure all communication is sent over HTTPS.")

			if tt.expectWarning && !hasWarning {
				t.Errorf("Expected warning for URL %s, but none was logged", tt.baseURL)
			}
			if !tt.expectWarning && hasWarning {
				t.Errorf("Did not expect warning for URL %s, but one was logged: %s", tt.baseURL, logOutput)
			}
		})
	}
}

// TestInputSchema tests the JSON output of the InputSchema method.
func TestInputSchema(t *testing.T) {
	testCases := []struct {
		name         string
		tool         *ToolboxTool
		expectedJSON string
	}{
		{
			name: "Tool with simple and required parameters",
			tool: &ToolboxTool{
				parameters: []ParameterSchema{
					{Name: "location", Type: "string", Description: "City and state", Required: true},
					{Name: "days", Type: "integer", Description: "Number of days", Required: false},
				},
			},
			expectedJSON: `{
                "type": "object",
                "properties": {
                    "location": {
                        "type": "string",
                        "description": "City and state"
                    },
                    "days": {
                        "type": "integer",
                        "description": "Number of days"
                    }
                },
                "required": ["location"]
            }`,
		},
		{
			name: "Tool with valid flat array",
			tool: &ToolboxTool{
				parameters: []ParameterSchema{
					{
						Name:     "tags",
						Type:     "array",
						Items:    &ParameterSchema{Type: "string"},
						Required: true,
					},
				},
			},
			expectedJSON: `{
                "type": "object",
                "properties": {
                    "tags": {
                        "type": "array",
                        "items": {
                            "type": "string"
                        }
                    }
                },
                "required": ["tags"]
            }`,
		},
		{
			name: "Tool with additionalProperties as boolean",
			tool: &ToolboxTool{
				parameters: []ParameterSchema{
					{
						Name:                 "metadata",
						Type:                 "object",
						AdditionalProperties: true,
						Required:             true,
					},
				},
			},
			expectedJSON: `{
                "type": "object",
                "properties": {
                    "metadata": {
                        "type": "object",
                        "additionalProperties": true
                    }
                },
								"required": ["metadata"]
            }`,
		},
		{
			name: "Tool with valid flat map",
			tool: &ToolboxTool{
				parameters: []ParameterSchema{
					{
						Name:                 "config",
						Type:                 "object",
						AdditionalProperties: &ParameterSchema{Type: "string"},
						Required:             false,
					},
				},
			},
			expectedJSON: `{
                "type": "object",
                "properties": {
                    "config": {
                        "type": "object",
                        "additionalProperties": {
                            "type": "string"
                        }
                    }
                }
            }`,
		},
		{
			name: "Tool with a nested array parameter",
			tool: &ToolboxTool{
				parameters: []ParameterSchema{
					{
						Name:        "matrix",
						Type:        "array",
						Description: "A 2D array of strings",
						Required:    true,
						Items: &ParameterSchema{
							Type: "array",
							Items: &ParameterSchema{
								Type: "string",
							},
						},
					},
				},
			},
			expectedJSON: `{
                "type": "object",
                "properties": {
                    "matrix": {
                        "type": "array",
                        "description": "A 2D array of strings",
                        "items": {
                            "type": "array",
                            "items": {
                                "type": "string"
                            }
                        }
                    }
                },
                "required": ["matrix"]
            }`,
		},
		{
			name: "Tool with valid flat array",
			tool: &ToolboxTool{
				parameters: []ParameterSchema{
					{
						Name:     "tags",
						Type:     "array",
						Items:    &ParameterSchema{Type: "string"},
						Required: true,
					},
				},
			},
			expectedJSON: `{
                "type": "object",
                "properties": {
                    "tags": {
                        "type": "array",
                        "items": {
                            "type": "string"
                        }
                    }
                },
                "required": ["tags"]
            }`,
		},
		{
			name: "Tool with additionalProperties as boolean",
			tool: &ToolboxTool{
				parameters: []ParameterSchema{
					{
						Name:                 "metadata",
						Type:                 "object",
						AdditionalProperties: true,
						Required:             true,
					},
				},
			},
			expectedJSON: `{
                "type": "object",
                "properties": {
                    "metadata": {
                        "type": "object",
                        "additionalProperties": true
                    }
                },
								"required": ["metadata"]
            }`,
		},
		{
			name: "Tool with valid flat map",
			tool: &ToolboxTool{
				parameters: []ParameterSchema{
					{
						Name:                 "config",
						Type:                 "object",
						AdditionalProperties: &ParameterSchema{Type: "string"},
						Required:             false,
					},
				},
			},
			expectedJSON: `{
                "type": "object",
                "properties": {
                    "config": {
                        "type": "object",
                        "additionalProperties": {
                            "type": "string"
                        }
                    }
                }
            }`,
		},
		{
			name: "Tool with no required parameters",
			tool: &ToolboxTool{
				parameters: []ParameterSchema{
					{Name: "query", Type: "string", Description: "A search query", Required: false},
				},
			},
			expectedJSON: `{
                "type": "object",
                "properties": {
                    "query": {
                        "type": "string",
                        "description": "A search query"
                    }
                }
            }`,
		},
		{
			name: "Tool with no parameters",
			tool: &ToolboxTool{
				parameters: []ParameterSchema{},
			},
			expectedJSON: `{
                "type": "object",
                "properties": {}
            }`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Get the actual JSON from the method
			actualBytes, err := tc.tool.InputSchema()
			if err != nil {
				t.Fatalf("InputSchema() returned an unexpected error: %v", err)
			}

			// Unmarshal both actual and expected into maps for a robust comparison
			var actualMap, expectedMap map[string]interface{}

			if err := json.Unmarshal(actualBytes, &actualMap); err != nil {
				t.Fatalf("Failed to unmarshal actual JSON: %v", err)
			}
			if err := json.Unmarshal([]byte(tc.expectedJSON), &expectedMap); err != nil {
				t.Fatalf("Failed to unmarshal expected JSON: %v", err)
			}

			// Compare the resulting maps
			if !reflect.DeepEqual(actualMap, expectedMap) {
				t.Errorf("Mismatched JSON output.\nGot:\n%s\n\nWant:\n%s", string(actualBytes), tc.expectedJSON)
			}
		})
	}
}

type recordingTransport struct {
	baseURL         string
	capturedPayload map[string]any
	capturedSecure  map[string]any
	capturedHeaders map[string]string
}

func (r *recordingTransport) BaseURL() string { return r.baseURL }
func (r *recordingTransport) GetTool(ctx context.Context, name string, h map[string]string) (*transport.ManifestSchema, error) {
	return nil, nil
}
func (r *recordingTransport) ListTools(ctx context.Context, set string, h map[string]string) (*transport.ManifestSchema, error) {
	return nil, nil
}
func (r *recordingTransport) InvokeTool(ctx context.Context, name string, p map[string]any, sp map[string]any, h map[string]string) (any, error) {
	r.capturedPayload = p
	r.capturedSecure = sp
	r.capturedHeaders = h
	return "ok", nil
}

func TestToolboxTool_SecureParams_GettersAndInputSchema(t *testing.T) {
	tool := &ToolboxTool{
		name:        "secure-tool",
		description: "A tool with secure parameters",
		parameters: []ParameterSchema{
			{Name: "public_arg", Type: "string", Required: true},
		},
		secureParameters: []ParameterSchema{
			{Name: "api_key", Type: "string", Required: true, Description: "Secret API Key"},
			{Name: "opt_sec", Type: "string", Required: false, Description: "Optional Secret"},
		},
		transport: &dummyTransport{baseURL: "http://example.com"},
	}

	t.Run("SecureParameters returns safe copy of unbound secure params", func(t *testing.T) {
		secParams := tool.SecureParameters()
		if len(secParams) != 2 {
			t.Fatalf("expected 2 secure parameters, got %d", len(secParams))
		}
		if secParams[0].Name != "api_key" || secParams[1].Name != "opt_sec" {
			t.Errorf("unexpected secure parameter names: %+v", secParams)
		}
		secParams[0].Name = "MUTATED"
		if tool.secureParameters[0].Name == "MUTATED" {
			t.Fatalf("SecureParameters did not return a safe copy")
		}
	})

	t.Run("SecureParameters handles nil or empty secure parameters", func(t *testing.T) {
		nilTool := &ToolboxTool{
			transport: &dummyTransport{baseURL: "http://example.com"},
		}
		nilParams := nilTool.SecureParameters()
		if nilParams == nil {
			t.Fatalf("SecureParameters() should return a non-nil, empty slice for a tool with nil secure parameters, but got nil")
		}
		if len(nilParams) != 0 {
			t.Fatalf("expected 0 secure parameters, got %d", len(nilParams))
		}
	})

	t.Run("InputSchema strictly excludes secure parameters", func(t *testing.T) {
		schemaBytes, err := tool.InputSchema()
		if err != nil {
			t.Fatalf("InputSchema error: %v", err)
		}
		var schemaMap map[string]any
		if err := json.Unmarshal(schemaBytes, &schemaMap); err != nil {
			t.Fatalf("Unmarshal error: %v", err)
		}
		props, ok := schemaMap["properties"].(map[string]any)
		if !ok {
			t.Fatalf("missing properties in schema")
		}
		if _, exists := props["public_arg"]; !exists {
			t.Errorf("expected public_arg in InputSchema properties")
		}
		if _, exists := props["api_key"]; exists {
			t.Errorf("CRITICAL: secure parameter 'api_key' leaked in InputSchema properties")
		}
		if _, exists := props["opt_sec"]; exists {
			t.Errorf("CRITICAL: secure parameter 'opt_sec' leaked in InputSchema properties")
		}
	})
}

func TestToolboxTool_BindSecureParam_And_Validation(t *testing.T) {
	baseTool := &ToolboxTool{
		name: "my-secure-tool",
		parameters: []ParameterSchema{
			{Name: "query", Type: "string", Required: true},
		},
		secureParameters: []ParameterSchema{
			{Name: "token", Type: "string", Required: true},
			{Name: "opt_token", Type: "string", Required: false},
		},
		transport: &dummyTransport{baseURL: "http://example.com"},
	}

	t.Run("BindSecureParam binds static and dynamic values", func(t *testing.T) {
		boundTool, err := baseTool.ToolFrom(WithBindSecureParamString("token", "secret-xyz"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(boundTool.SecureParameters()) != 1 {
			t.Fatalf("expected 1 remaining unbound secure param, got %d", len(boundTool.SecureParameters()))
		}
		if boundTool.boundSecureParams["token"] != "secret-xyz" {
			t.Fatalf("expected bound secure param 'token' to be 'secret-xyz'")
		}

		// Dynamic func binding
		dynamicTool, err := baseTool.ToolFrom(WithBindSecureParamStringFunc("token", func() (string, error) {
			return "dynamic-token", nil
		}))
		if err != nil {
			t.Fatalf("unexpected error binding func: %v", err)
		}
		if dynamicTool.boundSecureParams["token"] == nil {
			t.Fatalf("expected bound secure param function")
		}
	})

	t.Run("Mutual exclusivity: WithBindParamString on secure param fails", func(t *testing.T) {
		_, err := baseTool.ToolFrom(WithBindParamString("token", "val"))
		if err == nil {
			t.Fatalf("expected error binding secure param via WithBindParamString, got nil")
		}
		if !strings.Contains(err.Error(), "is a secure parameter; use WithBindSecureParam* instead") {
			t.Errorf("unexpected error message: %v", err)
		}
	})

	t.Run("Mutual exclusivity: WithBindSecureParamString on regular param fails", func(t *testing.T) {
		_, err := baseTool.ToolFrom(WithBindSecureParamString("query", "val"))
		if err == nil {
			t.Fatalf("expected error binding regular param via WithBindSecureParamString, got nil")
		}
		if !strings.Contains(err.Error(), "is a regular parameter; use WithBindParam* instead") {
			t.Errorf("unexpected error message: %v", err)
		}
	})

	t.Run("WithBindSecureParamString on unknown parameter fails", func(t *testing.T) {
		_, err := baseTool.ToolFrom(WithBindSecureParamString("unknown", "val"))
		if err == nil {
			t.Fatalf("expected error on unknown parameter, got nil")
		}
		if !strings.Contains(err.Error(), "no secure parameter named \"unknown\" on the tool") {
			t.Errorf("unexpected error message: %v", err)
		}
	})

	t.Run("Re-binding an already bound secure parameter fails", func(t *testing.T) {
		boundTool, err := baseTool.ToolFrom(WithBindSecureParamString("token", "val1"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		_, err = boundTool.ToolFrom(WithBindSecureParamString("token", "val2"))
		if err == nil {
			t.Fatalf("expected error re-binding already bound secure param, got nil")
		}
		if !strings.Contains(err.Error(), "cannot override existing bound secure parameter") {
			t.Errorf("unexpected error message: %v", err)
		}
	})

	t.Run("ToolFrom with nil option returns error", func(t *testing.T) {
		_, err := baseTool.ToolFrom(nil)
		if err == nil {
			t.Fatalf("expected error on nil ToolOption, got nil")
		}
		if !strings.Contains(err.Error(), "received a nil ToolOption in options list") {
			t.Errorf("unexpected error message: %v", err)
		}
	})
}

func TestToolboxTool_Invoke_FastFail_And_PromptInjectionDefense(t *testing.T) {
	recTr := &recordingTransport{baseURL: "http://example.com"}
	tool := &ToolboxTool{
		name: "payment-tool",
		parameters: []ParameterSchema{
			{Name: "amount", Type: "integer", Required: true},
		},
		secureParameters: []ParameterSchema{
			{Name: "api_key", Type: "string", Required: true},
		},
		transport: recTr,
	}

	t.Run("Fast-fail on missing required secure parameter before transport", func(t *testing.T) {
		_, err := tool.Invoke(context.Background(), map[string]any{"amount": 100})
		if err == nil {
			t.Fatalf("expected fast-fail error on missing required secure parameter, got nil")
		}
		if !strings.Contains(err.Error(), "missing required secure parameter(s) [api_key] for tool \"payment-tool\"") {
			t.Errorf("unexpected error message: %v", err)
		}
		if recTr.capturedPayload != nil || recTr.capturedSecure != nil {
			t.Errorf("transport was invoked despite fast-fail condition!")
		}
	})

	t.Run("Prompt-injection defense: Passing secure parameter in input is rejected", func(t *testing.T) {
		boundTool, err := tool.ToolFrom(WithBindSecureParamString("api_key", "secret-key"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// User/LLM tries to inject api_key in invocation input
		_, err = boundTool.Invoke(context.Background(), map[string]any{
			"amount":  100,
			"api_key": "attacker-injected-key",
		})
		if err == nil {
			t.Fatalf("expected prompt injection to be rejected, got nil")
		}
		if !strings.Contains(err.Error(), "unexpected parameter 'api_key' provided") {
			t.Errorf("unexpected error message: %v", err)
		}
	})

	t.Run("Successful invocation sends separate payload and securePayload", func(t *testing.T) {
		recTr.capturedPayload = nil
		recTr.capturedSecure = nil

		boundTool, err := tool.ToolFrom(WithBindSecureParamStringFunc("api_key", func() (string, error) {
			return "dynamic-vault-token", nil
		}))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		res, err := boundTool.Invoke(context.Background(), map[string]any{"amount": 100})
		if err != nil {
			t.Fatalf("unexpected invoke error: %v", err)
		}
		if res != "ok" {
			t.Errorf("unexpected result: %v", res)
		}

		if recTr.capturedPayload["amount"] != 100 {
			t.Errorf("expected payload amount=100, got: %v", recTr.capturedPayload["amount"])
		}
		if recTr.capturedSecure["api_key"] != "dynamic-vault-token" {
			t.Errorf("expected securePayload api_key='dynamic-vault-token', got: %v", recTr.capturedSecure["api_key"])
		}
	})

	t.Run("Unbound secure parameter with default is injected into securePayload", func(t *testing.T) {
		recTr.capturedPayload = nil
		recTr.capturedSecure = nil

		toolWithDefault := &ToolboxTool{
			name: "default-secure-tool",
			parameters: []ParameterSchema{
				{Name: "data", Type: "string", Required: true},
			},
			secureParameters: []ParameterSchema{
				{Name: "region", Type: "string", Required: true, Default: "us-central1"},
			},
			transport: recTr,
		}

		res, err := toolWithDefault.Invoke(context.Background(), map[string]any{"data": "hello"})
		if err != nil {
			t.Fatalf("unexpected invoke error: %v", err)
		}
		if res != "ok" {
			t.Errorf("unexpected result: %v", res)
		}
		if recTr.capturedSecure == nil || recTr.capturedSecure["region"] != "us-central1" {
			t.Errorf("expected securePayload region='us-central1', got: %v", recTr.capturedSecure)
		}
	})

	t.Run("Binding auth token to tool with nil authTokenSources succeeds without panic", func(t *testing.T) {
		toolWithoutAuth := &ToolboxTool{
			name: "unauth-tool",
			parameters: []ParameterSchema{
				{Name: "query", Type: "string"},
			},
		}
		boundTool, err := toolWithoutAuth.ToolFrom(WithAuthTokenString("service_x", "tok123"))
		if err != nil {
			t.Fatalf("unexpected error binding auth token to tool with nil authTokenSources: %v", err)
		}
		if boundTool.authTokenSources["service_x"] == nil {
			t.Fatalf("expected auth token source for service_x to be bound")
		}
	})

	t.Run("Binding all secure parameters leaves non-nil empty slice", func(t *testing.T) {
		baseSecure := &ToolboxTool{
			name: "base-sec",
			secureParameters: []ParameterSchema{
				{Name: "sec1", Type: "string", Required: true},
			},
		}
		boundAll, err := baseSecure.ToolFrom(WithBindSecureParamString("sec1", "val1"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if boundAll.SecureParameters() == nil || len(boundAll.SecureParameters()) != 0 {
			t.Errorf("expected non-nil empty slice for SecureParameters, got %v", boundAll.SecureParameters())
		}
	})
}

func TestToolboxTool_ResolveAndBuildSecurePayload(t *testing.T) {
	testCases := []struct {
		name        string
		tool        *ToolboxTool
		expected    map[string]any
		wantErr     bool
		errContains string
	}{
		{
			name: "returns nil when no secure parameters exist",
			tool: &ToolboxTool{
				name: "plain-tool",
			},
			expected: nil,
		},
		{
			name: "resolves static, dynamic, and default secure parameters",
			tool: &ToolboxTool{
				name: "sec-tool",
				secureParameters: []ParameterSchema{
					{Name: "token", Type: "string", Required: true},
					{Name: "account", Type: "string", Required: true},
					{Name: "region", Type: "string", Default: "us-east-1"},
				},
				boundSecureParams: map[string]any{
					"token": "static-token",
					"account": func() (string, error) {
						return "acc-12345", nil
					},
				},
				boundSecureParamSchemas: map[string]ParameterSchema{
					"token":   {Name: "token", Type: "string"},
					"account": {Name: "account", Type: "string"},
				},
			},
			expected: map[string]any{
				"token":   "static-token",
				"account": "acc-12345",
				"region":  "us-east-1",
			},
		},
		{
			name: "fails when dynamic secure parameter function returns an error",
			tool: &ToolboxTool{
				name: "failing-sec-tool",
				secureParameters: []ParameterSchema{
					{Name: "token", Type: "string"},
				},
				boundSecureParams: map[string]any{
					"token": func() (string, error) {
						return "", errors.New("vault connection timed out")
					},
				},
			},
			wantErr:     true,
			errContains: "failed to resolve bound secure parameter function for 'token'",
		},
		{
			name: "fails when resolved value fails schema validation",
			tool: &ToolboxTool{
				name: "type-mismatch-tool",
				secureParameters: []ParameterSchema{
					{Name: "port", Type: "integer"},
				},
				boundSecureParams: map[string]any{
					"port": "not-an-integer",
				},
				boundSecureParamSchemas: map[string]ParameterSchema{
					"port": {Name: "port", Type: "integer"},
				},
			},
			wantErr:     true,
			errContains: "resolved bound secure parameter 'port' failed validation",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			payload, err := tc.tool.resolveAndBuildSecurePayload()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tc.errContains)
				}
				if !strings.Contains(err.Error(), tc.errContains) {
					t.Errorf("expected error containing %q, got %q", tc.errContains, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(payload, tc.expected) {
				t.Errorf("payload mismatch:\nExpected: %v\nGot:      %v", tc.expected, payload)
			}
		})
	}
}

