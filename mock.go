package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math/rand"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Route struct {
	Pattern   *regexp.Regexp
	Path      string
	Method    string
	Operation *Operation
}

type MockServer struct {
	specFile string
	api      *OpenAPI
	routes   []Route
}

type DataGenerator struct {
	api       *OpenAPI
	basePath  string
	rand      *rand.Rand
}

func NewMockServer(specFile string) *MockServer {
	return &MockServer{
		specFile: specFile,
	}
}

func NewDataGenerator(api *OpenAPI) *DataGenerator {
	return &DataGenerator{
		api:      api,
		basePath: api.BasePath,
		rand:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (ms *MockServer) Start(port int) error {
	api, err := LoadOpenAPI(ms.specFile)
	if err != nil {
		return fmt.Errorf("failed to load OpenAPI spec: %v", err)
	}
	ms.api = api
	
	ms.registerRoutes()
	
	fmt.Printf("Mock server starting on port %d...\n", port)
	for _, route := range ms.routes {
		fmt.Printf("  Registered: %s %s\n", route.Method, route.Path)
	}
	
	return http.ListenAndServe(fmt.Sprintf(":%d", port), ms)
}

func (ms *MockServer) registerRoutes() {
	for path, pathItem := range ms.api.Paths {
		pattern := pathToRegex(path)
		if pathItem.Get != nil {
			ms.routes = append(ms.routes, Route{
				Pattern:   pattern,
				Path:      path,
				Method:    "GET",
				Operation: pathItem.Get,
			})
		}
		if pathItem.Post != nil {
			ms.routes = append(ms.routes, Route{
				Pattern:   pattern,
				Path:      path,
				Method:    "POST",
				Operation: pathItem.Post,
			})
		}
		if pathItem.Put != nil {
			ms.routes = append(ms.routes, Route{
				Pattern:   pattern,
				Path:      path,
				Method:    "PUT",
				Operation: pathItem.Put,
			})
		}
		if pathItem.Patch != nil {
			ms.routes = append(ms.routes, Route{
				Pattern:   pattern,
				Path:      path,
				Method:    "PATCH",
				Operation: pathItem.Patch,
			})
		}
		if pathItem.Delete != nil {
			ms.routes = append(ms.routes, Route{
				Pattern:   pattern,
				Path:      path,
				Method:    "DELETE",
				Operation: pathItem.Delete,
			})
		}
	}
}

func pathToRegex(path string) *regexp.Regexp {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			parts[i] = "([^/]+)"
		}
	}
	regexStr := "^" + strings.Join(parts, "/") + "$"
	return regexp.MustCompile(regexStr)
}

func (ms *MockServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	generator := NewDataGenerator(ms.api)
	
	for _, route := range ms.routes {
		if r.Method != route.Method {
			continue
		}
		if matches := route.Pattern.FindStringSubmatch(r.URL.Path); matches != nil {
			params := extractPathParams(route.Path, matches)
			ms.handleRequest(w, r, route.Operation, generator, params)
			return
		}
	}
	http.Error(w, "Not found", http.StatusNotFound)
}

func extractPathParams(path string, matches []string) map[string]string {
	params := make(map[string]string)
	parts := strings.Split(path, "/")
	paramIndex := 1
	for _, part := range parts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			paramName := part[1 : len(part)-1]
			if paramIndex < len(matches) {
				params[paramName] = matches[paramIndex]
				paramIndex++
			}
		}
	}
	return params
}

func (ms *MockServer) handleRequest(w http.ResponseWriter, r *http.Request, op *Operation, generator *DataGenerator, params map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	
	for statusCode, response := range op.Responses {
		if statusCode == "200" || statusCode == "201" {
			if len(response.Content) > 0 {
				for _, mediaType := range response.Content {
					data := generator.GenerateData(&mediaType.Schema)
					json.NewEncoder(w).Encode(data)
					return
				}
			}
		}
	}
	
	for _, response := range op.Responses {
		if len(response.Content) > 0 {
			for _, mediaType := range response.Content {
				data := generator.GenerateData(&mediaType.Schema)
				json.NewEncoder(w).Encode(data)
				return
			}
		}
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{"message": "success", "params": params})
}

func (dg *DataGenerator) GenerateData(schema *SchemaRef) interface{} {
	if schema.Example != nil {
		return schema.Example
	}
	
	if schema.Ref != "" {
		return dg.resolveRef(schema.Ref)
	}
	
	switch schema.Type {
	case "string":
		return dg.generateString(schema.Format)
	case "integer":
		return dg.generateInteger(schema.Format)
	case "number":
		return dg.generateNumber(schema.Format)
	case "boolean":
		return dg.rand.Intn(2) == 0
	case "array":
		return dg.generateArray(schema.Items)
	case "object":
		return dg.generateObject(schema.Properties)
	default:
		if schema.Properties != nil {
			return dg.generateObject(schema.Properties)
		}
		if schema.Items != nil {
			return dg.generateArray(schema.Items)
		}
		return nil
	}
}

func (dg *DataGenerator) resolveRef(ref string) interface{} {
	if strings.HasPrefix(ref, "./") || strings.HasPrefix(ref, "../") {
		return dg.resolveExternalRef(ref)
	}
	
	parts := strings.Split(ref, "/")
	if len(parts) == 4 && parts[0] == "#" && parts[1] == "components" && parts[2] == "schemas" {
		schemaName := parts[3]
		if schema, ok := dg.api.Components.Schemas[schemaName]; ok {
			return dg.GenerateData(&schema)
		}
	}
	return map[string]interface{}{"$ref": ref}
}

func (dg *DataGenerator) resolveExternalRef(ref string) interface{} {
	hashIndex := strings.Index(ref, "#")
	var filePath, jsonPath string
	if hashIndex == -1 {
		filePath = ref
		jsonPath = ""
	} else {
		filePath = ref[:hashIndex]
		jsonPath = ref[hashIndex+1:]
	}
	
	absFilePath := filepath.Join(dg.basePath, filePath)
	data, err := ioutil.ReadFile(absFilePath)
	if err != nil {
		return map[string]interface{}{"error": fmt.Sprintf("failed to read external file: %v", err)}
	}
	
	var externalData map[string]interface{}
	err = json.Unmarshal(data, &externalData)
	if err != nil {
		return map[string]interface{}{"error": fmt.Sprintf("failed to parse external file: %v", err)}
	}
	
	if jsonPath == "" {
		return externalData
	}
	
	schema, err := dg.extractSchemaByPath(externalData, jsonPath)
	if err != nil {
		return map[string]interface{}{"error": fmt.Sprintf("failed to extract schema: %v", err)}
	}
	
	schemaRef := dg.mapToSchemaRef(schema)
	return dg.GenerateData(&schemaRef)
}

func (dg *DataGenerator) extractSchemaByPath(data map[string]interface{}, path string) (map[string]interface{}, error) {
	parts := strings.Split(path, "/")
	current := data
	for _, part := range parts {
		if part == "" {
			continue
		}
		if next, ok := current[part]; ok {
			if nextMap, ok := next.(map[string]interface{}); ok {
				current = nextMap
			} else {
				return nil, fmt.Errorf("path not found: %s", part)
			}
		} else {
			return nil, fmt.Errorf("path not found: %s", part)
		}
	}
	return current, nil
}

func (dg *DataGenerator) mapToSchemaRef(data map[string]interface{}) SchemaRef {
	schema := SchemaRef{}
	if ref, ok := data["$ref"].(string); ok {
		schema.Ref = ref
	}
	if typ, ok := data["type"].(string); ok {
		schema.Type = typ
	}
	if format, ok := data["format"].(string); ok {
		schema.Format = format
	}
	schema.Example = data["example"]
	
	if items, ok := data["items"].(map[string]interface{}); ok {
		itemSchema := dg.mapToSchemaRef(items)
		schema.Items = &itemSchema
	}
	
	if properties, ok := data["properties"].(map[string]interface{}); ok {
		schema.Properties = make(map[string]SchemaRef)
		for name, propData := range properties {
			if propMap, ok := propData.(map[string]interface{}); ok {
				schema.Properties[name] = dg.mapToSchemaRef(propMap)
			}
		}
	}
	return schema
}

func (dg *DataGenerator) generateString(format string) string {
	length := 8 + dg.rand.Intn(8)
	letters := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")
	b := make([]rune, length)
	for i := range b {
		b[i] = letters[dg.rand.Intn(len(letters))]
	}
	return string(b)
}

func (dg *DataGenerator) generateInteger(format string) int {
	switch format {
	case "int32":
		return dg.rand.Intn(1000000)
	case "int64":
		return dg.rand.Intn(1000000000)
	default:
		return dg.rand.Intn(10000)
	}
}

func (dg *DataGenerator) generateNumber(format string) float64 {
	return dg.rand.Float64() * 1000
}

func (dg *DataGenerator) generateArray(items *SchemaRef) []interface{} {
	if items == nil {
		return []interface{}{}
	}
	count := 1 + dg.rand.Intn(3)
	result := make([]interface{}, count)
	for i := 0; i < count; i++ {
		result[i] = dg.GenerateData(items)
	}
	return result
}

func (dg *DataGenerator) generateObject(properties map[string]SchemaRef) map[string]interface{} {
	result := make(map[string]interface{})
	for name, prop := range properties {
		result[name] = dg.GenerateData(&prop)
	}
	return result
}
