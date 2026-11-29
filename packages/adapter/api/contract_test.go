package api

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type specOperation struct {
	method string
	path   string
	id     string
}

// parseSpec reads the small subset of openapi.yaml this contract needs: path
// keys, method keys, and operationId. It avoids adding a YAML dependency.
func parseSpec(t *testing.T, path string) []specOperation {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	var out []specOperation
	var current specOperation
	methodPattern := regexp.MustCompile(`^    (get|post|put|patch|delete):\s*$`)
	pathPattern := regexp.MustCompile(`^  (/[^:]+):\s*$`)
	idPattern := regexp.MustCompile(`^\s+operationId:\s*(\S+)\s*$`)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if m := pathPattern.FindStringSubmatch(line); m != nil {
			current = specOperation{path: m[1]}
			continue
		}
		if m := methodPattern.FindStringSubmatch(line); m != nil {
			current.method = strings.ToUpper(m[1])
			continue
		}
		if m := idPattern.FindStringSubmatch(line); m != nil {
			current.id = m[1]
			out = append(out, current)
			current = specOperation{path: current.path}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestContractMatchesOpenAPI(t *testing.T) {
	spec := parseSpec(t, filepath.Join("..", "..", "..", "docs", "technical", "openapi.yaml"))
	if len(spec) != len(Operations) {
		t.Fatalf("spec has %d operations, app has %d", len(spec), len(Operations))
	}

	specSet := map[string]bool{}
	for _, op := range spec {
		specSet[op.method+" "+op.path+" "+op.id] = true
	}
	for _, op := range Operations {
		key := op.Method + " " + op.Path + " " + op.ID
		if !specSet[key] {
			t.Errorf("app operation missing from spec or mismatched: %s", key)
		}
	}
}

func TestContractPathsUseFiberSyntax(t *testing.T) {
	for _, op := range Operations {
		if strings.Contains(fiberPath(op.Path), "{") {
			t.Errorf("path still has OpenAPI braces: %s", op.Path)
		}
	}
}
