package main

import (
	"fmt"
	"strings"
)

type Validator struct {
	errors []string
}

func NewValidator() *Validator {
	return &Validator{
		errors: []string{},
	}
}

func (v *Validator) ValidateFile(filename string) error {
	api, err := LoadOpenAPI(filename)
	if err != nil {
		return err
	}
	return v.Validate(api)
}

func (v *Validator) Validate(api *OpenAPI) error {
	v.checkOpenAPIVersion(api)
	v.checkInfoFields(api)
	v.checkPaths(api)
	
	if len(v.errors) > 0 {
		return fmt.Errorf("validation errors:\n%s", strings.Join(v.errors, "\n"))
	}
	return nil
}

func (v *Validator) addError(format string, args ...interface{}) {
	v.errors = append(v.errors, fmt.Sprintf("- "+format, args...))
}

func (v *Validator) checkOpenAPIVersion(api *OpenAPI) {
	if api.OpenAPI == "" {
		v.addError("openapi version field is missing")
	} else if !strings.HasPrefix(api.OpenAPI, "3.0") {
		v.addError("openapi version must be 3.0.x, got: %s", api.OpenAPI)
	}
}

func (v *Validator) checkInfoFields(api *OpenAPI) {
	if api.Info.Title == "" {
		v.addError("info.title field is missing")
	}
	if api.Info.Version == "" {
		v.addError("info.version field is missing")
	}
}

func (v *Validator) checkPaths(api *OpenAPI) {
	if len(api.Paths) == 0 {
		v.addError("paths field is empty or missing")
		return
	}
	
	for path, pathItem := range api.Paths {
		v.checkPathItem(path, pathItem)
	}
}

func (v *Validator) checkPathItem(path string, pathItem PathItem) {
	operations := map[string]*Operation{
		"GET":    pathItem.Get,
		"POST":   pathItem.Post,
		"PUT":    pathItem.Put,
		"PATCH":  pathItem.Patch,
		"DELETE": pathItem.Delete,
	}
	
	for method, op := range operations {
		if op != nil {
			v.checkOperation(path, method, op)
		}
	}
}

func (v *Validator) checkOperation(path, method string, op *Operation) {
	if op.OperationId == "" {
		v.addError("operation %s %s is missing operationId", method, path)
	}
	
	if len(op.Responses) == 0 {
		v.addError("operation %s %s has no responses defined", method, path)
	} else {
		for statusCode, response := range op.Responses {
			v.checkResponse(path, method, statusCode, response)
		}
	}
	
	for _, param := range op.Parameters {
		v.checkParameter(path, method, param)
	}
}

func (v *Validator) checkResponse(path, method, statusCode string, response Response) {
	if response.Description == "" {
		v.addError("response %s for %s %s is missing description", statusCode, method, path)
	}
}

func (v *Validator) checkParameter(path, method string, param Parameter) {
	if param.Name == "" {
		v.addError("parameter in %s %s is missing name", method, path)
	}
	if param.In == "" {
		v.addError("parameter %s in %s %s is missing 'in' field", param.Name, method, path)
	}
}
