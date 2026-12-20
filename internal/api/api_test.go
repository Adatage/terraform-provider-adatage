package api

import (
	"bytes"
	"os"
	"testing"
)

// The provider is published on its own, so it carries a copy of the descriptors. Inside the platform repository the copy has to be the
// current one: run packages/cloudtools/descriptors.sh after changing a public API.
func TestTheCopyOfTheDescriptorsIsTheCurrentOne(t *testing.T) {
	current, err := os.ReadFile("../../../../packages/cloudtools/data/descriptors.binpb")
	if err != nil {
		t.Skip("not inside the platform repository")
	}
	if !bytes.Equal(current, descriptorSet) {
		t.Fatal("internal/api/descriptors.binpb is out of date: run packages/cloudtools/descriptors.sh")
	}
}

func TestLookupFindsTheHostAndThePathOfAMethod(t *testing.T) {
	m, err := Lookup("cloud.compute.v1.InstanceService", "CreateInstance")
	if err != nil {
		t.Fatal(err)
	}
	if m.Host != "compute" || m.Path != "/cloud.compute.v1.InstanceService/CreateInstance" || !m.HasField("project_id") {
		t.Errorf("method = %+v", m)
	}
	if _, err := Lookup("cloud.compute.v1.InstanceService", "WatchInstances"); err == nil {
		t.Error("a stream is not a unary method")
	}
}

func TestEncodeCamelCasesAndKeepsInt64AsText(t *testing.T) {
	m, _ := Lookup("cloud.compute.v1.InstanceService", "CreateInstance")
	raw, err := m.Encode(map[string]any{"projectId": "5", "instance": map[string]any{"name": "web", "spec": map[string]any{"vcpus": 2, "memoryMib": 2048, "powerState": "POWER_STATE_STOPPED"}}})
	if err != nil {
		t.Fatal(err)
	}
	want := `"memoryMib":"2048"`
	if !bytes.Contains(raw, []byte(want)) || !bytes.Contains(raw, []byte(`"powerState":"POWER_STATE_STOPPED"`)) {
		t.Errorf("encoded = %s", raw)
	}
}
