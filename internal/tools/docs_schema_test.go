package tools_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/datumbridge/magento-mcp/internal/tools"
)

type docParam struct {
	required bool
	related  string
}

// docParams reads the Parameters table of a guide: name -> required and Related tool.
func docParams(doc string) map[string]docParam {
	out := map[string]docParam{}
	parts := strings.SplitN(doc, "## Parameters", 2)
	if len(parts) != 2 {
		return out
	}
	section := strings.SplitN(parts[1], "\n## ", 2)[0]
	lines := strings.Split(section, "\n")
	for _, line := range lines {
		if !strings.HasPrefix(line, "| `") {
			continue
		}
		cells := strings.Split(strings.Trim(line, "| "), " | ")
		if len(cells) < 5 {
			continue
		}
		out[strings.Trim(cells[0], "`")] = docParam{required: cells[1] == "yes", related: cells[4]}
	}
	return out
}

func TestDocsParametersMatchSchema(t *testing.T) {
	clearToolFilterEnv(t)
	descs, _ := tools.Register()
	for _, d := range descs {
		doc, _ := d.InputSchema["x-datumbridge-docs"].(string)
		params := docParams(doc)
		props, _ := d.InputSchema["properties"].(map[string]interface{})
		required := map[string]bool{}
		switch r := d.InputSchema["required"].(type) {
		case []string:
			for _, k := range r {
				required[k] = true
			}
		}
		for name := range params {
			if _, ok := props[name]; !ok {
				t.Errorf("%s: doc lists parameter %q that the schema does not declare", d.Name, name)
			}
		}
		for name, raw := range props {
			if name == "credentials_json" || name == "credentials_path" {
				continue
			}
			p, ok := params[name]
			if !ok {
				t.Errorf("%s: schema parameter %q is missing from the doc", d.Name, name)
				continue
			}
			if p.required != required[name] {
				t.Errorf("%s: parameter %q required=%v in the doc, %v in the schema", d.Name, name, p.required, required[name])
			}
			want := "—"
			if prop, ok := raw.(map[string]interface{}); ok {
				if tool, ok := prop["x-datumbridge-related-tool"].(string); ok {
					want = fmt.Sprintf("`%s` → `%s`", tool, prop["x-datumbridge-output-field"])
				}
			}
			if p.related != want {
				t.Errorf("%s: parameter %q Related tool is %q in the doc, %q in the schema", d.Name, name, p.related, want)
			}
		}
	}
}

var docSuccessFields = regexp.MustCompile("(?m)^\\| `([^`]+)` \\|")

func TestOutputsLineMatchesDocSuccessFields(t *testing.T) {
	clearToolFilterEnv(t)
	descs, _ := tools.Register()
	for _, d := range descs {
		doc, _ := d.InputSchema["x-datumbridge-docs"].(string)
		section := strings.SplitN(doc, "## Success fields", 2)
		if len(section) != 2 {
			t.Errorf("%s: doc has no Success fields", d.Name)
			continue
		}
		body := strings.SplitN(section[1], "\n## ", 2)[0]
		shown := map[string]bool{}
		for _, m := range docSuccessFields.FindAllStringSubmatch(body, -1) {
			shown[strings.FieldsFunc(strings.TrimPrefix(m[1], "[]."), func(r rune) bool { return r == '.' || r == '[' })[0]] = true
		}
		idx := strings.Index(d.Description, "Outputs: ")
		if idx < 0 {
			t.Errorf("%s: description has no Outputs line", d.Name)
			continue
		}
		line := strings.SplitN(d.Description[idx+len("Outputs: "):], "\n", 2)[0]
		for _, f := range strings.Split(line, ", ") {
			if f == "success" {
				if !shown["success"] && line != "success" {
					t.Errorf("%s: Outputs lists success but the doc does not show it", d.Name)
				}
				continue
			}
			if !shown[f] {
				t.Errorf("%s: Outputs lists %q, the doc Success fields do not", d.Name, f)
			}
		}
	}
}
