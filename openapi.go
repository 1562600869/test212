package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type OpenAPI struct {
	OpenAPI    string                 `json:"openapi"`
	Info       Info                   `json:"info"`
	Paths      map[string]PathItem    `json:"paths"`
	Components Components             `json:"components"`
	BasePath   string                 `json:"-"`
}

type Info struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

type PathItem struct {
	Get    *Operation `json:"get"`
	Post   *Operation `json:"post"`
	Put    *Operation `json:"put"`
	Patch  *Operation `json:"patch"`
	Delete *Operation `json:"delete"`
}

type Operation struct {
	OperationId string                      `json:"operationId"`
	Parameters  []Parameter                 `json:"parameters"`
	RequestBody *RequestBody                `json:"requestBody"`
	Responses   map[string]Response         `json:"responses"`
}

type Parameter struct {
	Name     string      `json:"name"`
	In       string      `json:"in"`
	Required bool        `json:"required"`
	Schema   SchemaRef   `json:"schema"`
}

type RequestBody struct {
	Content map[string]MediaType `json:"content"`
}

type Response struct {
	Description string                  `json:"description"`
	Content     map[string]MediaType   `json:"content"`
}

type MediaType struct {
	Schema SchemaRef `json:"schema"`
}

type SchemaRef struct {
	Ref   string      `json:"$ref"`
	Type  string      `json:"type"`
	Format string     `json:"format"`
	Example interface{} `json:"example"`
	Items   *SchemaRef  `json:"items"`
	Properties map[string]SchemaRef `json:"properties"`
}

type Components struct {
	Schemas map[string]SchemaRef `json:"schemas"`
}

type SimpleYAML map[string]interface{}

func ParseYAML(data []byte) (SimpleYAML, error) {
	result := make(SimpleYAML)
	lines := strings.Split(string(data), "\n")
	stack := []map[string]interface{}{result}
	indentStack := []int{-1}
	
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		
		indent := 0
		for indent < len(line) && line[indent] == ' ' {
			indent++
		}
		content := strings.TrimSpace(line)
		
		for len(indentStack) > 1 && indent <= indentStack[len(indentStack)-1] {
			stack = stack[:len(stack)-1]
			indentStack = indentStack[:len(indentStack)-1]
		}
		
		current := stack[len(stack)-1]
		
		if strings.Contains(content, ":") {
			parts := strings.SplitN(content, ":", 2)
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			
			if value == "" {
				if i+1 < len(lines) {
					nextLine := lines[i+1]
					nextIndent := 0
					for nextIndent < len(nextLine) && nextLine[nextIndent] == ' ' {
						nextIndent++
					}
					if strings.TrimSpace(nextLine) != "" && nextIndent > indent {
						if strings.HasPrefix(strings.TrimSpace(nextLine), "-") {
							newList := []interface{}{}
							current[key] = newList
						} else {
							newMap := make(map[string]interface{})
							current[key] = newMap
							stack = append(stack, newMap)
							indentStack = append(indentStack, indent)
						}
					} else {
						current[key] = make(map[string]interface{})
					}
				} else {
					current[key] = make(map[string]interface{})
				}
			} else if strings.HasPrefix(value, "-") {
				listValue := strings.TrimSpace(value[1:])
				current[key] = []interface{}{parseYAMLValue(listValue)}
			} else {
				current[key] = parseYAMLValue(value)
			}
		} else if strings.HasPrefix(content, "-") {
			listValue := strings.TrimSpace(content[1:])
			for k := range current {
				if list, ok := current[k].([]interface{}); ok {
					current[k] = append(list, parseYAMLValue(listValue))
				}
			}
		}
	}
	return result, nil
}

func parseYAMLValue(value string) interface{} {
	if value == "true" {
		return true
	}
	if value == "false" {
		return false
	}
	if value == "null" {
		return nil
	}
	if i, err := strconv.Atoi(value); err == nil {
		return i
	}
	if f, err := strconv.ParseFloat(value, 64); err == nil {
		return f
	}
	if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
		return value[1 : len(value)-1]
	}
	if strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'") {
		return value[1 : len(value)-1]
	}
	return value
}

func LoadOpenAPI(filename string) (*OpenAPI, error) {
	absPath, err := filepath.Abs(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %v", err)
	}
	basePath := filepath.Dir(absPath)
	
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %v", err)
	}
	
	ext := strings.ToLower(filepath.Ext(filename))
	var openAPI OpenAPI
	
	if ext == ".json" {
		err = json.Unmarshal(data, &openAPI)
		if err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %v", err)
		}
	} else if ext == ".yaml" || ext == ".yml" {
		yamlData, err := ParseYAML(data)
		if err != nil {
			return nil, fmt.Errorf("failed to parse YAML: %v", err)
		}
		jsonData, err := json.Marshal(yamlData)
		if err != nil {
			return nil, fmt.Errorf("failed to convert YAML to JSON: %v", err)
		}
		err = json.Unmarshal(jsonData, &openAPI)
		if err != nil {
			return nil, fmt.Errorf("failed to parse converted YAML: %v", err)
		}
	} else {
		return nil, fmt.Errorf("unsupported file format: %s", ext)
	}
	
	openAPI.BasePath = basePath
	return &openAPI, nil
}

func ConvertToMap(obj interface{}) (map[string]interface{}, error) {
	data, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	return result, err
}

func GetSortedKeys(m map[string]PathItem) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func GetSortedSchemaKeys(m map[string]SchemaRef) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
