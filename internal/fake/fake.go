// Package fake is a small stand-in for the public APIs of Adatage Cloud, for the tests of the provider. It checks every request against the
// same descriptors the provider does and keeps the resources in memory: a create gives the resource an id and a ready state, an update
// applies the mask, a delete removes it. It knows the few actions the provider uses on top of that, such as starting an instance and
// attaching a public IP.
package fake

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/Adatage/terraform-provider-adatage/internal/api"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type Server struct {
	mu    sync.Mutex
	next  int64
	items map[string]map[string]map[string]any
	ops   map[string]map[string]any
	// Requests is every call, as "Service/Method", in order.
	Requests []string
}

func New() *Server {
	return &Server{next: 1000, items: map[string]map[string]map[string]any{}, ops: map[string]map[string]any{}}
}

type apiError struct {
	status  int
	code    string
	message string
}

func (e apiError) Error() string { return e.code + ": " + e.message }

func notFound(what string) error { return apiError{404, "not_found", what + " does not exist"} }
func invalid(f string, a ...any) error {
	return apiError{400, "invalid_argument", fmt.Sprintf(f, a...)}
}
func precondition(f string, a ...any) error {
	return apiError{400, "failed_precondition", fmt.Sprintf(f, a...)}
}

// Calls is every call so far, as "Service/Method", in order.
func (s *Server) Calls() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]string(nil), s.Requests...)
}

// Count is how many resources of a kind exist, such as "Instance".
func (s *Server) Count(noun string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for k, m := range s.items {
		if strings.HasSuffix(k, "|"+noun) {
			n += len(m)
		}
	}

	return n
}

// One is a copy of the only resource of a kind, or nil.
func (s *Server) One(noun string) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, m := range s.items {
		if strings.HasSuffix(k, "|"+noun) {
			for _, obj := range m {
				return clone(obj)
			}
		}
	}

	return nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 2 {
		http.NotFound(w, r)
		return
	}
	service, method := parts[0], parts[1]
	body := map[string]any{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &body); err != nil {
			reply(w, nil, invalid("not JSON"))
			return
		}
	}
	m, err := api.Lookup(service, method)
	if err == nil {
		_, err = m.Encode(body)
	}
	if err != nil {
		reply(w, nil, invalid("%v", err))
		return
	}
	if r.Header.Get("Authorization") == "" {
		reply(w, nil, apiError{401, "unauthenticated", "no token"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Requests = append(s.Requests, service+"/"+method)
	if _, ok := body["projectId"]; !ok && m.HasField("project_id") {
		body["projectId"] = r.Header.Get("X-Project")
	}
	out, err := s.handle(m, body)
	reply(w, out, err)
}

func reply(w http.ResponseWriter, out map[string]any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		e, ok := err.(apiError)
		if !ok {
			e = apiError{500, "internal", err.Error()}
		}
		w.WriteHeader(e.status)
		_ = json.NewEncoder(w).Encode(map[string]any{"code": e.code, "message": e.message})

		return
	}
	if out == nil {
		out = map[string]any{}
	}
	_ = json.NewEncoder(w).Encode(out)
}

func (s *Server) id() string {
	s.next++

	return fmt.Sprint(s.next)
}

func (s *Server) kind(service, noun string) map[string]map[string]any {
	k := service + "|" + noun
	if s.items[k] == nil {
		s.items[k] = map[string]map[string]any{}
	}

	return s.items[k]
}

func split(method string) (verb, noun string) {
	for _, v := range []string{"Create", "Update", "Delete", "Get", "List", "Start", "Stop", "Reboot", "Add", "Remove", "Associate", "Disassociate", "Rerun"} {
		if strings.HasPrefix(method, v) {
			return v, strings.TrimPrefix(method, v)
		}
	}

	return "", method
}

// idField is the field of the Get request that names the resource: its first field that is not the project.
func idField(service, noun string) (string, error) {
	g, err := api.Lookup(service, "Get"+noun)
	if err != nil {
		return "", err
	}
	f := g.Input.Fields()
	for i := 0; i < f.Len(); i++ {
		if f.Get(i).Name() != "project_id" {
			return f.Get(i).JSONName(), nil
		}
	}

	return "", fmt.Errorf("no id in %s", g.Input.FullName())
}

// resourceField is the field of a Create request that holds the resource, the name of its message and the field of it that holds its id.
func resourceField(m *api.Method) (string, protoreflect.FullName, string) {
	f := m.Input.Fields()
	for i := 0; i < f.Len(); i++ {
		md := f.Get(i).Message()
		if md == nil {
			continue
		}
		for j := 0; j < md.Fields().Len(); j++ {
			if x := md.Fields().Get(j); x.Kind() == protoreflect.Int64Kind && strings.HasSuffix(string(x.Name()), "_id") && x.Name() != "project_id" {
				return f.Get(i).JSONName(), md.FullName(), x.JSONName()
			}
		}
	}

	return "", "", ""
}

func readyState(res protoreflect.FullName, noun string) string {
	md, err := api.Message(string(res))
	if err != nil {
		return ""
	}
	f := md.ProtoReflect().Descriptor().Fields().ByName("state")
	if f == nil || f.Enum() == nil {
		return ""
	}
	vals := f.Enum().Values()
	for _, want := range []string{"_READY", "_ACTIVE", "_UNASSOCIATED"} {
		for i := 0; i < vals.Len(); i++ {
			if strings.HasSuffix(string(vals.Get(i).Name()), want) {
				return string(vals.Get(i).Name())
			}
		}
	}

	return ""
}

func get(m map[string]any, path string) any {
	var cur any = m
	for _, p := range strings.Split(path, ".") {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = mm[p]
	}

	return cur
}

func set(m map[string]any, path string, v any) {
	parts := strings.Split(path, ".")
	for _, p := range parts[:len(parts)-1] {
		next, ok := m[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			m[p] = next
		}
		m = next
	}
	m[parts[len(parts)-1]] = v
}

func str(m map[string]any, path string) string {
	s, _ := get(m, path).(string)

	return s
}

func clone(m map[string]any) map[string]any {
	raw, _ := json.Marshal(m)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)

	return out
}

func (s *Server) operation(noun, id string, res protoreflect.FullName, obj map[string]any) map[string]any {
	n := "operations/" + s.id()
	resp := clone(obj)
	if res != "" {
		resp["@type"] = "type.googleapis.com/" + string(res)
	}
	op := map[string]any{"name": n, "target": strings.ToLower(noun) + "s/" + id, "done": true, "response": resp}
	s.ops[n] = op

	return op
}

// answer wraps a result the way the method does: an operation when it answers with one, the resource itself otherwise, nothing for Empty.
func (s *Server) answer(m *api.Method, noun, id string, res protoreflect.FullName, obj map[string]any) map[string]any {
	switch m.Output.Name() {
	case "Operation":
		return s.operation(noun, id, res, obj)
	case "Empty":
		return map[string]any{}
	}

	return clone(obj)
}

func (s *Server) handle(m *api.Method, body map[string]any) (map[string]any, error) {
	verb, noun := split(m.Name)
	if m.Name == "GetOperation" {
		op, ok := s.ops[str(body, "name")]
		if !ok {
			return nil, notFound("the operation")
		}

		return op, nil
	}
	switch m.Service {
	case "cloud.iam.v1.RoleService", "cloud.iam.v1.ServiceAccountService", "cloud.iam.v1.BindingService":
		return s.iam(m, verb, noun, body)
	}
	switch m.Name {
	case "StartInstance", "StopInstance", "RebootInstance":
		return s.power(m, body)
	case "AddInstanceDisk", "RemoveInstanceDisk":
		return s.disks(m, body)
	case "AssociatePublicIp", "DisassociatePublicIp":
		return s.publicIP(m, body)
	case "StartApp", "StopApp":
		app := s.kind(m.Service, "App")[str(body, "appId")]
		if app == nil {
			return nil, notFound("the app")
		}
		set(app, "spec.desiredState", map[string]string{"StartApp": "DESIRED_STATE_RUNNING", "StopApp": "DESIRED_STATE_STOPPED"}[m.Name])

		return clone(app), nil
	}
	switch verb {
	case "Create":
		return s.create(m, noun, body)
	case "Get":
		id, err := idField(m.Service, noun)
		if err != nil {
			return nil, err
		}
		res, ok := s.kind(m.Service, noun)[str(body, id)]
		if !ok {
			return nil, notFound("the " + strings.ToLower(noun))
		}

		return clone(res), nil
	case "Update":
		return s.update(m, noun, body)
	case "Delete":
		id, err := idField(m.Service, noun)
		if err != nil {
			return nil, err
		}
		have := s.kind(m.Service, noun)
		if _, ok := have[str(body, id)]; !ok {
			return nil, notFound("the " + strings.ToLower(noun))
		}
		if inst := have[str(body, id)]; noun == "Instance" {
			disks := s.kind("cloud.blockstorage.v1.DiskService", "Disk")
			list, _ := get(inst, "spec.disks").([]any)
			for _, d := range list {
				dm, _ := d.(map[string]any)
				if dm["autoDelete"] == true {
					delete(disks, str(dm, "diskId"))
				} else if disk := disks[str(dm, "diskId")]; disk != nil {
					delete(disk, "attachedInstanceId")
				}
			}
		}
		delete(have, str(body, id))

		return s.answer(m, noun, str(body, id), "", map[string]any{}), nil
	case "List":
		one := strings.TrimSuffix(noun, "s")
		have := s.kind(m.Service, one)
		var out []any
		keys := make([]string, 0, len(have))
		for k := range have {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			match := true
			for _, f := range []string{"networkId", "family", "zone", "region"} {
				if v := str(body, f); v != "" && str(have[k], f) != v {
					match = false
				}
			}
			if match {
				out = append(out, clone(have[k]))
			}
		}
		field := m.Output.Fields().Get(0).JSONName()

		return map[string]any{field: out}, nil
	}

	return nil, apiError{501, "unimplemented", m.Name + " is not part of the fake API"}
}

func (s *Server) create(m *api.Method, noun string, body map[string]any) (map[string]any, error) {
	field, res, id := resourceField(m)
	obj, _ := body[field].(map[string]any)
	if obj == nil {
		return nil, invalid("%s is required", field)
	}
	obj = clone(obj)
	nid := s.id()
	obj[id] = nid
	obj["projectId"] = str(body, "projectId")
	obj["etag"] = "1"
	obj["createTime"] = "2026-12-20T10:00:00Z"
	have := s.kind(m.Service, noun)
	for _, other := range have {
		if n := str(obj, "name"); n != "" && str(other, "name") == n && str(other, "networkId") == str(obj, "networkId") {
			return nil, apiError{409, "already_exists", "a " + strings.ToLower(noun) + " named " + n + " exists"}
		}
	}
	if st := readyState(res, noun); st != "" {
		obj["state"] = st
	}
	switch noun {
	case "Network":
		obj["mtu"], obj["ipv6UlaPrefix"] = "1400", "fd00:1234::/32"
	case "Subnet":
		obj["gatewayIpv4"] = strings.TrimSuffix(str(obj, "ipv4Cidr"), "0/24") + "1"
	case "PublicIp":
		obj["address"] = "198.51.100." + nid[len(nid)-2:]
	case "SshKey":
		obj["fingerprint"] = "SHA256:" + nid
	case "Disk":
		if obj["sizeGib"] == nil {
			obj["sizeGib"] = "10"
		}
	case "NatGateway":
		obj["externalAddresses"] = []any{"10.0.10.129"}
	case "LoadBalancer":
		if obj["ipv4Address"] == nil {
			obj["ipv4Address"] = "10.20.0.100"
		}
		portDefaults(obj["ports"], "")
		if h, ok := obj["healthCheck"].(map[string]any); ok {
			for k, v := range map[string]any{"intervalSeconds": 5, "timeoutSeconds": 3, "healthyThreshold": 2, "unhealthyThreshold": 3} {
				if h[k] == nil {
					h[k] = v
				}
			}
		}
	case "Container":
		spec, _ := obj["spec"].(map[string]any)
		portDefaults(spec["ports"], "PORT_PROTOCOL_TCP")
		if h, ok := spec["healthCheck"].(map[string]any); ok && h["intervalSeconds"] == nil {
			h["intervalSeconds"], h["path"] = 10, ""
		}
		for k, v := range map[string]any{"replicas": 1, "milliCpu": 500, "memoryMib": "256", "restartPolicy": "RESTART_POLICY_ALWAYS", "desiredState": "DESIRED_STATE_RUNNING"} {
			if spec[k] == nil {
				spec[k] = v
			}
		}
		obj["region"] = "eu-central-01"
		obj["status"] = map[string]any{"phase": "CONTAINER_PHASE_RUNNING", "serviceAddress": "10.20.0.101", "readyReplicas": 1}
	case "App":
		spec, _ := obj["spec"].(map[string]any)
		if (spec["repository"] == nil) == (spec["image"] == nil) {
			return nil, invalid("spec.repository or spec.image is required")
		}
		for k, v := range map[string]any{"replicas": 1, "milliCpu": 500, "memoryMib": "512", "port": 8080, "desiredState": "DESIRED_STATE_RUNNING"} {
			if spec[k] == nil {
				spec[k] = v
			}
		}
		if err := s.deploy(obj, spec, body["secrets"]); err != nil {
			return nil, err
		}
	case "Template":
		src := s.kind("cloud.compute.v1.InstanceService", "Instance")[str(obj, "sourceInstanceId")]
		if src == nil {
			return nil, precondition("the source instance does not exist")
		}
		if str(src, "status.phase") != "INSTANCE_PHASE_STOPPED" {
			return nil, precondition("stop the instance before a template is made from it")
		}
		obj["spec"], obj["region"] = clone(src["spec"].(map[string]any)), src["region"]
	case "Instance":
		if err := s.instance(m, obj, body); err != nil {
			return nil, err
		}
	}
	have[nid] = obj

	return s.answer(m, noun, nid, res, obj), nil
}

func (s *Server) instance(m *api.Method, obj, body map[string]any) error {
	spec, _ := obj["spec"].(map[string]any)
	if spec == nil {
		spec = map[string]any{}
		obj["spec"] = spec
	}
	if t := str(body, "templateId"); t != "" {
		tpl := s.kind(m.Service[:strings.LastIndex(m.Service, ".")]+".TemplateService", "Template")[t]
		if tpl == nil || str(tpl, "state") != "TEMPLATE_STATE_READY" {
			return precondition("the template is not ready")
		}
		for k, v := range clone(tpl["spec"].(map[string]any)) {
			if spec[k] == nil {
				spec[k] = v
			}
		}
	} else if body["bootDisk"] == nil {
		return invalid("a boot disk or a template is required")
	}
	if spec["series"] == nil || spec["vcpus"] == nil {
		return invalid("series and vcpus are required without a template")
	}
	if spec["powerState"] == nil {
		spec["powerState"] = "POWER_STATE_RUNNING"
	}
	disks, _ := spec["disks"].([]any)
	if b, ok := body["bootDisk"].(map[string]any); ok {
		did := str(b, "diskId")
		if did == "" {
			did = s.id()
			s.kind("cloud.blockstorage.v1.DiskService", "Disk")[did] = map[string]any{"diskId": did, "projectId": str(body, "projectId"), "name": str(obj, "name") + "-boot", "state": "STORAGE_STATE_READY", "sizeGib": "10", "attachedInstanceId": str(obj, "instanceId")}
		}
		disks = append([]any{map[string]any{"diskId": did, "boot": true, "deviceName": "boot", "autoDelete": true}}, disks...)
	}
	spec["disks"] = disks
	nics, _ := spec["networkInterfaces"].([]any)
	if len(nics) == 0 {
		return invalid("at least one network interface is required")
	}
	var status []any
	for i, n := range nics {
		nic, _ := n.(map[string]any)
		ip := str(nic, "ipAddress")
		if ip == "" {
			ip = fmt.Sprintf("10.0.0.%d", 10+i)
			nic["ipAddress"] = ip
		}
		st := map[string]any{"nicId": s.id(), "subnetId": nic["subnetId"], "ipv4Address": ip}
		if p := str(nic, "publicIpId"); p != "" {
			if pub := s.kind("cloud.network.v1.PublicIpService", "PublicIp")[p]; pub != nil {
				st["publicIpv4Address"] = pub["address"]
			}
		}
		status = append(status, st)
	}
	obj["region"] = "eu-central-01"
	obj["status"] = map[string]any{"phase": phase(spec), "networkInterfaces": status}

	return nil
}

func phase(spec map[string]any) string {
	if str(spec, "powerState") == "POWER_STATE_STOPPED" {
		return "INSTANCE_PHASE_STOPPED"
	}

	return "INSTANCE_PHASE_RUNNING"
}

func (s *Server) update(m *api.Method, noun string, body map[string]any) (map[string]any, error) {
	field, res, id := resourceField(m)
	patch, _ := body[field].(map[string]any)
	cur, ok := s.kind(m.Service, noun)[str(patch, id)]
	if !ok {
		return nil, notFound("the " + strings.ToLower(noun))
	}
	mask := str(body, "updateMask")
	if noun == "App" {
		return s.updateApp(cur, patch, mask, body)
	}
	if mask == "" {
		return nil, invalid("update_mask is required")
	}
	for _, p := range strings.Split(mask, ",") {
		switch p {
		case "nextHop":
			for _, q := range []string{"nextHopType", "nextHopId"} {
				cur[q] = patch[q]
			}
		default:
			v := get(patch, p)
			if v == nil {
				v = ""
			}
			set(cur, p, v)
		}
	}
	cur["etag"] = s.id()
	if noun == "Instance" {
		sp := cur["spec"].(map[string]any)
		if str(cur, "status.phase") == "INSTANCE_PHASE_RUNNING" && patch["spec"] != nil {
			if v := get(patch, "spec.vcpus"); v != nil && fmt.Sprint(v) < fmt.Sprint(sp["vcpus"]) {
				return nil, precondition("stop the instance to make it smaller")
			}
		}
	}

	return s.answer(m, noun, str(patch, id), res, cur), nil
}

// deploy gives an app a deployment, which fails for the branch "broken".
func (s *Server) deploy(app, spec map[string]any, secrets any) error {
	id, state, message := s.id(), "DEPLOYMENT_STATE_ACTIVE", ""
	if str(spec, "repository.branch") == "broken" {
		state, message = "DEPLOYMENT_STATE_FAILED", "The build failed."
	}
	s.kind("cloud.apps.v1.DeploymentService", "Deployment")[id] = map[string]any{"deploymentId": id, "state": state, "message": message}
	names := map[string]any{}
	old, _ := get(app, "status.secretNames").([]any)
	for _, n := range old {
		names[n.(string)] = true
	}
	set, _ := secrets.(map[string]any)
	for n := range set {
		names[n] = true
	}
	var list []string
	for n := range names {
		list = append(list, n)
	}
	sort.Strings(list)
	var out []any
	for _, n := range list {
		out = append(out, n)
	}
	app["status"] = map[string]any{"phase": "APP_PHASE_RUNNING", "url": "https://" + str(app, "name") + "-1.example.app", "latestDeploymentId": id, "activeDeploymentId": id, "secretNames": out}

	return nil
}

func (s *Server) updateApp(cur, patch map[string]any, mask string, body map[string]any) (map[string]any, error) {
	spec := cur["spec"].(map[string]any)
	remove, _ := body["removeSecrets"].([]any)
	set2, _ := body["setSecrets"].(map[string]any)
	if mask == "" && len(remove) == 0 && len(set2) == 0 {
		return nil, invalid("update_mask is required")
	}
	redeploy := len(remove) > 0 || len(set2) > 0
	for _, p := range strings.FieldsFunc(mask, func(r rune) bool { return r == ',' }) {
		v := get(patch, p)
		switch p {
		case "spec.repository", "spec.image":
			if v == nil {
				return nil, invalid("spec.repository or spec.image is required")
			}
			delete(spec, "repository")
			delete(spec, "image")
		}
		redeploy = redeploy || p != "labels" && p != "spec.replicas"
		if v == nil {
			set(cur, p, nil)

			continue
		}
		set(cur, p, v)
	}
	old, _ := get(cur, "status.secretNames").([]any)
	var keep []any
	for _, n := range old {
		if !slices.Contains(remove, n) {
			keep = append(keep, n)
		}
	}
	set(cur, "status.secretNames", keep)
	if redeploy {
		if err := s.deploy(cur, spec, body["setSecrets"]); err != nil {
			return nil, err
		}
	}
	cur["etag"] = s.id()

	return clone(cur), nil
}

func (s *Server) power(m *api.Method, body map[string]any) (map[string]any, error) {
	inst := s.kind(m.Service, "Instance")[str(body, "instanceId")]
	if inst == nil {
		return nil, notFound("the instance")
	}
	spec := inst["spec"].(map[string]any)
	switch m.Name {
	case "StartInstance":
		spec["powerState"] = "POWER_STATE_RUNNING"
	case "StopInstance":
		spec["powerState"] = "POWER_STATE_STOPPED"
	}
	set(inst, "status.phase", phase(spec))
	inst["etag"] = s.id()

	return s.answer(m, "Instance", str(body, "instanceId"), "cloud.compute.v1.Instance", inst), nil
}

func (s *Server) disks(m *api.Method, body map[string]any) (map[string]any, error) {
	inst := s.kind(m.Service, "Instance")[str(body, "instanceId")]
	if inst == nil {
		return nil, notFound("the instance")
	}
	spec := inst["spec"].(map[string]any)
	list, _ := spec["disks"].([]any)
	disks := s.kind("cloud.blockstorage.v1.DiskService", "Disk")
	if m.Name == "AddInstanceDisk" {
		d, _ := body["disk"].(map[string]any)
		disk := disks[str(d, "diskId")]
		if disk == nil {
			return nil, notFound("the disk")
		}
		if str(disk, "attachedInstanceId") != "" {
			return nil, precondition("the disk is attached")
		}
		disk["attachedInstanceId"] = str(body, "instanceId")
		list = append(list, clone(d))
	} else {
		var keep []any
		for _, d := range list {
			if dm := d.(map[string]any); str(dm, "diskId") == str(body, "diskId") && dm["boot"] != true {
				if disk := disks[str(body, "diskId")]; disk != nil {
					delete(disk, "attachedInstanceId")
				}

				continue
			}
			keep = append(keep, d)
		}
		list = keep
	}
	spec["disks"] = list
	inst["etag"] = s.id()

	return s.answer(m, "Instance", str(body, "instanceId"), "cloud.compute.v1.Instance", inst), nil
}

func (s *Server) publicIP(m *api.Method, body map[string]any) (map[string]any, error) {
	ip := s.kind(m.Service, "PublicIp")[str(body, "publicIpId")]
	if ip == nil {
		return nil, notFound("the public IP")
	}
	if m.Name == "AssociatePublicIp" {
		ip["nicId"], ip["state"] = body["nicId"], "PUBLIC_IP_STATE_ACTIVE"
	} else {
		delete(ip, "nicId")
		ip["state"] = "PUBLIC_IP_STATE_UNASSOCIATED"
	}

	return s.answer(m, "PublicIp", str(body, "publicIpId"), "cloud.network.v1.PublicIp", ip), nil
}

func (s *Server) iam(m *api.Method, verb, noun string, body map[string]any) (map[string]any, error) {
	switch m.Name {
	case "CreateRole":
		role, _ := body["role"].(map[string]any)
		role = clone(role)
		role["slug"], role["projectId"], role["etag"], role["createTime"] = body["slug"], body["projectId"], "1", "2026-12-20T10:00:00Z"
		s.kind(m.Service, "Role")[str(body, "slug")] = role

		return clone(role), nil
	case "GetRole", "DeleteRole":
		role := s.kind(m.Service, "Role")[str(body, "slug")]
		if role == nil {
			return nil, notFound("the role")
		}
		if m.Name == "DeleteRole" {
			delete(s.kind(m.Service, "Role"), str(body, "slug"))

			return map[string]any{}, nil
		}

		return clone(role), nil
	case "UpdateRole":
		patch, _ := body["role"].(map[string]any)
		role := s.kind(m.Service, "Role")[str(patch, "slug")]
		if role == nil {
			return nil, notFound("the role")
		}
		for _, p := range strings.Split(str(body, "updateMask"), ",") {
			role[p] = patch[p]
		}

		return clone(role), nil
	case "CreateServiceAccount":
		sa := clone(body["serviceAccount"].(map[string]any))
		id := s.id()
		sa["serviceAccountId"], sa["projectId"], sa["etag"], sa["keyCount"], sa["createTime"] = id, body["projectId"], "1", 0, "2026-12-20T10:00:00Z"
		s.kind(m.Service, "ServiceAccount")[id] = sa

		return clone(sa), nil
	case "GetServiceAccount", "DeleteServiceAccount":
		sa := s.kind(m.Service, "ServiceAccount")[str(body, "serviceAccountId")]
		if sa == nil {
			return nil, notFound("the service account")
		}
		if m.Name == "DeleteServiceAccount" {
			delete(s.kind(m.Service, "ServiceAccount"), str(body, "serviceAccountId"))

			return map[string]any{}, nil
		}

		return clone(sa), nil
	case "UpdateServiceAccount":
		patch, _ := body["serviceAccount"].(map[string]any)
		sa := s.kind(m.Service, "ServiceAccount")[str(patch, "serviceAccountId")]
		if sa == nil {
			return nil, notFound("the service account")
		}
		for _, p := range strings.Split(str(body, "updateMask"), ",") {
			sa[p] = patch[p]
		}
		sa["etag"] = s.id()

		return clone(sa), nil
	case "CreateServiceAccountKey":
		if s.kind(m.Service, "ServiceAccount")[str(body, "serviceAccountId")] == nil {
			return nil, notFound("the service account")
		}
		key := map[string]any{"keyId": s.id(), "serviceAccountId": body["serviceAccountId"], "publicKeyFingerprint": "SHA256:key"}
		if k, ok := body["key"].(map[string]any); ok && k["displayName"] != nil {
			key["displayName"] = k["displayName"]
		}
		s.kind(m.Service, "ServiceAccountKey")[str(key, "keyId")] = key

		return map[string]any{"key": key, "credentials": `{"type":"service_account","key_id":"` + str(key, "keyId") + `"}`}, nil
	case "ListServiceAccountKeys":
		var keys []any
		for _, k := range s.kind(m.Service, "ServiceAccountKey") {
			if str(k, "serviceAccountId") == str(body, "serviceAccountId") {
				keys = append(keys, clone(k))
			}
		}

		return map[string]any{"keys": keys}, nil
	case "DeleteServiceAccountKey":
		have := s.kind(m.Service, "ServiceAccountKey")
		if have[str(body, "keyId")] == nil {
			return nil, notFound("the key")
		}
		delete(have, str(body, "keyId"))

		return map[string]any{}, nil
	case "AddBinding":
		key := str(body, "member.type") + "/" + str(body, "member.id") + "/" + str(body, "role")
		b := map[string]any{"member": body["member"], "role": body["role"], "projectId": body["projectId"], "createTime": "2026-12-20T10:00:00Z"}
		s.kind(m.Service, "Binding")[key] = b

		return clone(b), nil
	case "RemoveBinding":
		key := str(body, "member.type") + "/" + str(body, "member.id") + "/" + str(body, "role")
		have := s.kind(m.Service, "Binding")
		if have[key] == nil {
			return nil, notFound("the binding")
		}
		delete(have, key)

		return map[string]any{}, nil
	case "ListBindings":
		var out []any
		for _, b := range s.kind(m.Service, "Binding") {
			if mem, ok := body["member"].(map[string]any); !ok || (str(b, "member.id") == str(mem, "id")) {
				out = append(out, clone(b))
			}
		}

		return map[string]any{"bindings": out}, nil
	}

	return nil, apiError{501, "unimplemented", m.Name + " is not part of the fake API"}
}

// portDefaults fills in what the services fill in when a port leaves it out.
func portDefaults(ports any, protocol string) {
	list, _ := ports.([]any)
	for _, p := range list {
		port, _ := p.(map[string]any)
		if port["targetPort"] == nil {
			port["targetPort"] = port["port"]
		}
		if port["protocol"] == nil && protocol != "" {
			port["protocol"] = protocol
		}
	}
}
