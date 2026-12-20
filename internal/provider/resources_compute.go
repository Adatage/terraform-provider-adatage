package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/Adatage/terraform-provider-adatage/internal/client"
)

func sshKeyResource() *Resource {
	return standard(Spec{
		Name:    "ssh_key",
		Desc:    "A public SSH key of the project that instances can be given with ssh_key_ids. A key cannot be changed: a new key replaces it.",
		Service: svcSshKey, Noun: "SshKey", Field: "sshKey", IDField: "sshKeyId", Direct: true, NoUpdate: true,
		Attrs: []Attr{
			idAttr("sshKeyId"),
			{Name: "name", Kind: String, Required: true, ForceNew: true, Desc: "The name of the key, unique in the project."},
			{Name: "public_key", Kind: String, Required: true, ForceNew: true, Path: "publicKey", Desc: "The public key in the authorized_keys format: ssh-ed25519 or sk-ssh-ed25519@openssh.com."},
			{Name: "fingerprint", Kind: String, Computed: true, Stable: true, Desc: "SHA256:... as ssh-keygen prints it."},
			createdAttr(),
		},
	})
}

var templateReady = states{path: "state", ready: []string{"TEMPLATE_STATE_READY"}, failed: []string{"TEMPLATE_STATE_FAILED"}}

func templateResource() *Resource {
	return standard(Spec{
		Name:    "template",
		Desc:    "A template made from an instance: its shape, its disks (copied as images the template owns) and its network interfaces. Make instances from it with template_id. Stop the instance first.",
		Service: svcTemplate, Noun: "Template", Field: "template", IDField: "templateId", Ready: templateReady,
		Attrs: []Attr{
			idAttr("templateId"),
			nameAttr("The name of the template, unique in the project: lowercase letters, numbers and hyphens."),
			descriptionAttr(),
			labelsAttr(),
			{Name: "source_instance_id", Kind: String, Required: true, ForceNew: true, Path: "sourceInstanceId", Desc: "The instance the template is made from."},
			{Name: "region", Kind: String, Computed: true, Stable: true},
			{Name: "series", Kind: String, Computed: true, Stable: true, Path: "spec.series", Desc: "The machine series of the instances made from it."},
			{Name: "vcpus", Kind: Int, Computed: true, Stable: true, Path: "spec.vcpus"},
			{Name: "memory_mib", Kind: Int, Computed: true, Stable: true, Path: "spec.memoryMib"},
			{Name: "state", Kind: String, Computed: true, Enum: "TEMPLATE_STATE_", Desc: "pending, ready, deleting or failed."},
			etagAttr(),
			createdAttr(),
		},
	})
}

var (
	instanceRunning = states{path: "status.phase", ready: []string{"INSTANCE_PHASE_RUNNING"}, failed: []string{"INSTANCE_PHASE_FAILED"}}
	instanceStopped = states{path: "status.phase", ready: []string{"INSTANCE_PHASE_STOPPED"}, failed: []string{"INSTANCE_PHASE_FAILED"}}
	// An instance made from a template takes its power state from the template, so without one in the plan either end is fine.
	instanceSettled = states{path: "status.phase", ready: []string{"INSTANCE_PHASE_RUNNING", "INSTANCE_PHASE_STOPPED"}, failed: []string{"INSTANCE_PHASE_FAILED"}}
)

func specDisks(obj map[string]any, boot bool) []any {
	list, _ := lookup(obj, "spec.disks")
	var out []any
	for _, d := range asList(list) {
		if m, ok := d.(map[string]any); ok {
			if b, _ := m["boot"].(bool); b == boot {
				out = append(out, m)
			}
		}
	}

	return out
}

func instanceAttrs() []Attr {
	return []Attr{
		idAttr("instanceId"),
		{Name: "zone", Kind: String, Required: true, ForceNew: true, Desc: "The zone, for example eu-central-01a."},
		nameAttr("The name of the instance, unique in the project: lowercase letters, numbers and hyphens."),
		labelsAttr(),
		{Name: "series", Kind: String, Optional: true, Computed: true, Stable: true, ForceNew: true, Path: "spec.series", Desc: "The machine series. Required unless the instance is made from a template."},
		{Name: "vcpus", Kind: Int, Optional: true, Computed: true, Stable: true, Path: "spec.vcpus", Desc: "The number of vCPUs. An instance can only be resized while it is stopped, or made larger while it runs."},
		{Name: "memory_mib", Kind: Int, Optional: true, Computed: true, Stable: true, Path: "spec.memoryMib", Desc: "The memory in MiB."},
		{Name: "power_state", Kind: String, Optional: true, Computed: true, Stable: true, Action: true, Path: "spec.powerState", Enum: "POWER_STATE_", Desc: "running (the default) or stopped. Changing it starts or stops the instance."},
		{Name: "metadata", Kind: StringMap, Optional: true, Path: "spec.metadata", Desc: "Key and value pairs the guest reads from the metadata service."},
		{Name: "user_data", Kind: String, Optional: true, Sensitive: true, ForceNew: true, KeepPrior: true, Path: "spec.userData", Desc: "The cloud-init user data the guest runs on its first boot."},
		{Name: "ssh_key_ids", Kind: StringList, Optional: true, ForceNew: true, Path: "spec.sshKeyIds", Desc: "The SSH keys the guest authorizes (adatage_ssh_key)."},
		{Name: "network_interfaces", Kind: List, Optional: true, ForceNew: true, Path: "spec.networkInterfaces", Desc: "The network interfaces. Required unless the instance is made from a template, which brings its own (see network_interface_ids and private_ipv4 for what the instance got).", Nested: []Attr{
			{Name: "subnet_id", Kind: String, Required: true, Path: "subnetId", Desc: "The subnet the interface is in."},
			{Name: "ip_address", Kind: String, Optional: true, Computed: true, Stable: true, Path: "ipAddress", Desc: "A private address of the subnet; the lowest free one when empty."},
			{Name: "public_ip_id", Kind: String, Optional: true, Computed: true, Stable: true, Path: "publicIpId", Desc: "A public address (adatage_public_ip) to attach to the interface."},
		}},
		{Name: "boot_disk", Kind: Object, Optional: true, ForceNew: true, Local: true, Desc: "The boot disk, made when the instance is created: from an image or a snapshot, or an existing disk. Not used with template_id, which brings its own disks.", Nested: []Attr{
			{Name: "image_id", Kind: String, Optional: true, Desc: "The image to make the disk from."},
			{Name: "snapshot_id", Kind: String, Optional: true, Desc: "The snapshot to make the disk from."},
			{Name: "disk_id", Kind: String, Optional: true, Desc: "An existing disk, of the same zone and not attached, to boot from."},
			{Name: "size_gib", Kind: Int, Optional: true, Desc: "The size of a new disk in GiB."},
			{Name: "auto_delete", Kind: Bool, Optional: true, Desc: "Whether the disk is deleted with the instance (default true)."},
		}},
		{Name: "attached_disks", Kind: List, Optional: true, Action: true, Path: "spec.disks", Desc: "Further disks (adatage_disk) attached to the instance. They can be added and removed while the instance exists.", Read: func(obj map[string]any) any { return specDisks(obj, false) }, Nested: []Attr{
			{Name: "disk_id", Kind: String, Required: true, Path: "diskId", Desc: "The disk."},
			{Name: "device_name", Kind: String, Required: true, Path: "deviceName", Desc: "The name of the device in the guest: lowercase letters, numbers and hyphens."},
			{Name: "auto_delete", Kind: Bool, Optional: true, Computed: true, Stable: true, Path: "autoDelete", Desc: "Whether the disk is deleted with the instance."},
		}},
		{Name: "template_id", Kind: String, Optional: true, ForceNew: true, Local: true, Desc: "A ready template (adatage_template) to make the instance from: its shape, disks and network interfaces. What the instance sets itself wins."},
		{Name: "password", Kind: String, Optional: true, Sensitive: true, ForceNew: true, Local: true, Desc: "The password of the guest's administrator account, for images that take one."},
		{Name: "region", Kind: String, Computed: true, Stable: true},
		{Name: "phase", Kind: String, Computed: true, Path: "status.phase", Enum: "INSTANCE_PHASE_", Desc: "pending, provisioning, starting, running, stopping, stopped, deleting or failed."},
		{Name: "private_ipv4", Kind: String, Computed: true, Stable: true, Path: "status.networkInterfaces.0.ipv4Address", Desc: "The private IPv4 address of the first interface."},
		{Name: "private_ipv6", Kind: String, Computed: true, Stable: true, Path: "status.networkInterfaces.0.ipv6Address"},
		{Name: "public_ipv4", Kind: String, Computed: true, Stable: true, Path: "status.networkInterfaces.0.publicIpv4Address", Desc: "The public IPv4 address of the first interface, if it has one."},
		{Name: "network_interface_ids", Kind: StringList, Computed: true, Stable: true, Desc: "The ids of the network interfaces, in the order of network_interfaces (use them as nic_id of adatage_public_ip or as the next hop of a route).", Read: func(obj map[string]any) any {
			list, _ := lookup(obj, "status.networkInterfaces")
			var out []any
			for _, n := range asList(list) {
				if m, ok := n.(map[string]any); ok {
					out = append(out, m["nicId"])
				}
			}

			return out
		}},
		{Name: "boot_disk_id", Kind: String, Computed: true, Stable: true, Desc: "The id of the boot disk.", Read: func(obj map[string]any) any {
			if d := specDisks(obj, true); len(d) > 0 {
				return d[0].(map[string]any)["diskId"]
			}

			return ""
		}},
		etagAttr(),
		createdAttr(),
	}
}

func bootDiskMessage(plan Values) map[string]any {
	b := plan.Obj("boot_disk")
	if b == nil {
		return nil
	}
	out := map[string]any{"autoDelete": !b.Has("auto_delete") || b.Bool("auto_delete")}
	switch {
	case b.Str("image_id") != "":
		out["imageId"] = b.Str("image_id")
	case b.Str("snapshot_id") != "":
		out["snapshotId"] = b.Str("snapshot_id")
	case b.Str("disk_id") != "":
		out["diskId"] = b.Str("disk_id")
	}
	if b.Int("size_gib") > 0 {
		out["sizeGib"] = b.Int("size_gib")
	}

	return out
}

func instanceResource() *Resource {
	attrs := instanceAttrs()
	spec := Spec{
		Name:    "instance",
		Desc:    "A virtual machine. The boot disk, the network interfaces, the SSH keys and the template are used when the instance is created and cannot be changed afterwards (changing them replaces the instance); its name, labels, size, metadata, power state and further disks can change in place.",
		Service: svcInstance, Noun: "Instance", Field: "instance", IDField: "instanceId", Attrs: attrs,
		Extra: func(plan Values, req map[string]any) {
			if b := bootDiskMessage(plan); b != nil {
				req["bootDisk"] = b
			}
			if plan.Str("template_id") != "" {
				req["templateId"] = plan.Str("template_id")
			}
			if plan.Str("password") != "" {
				req["password"] = plan.Str("password")
			}
		},
	}
	r := standard(spec)
	get := func(ctx context.Context, c *client.Client, id string) (map[string]any, error) {
		return spec.get(ctx, c, id)
	}
	create := r.Create
	r.Create = func(ctx context.Context, c *client.Client, plan Values) (Values, error) {
		if plan.Str("template_id") == "" && plan.Obj("boot_disk") == nil {
			return nil, errors.New("boot_disk is required unless the instance is made from a template (template_id)")
		}
		// Disks that are already attached go into the spec of the new instance; the API attaches them with it.
		out, err := create(ctx, c, plan)
		if err != nil || out.Str("id") == "" {
			return out, err
		}
		want := instanceSettled
		switch plan.Str("power_state") {
		case "stopped":
			want = instanceStopped
		case "running":
			want = instanceRunning
		}

		return out, waitState(ctx, func() (map[string]any, error) { return get(ctx, c, out.Str("id")) }, want)
	}
	r.Update = func(ctx context.Context, c *client.Client, plan, state Values) error {
		id := state.Str("id")
		power := func(method string, want states) error {
			if _, err := c.Do(ctx, svcInstance, method, map[string]any{"instanceId": id, "requestId": requestID()}); err != nil {
				return err
			}

			return waitState(ctx, func() (map[string]any, error) { return get(ctx, c, id) }, want)
		}
		wantPower, hadPower := plan.Str("power_state"), state.Str("power_state")
		if wantPower == "" {
			wantPower = hadPower
		}
		if wantPower == "stopped" && hadPower != "stopped" {
			if err := power("StopInstance", instanceStopped); err != nil {
				return err
			}
		}
		if err := spec.update(ctx, c, plan, state); err != nil {
			return err
		}
		if err := attachDisks(ctx, c, id, plan, state); err != nil {
			return err
		}
		if wantPower == "running" && hadPower == "stopped" {
			return power("StartInstance", instanceRunning)
		}

		return nil
	}

	return r
}

// attachDisks makes the disks of the instance the ones the plan lists: it detaches the others and attaches the new ones.
func attachDisks(ctx context.Context, c *client.Client, id string, plan, state Values) error {
	have := map[string]Values{}
	for _, d := range state.Objs("attached_disks") {
		have[d.Str("disk_id")] = d
	}
	want := map[string]Values{}
	for _, d := range plan.Objs("attached_disks") {
		want[d.Str("disk_id")] = d
	}
	for diskID := range have {
		if _, keep := want[diskID]; keep {
			continue
		}
		if _, err := c.Do(ctx, svcInstance, "RemoveInstanceDisk", map[string]any{"instanceId": id, "diskId": diskID, "requestId": requestID()}); err != nil {
			return fmt.Errorf("detaching disk %s: %w", diskID, err)
		}
	}
	for diskID, d := range want {
		if _, ok := have[diskID]; ok {
			continue
		}
		att := map[string]any{"diskId": diskID, "deviceName": d.Str("device_name"), "autoDelete": d.Bool("auto_delete")}
		if _, err := c.Do(ctx, svcInstance, "AddInstanceDisk", map[string]any{"instanceId": id, "disk": att, "requestId": requestID()}); err != nil {
			return fmt.Errorf("attaching disk %s: %w", diskID, err)
		}
	}

	return nil
}
