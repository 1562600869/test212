package main

import (
	"fmt"
)

type Change struct {
	Type        string
	Description string
}

type Differ struct {
	BreakingChanges    []Change
	NonBreakingChanges []Change
}

func NewDiffer() *Differ {
	return &Differ{
		BreakingChanges:    []Change{},
		NonBreakingChanges: []Change{},
	}
}

func (d *Differ) Compare(oldFile, newFile string) error {
	oldAPI, err := LoadOpenAPI(oldFile)
	if err != nil {
		return fmt.Errorf("failed to load old spec: %v", err)
	}
	
	newAPI, err := LoadOpenAPI(newFile)
	if err != nil {
		return fmt.Errorf("failed to load new spec: %v", err)
	}
	
	d.comparePaths(oldAPI, newAPI)
	
	if len(d.BreakingChanges) > 0 {
		fmt.Println("\n=== BREAKING CHANGES ===")
		for _, change := range d.BreakingChanges {
			fmt.Printf("- %s\n", change.Description)
		}
	}
	
	if len(d.NonBreakingChanges) > 0 {
		fmt.Println("\n=== NON-BREAKING CHANGES ===")
		for _, change := range d.NonBreakingChanges {
			fmt.Printf("- %s\n", change.Description)
		}
	}
	
	if len(d.BreakingChanges) == 0 && len(d.NonBreakingChanges) == 0 {
		fmt.Println("No changes detected.")
	}
	
	return nil
}

func (d *Differ) addBreaking(description string) {
	d.BreakingChanges = append(d.BreakingChanges, Change{
		Type:        "breaking",
		Description: description,
	})
}

func (d *Differ) addNonBreaking(description string) {
	d.NonBreakingChanges = append(d.NonBreakingChanges, Change{
		Type:        "non-breaking",
		Description: description,
	})
}

func (d *Differ) comparePaths(oldAPI, newAPI *OpenAPI) {
	for path, oldPathItem := range oldAPI.Paths {
		if newPathItem, exists := newAPI.Paths[path]; exists {
			d.comparePathItem(path, oldPathItem, newPathItem)
		} else {
			d.addBreaking(fmt.Sprintf("Path removed: %s", path))
		}
	}
	
	for path := range newAPI.Paths {
		if _, exists := oldAPI.Paths[path]; !exists {
			d.addNonBreaking(fmt.Sprintf("Path added: %s", path))
		}
	}
}

func (d *Differ) comparePathItem(path string, oldPathItem, newPathItem PathItem) {
	oldMethods := d.getOperationMethods(oldPathItem)
	newMethods := d.getOperationMethods(newPathItem)
	
	for method, oldOp := range oldMethods {
		if newOp, exists := newMethods[method]; exists {
			d.compareOperation(path, method, oldOp, newOp)
		} else {
			d.addBreaking(fmt.Sprintf("Method removed: %s %s", method, path))
		}
	}
	
	for method := range newMethods {
		if _, exists := oldMethods[method]; !exists {
			d.addNonBreaking(fmt.Sprintf("Method added: %s %s", method, path))
		}
	}
}

func (d *Differ) getOperationMethods(pathItem PathItem) map[string]*Operation {
	methods := make(map[string]*Operation)
	if pathItem.Get != nil {
		methods["GET"] = pathItem.Get
	}
	if pathItem.Post != nil {
		methods["POST"] = pathItem.Post
	}
	if pathItem.Put != nil {
		methods["PUT"] = pathItem.Put
	}
	if pathItem.Patch != nil {
		methods["PATCH"] = pathItem.Patch
	}
	if pathItem.Delete != nil {
		methods["DELETE"] = pathItem.Delete
	}
	return methods
}

func (d *Differ) compareOperation(path, method string, oldOp, newOp *Operation) {
	d.compareParameters(path, method, oldOp.Parameters, newOp.Parameters)
	d.compareResponses(path, method, oldOp.Responses, newOp.Responses)
}

func (d *Differ) compareParameters(path, method string, oldParams, newParams []Parameter) {
	oldParamMap := make(map[string]Parameter)
	for _, p := range oldParams {
		oldParamMap[p.Name+":"+p.In] = p
	}
	
	newParamMap := make(map[string]Parameter)
	for _, p := range newParams {
		newParamMap[p.Name+":"+p.In] = p
	}
	
	for key, oldParam := range oldParamMap {
		if newParam, exists := newParamMap[key]; exists {
			if oldParam.Required && !newParam.Required {
				d.addNonBreaking(fmt.Sprintf("Parameter %s in %s %s changed from required to optional", oldParam.Name, method, path))
			}
			if !oldParam.Required && newParam.Required {
				d.addBreaking(fmt.Sprintf("Parameter %s in %s %s changed from optional to required", oldParam.Name, method, path))
			}
			if oldParam.Schema.Type != newParam.Schema.Type {
				d.addBreaking(fmt.Sprintf("Parameter %s in %s %s type changed from %s to %s", oldParam.Name, method, path, oldParam.Schema.Type, newParam.Schema.Type))
			}
		} else {
			d.addBreaking(fmt.Sprintf("Parameter removed: %s in %s %s", oldParam.Name, method, path))
		}
	}
	
	for key, newParam := range newParamMap {
		if _, exists := oldParamMap[key]; !exists {
			if newParam.Required {
				d.addBreaking(fmt.Sprintf("Required parameter added: %s in %s %s", newParam.Name, method, path))
			} else {
				d.addNonBreaking(fmt.Sprintf("Optional parameter added: %s in %s %s", newParam.Name, method, path))
			}
		}
	}
}

func (d *Differ) compareResponses(path, method string, oldResponses, newResponses map[string]Response) {
	for statusCode := range oldResponses {
		if _, exists := newResponses[statusCode]; !exists {
			d.addBreaking(fmt.Sprintf("Response removed: %s %s %s", method, path, statusCode))
		}
	}
	
	for statusCode := range newResponses {
		if _, exists := oldResponses[statusCode]; !exists {
			d.addNonBreaking(fmt.Sprintf("Response added: %s %s %s", method, path, statusCode))
		}
	}
}
