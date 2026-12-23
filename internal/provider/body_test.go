package provider

import (
	"strings"
	"testing"
)

func TestARemovedBlockIsClearedAndAChangedOneIsSentWhole(t *testing.T) {
	attrs := containerAttrs()
	had := Values{"health_check": map[string]any{"port": int64(80), "path": "/"}}

	res, mask := changes(attrs, Values{"health_check": nil}, had)
	if !strings.Contains(mask, "spec.healthCheck") {
		t.Errorf("removing it: mask %q", mask)
	}
	if spec, _ := res["spec"].(map[string]any); spec["healthCheck"] != nil {
		t.Errorf("removing it: %v", res)
	}

	res, mask = changes(attrs, Values{"health_check": map[string]any{"port": int64(81)}}, had)
	spec, _ := res["spec"].(map[string]any)
	if check, _ := spec["healthCheck"].(map[string]any); mask != "spec.healthCheck" || check["port"] == nil {
		t.Errorf("changing it: mask %q, %v", mask, res)
	}
}
