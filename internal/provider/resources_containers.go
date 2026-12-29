package provider

import (
	"context"

	"github.com/Adatage/terraform-provider-adatage/internal/client"
)

const svcContainer = "cloud.containers.v1.ContainerService"

var (
	containerRunning = states{path: "status.phase", ready: []string{"CONTAINER_PHASE_RUNNING"}, failed: []string{"CONTAINER_PHASE_FAILED"}}
	containerStopped = states{path: "status.phase", ready: []string{"CONTAINER_PHASE_STOPPED"}, failed: []string{"CONTAINER_PHASE_FAILED"}}
	containerSettled = states{path: "status.phase", ready: []string{"CONTAINER_PHASE_RUNNING", "CONTAINER_PHASE_STOPPED"}, failed: []string{"CONTAINER_PHASE_FAILED"}}
)

func containerAttrs() []Attr {
	return []Attr{
		idAttr("containerId"),
		{Name: "zone", Kind: String, Required: true, ForceNew: true, Desc: "The zone, for example eu-central-01a."},
		{Name: "name", Kind: String, Required: true, ForceNew: true, Desc: "The name of the container, unique in the project: lowercase letters, numbers and hyphens."},
		labelsAttr(),
		{Name: "image", Kind: String, Required: true, Path: "spec.image", Desc: "The image: a name in the project's registry (web:1.2, or web@sha256:...) or a reference on another registry (docker.io/library/nginx:1.27), which is copied into the project. A tag is resolved to a digest when the container is created or changed, and copied again when it points elsewhere by then."},
		{Name: "command", Kind: StringList, Optional: true, Path: "spec.command", Desc: "Replaces the entrypoint of the image."},
		{Name: "args", Kind: StringList, Optional: true, Path: "spec.args", Desc: "Replaces the arguments of the image."},
		{Name: "env", Kind: StringMap, Optional: true, Path: "spec.env", Desc: "Environment variables, added to the ones of the image."},
		{Name: "working_dir", Kind: String, Optional: true, Path: "spec.workingDir", Desc: "The working directory, an absolute path."},
		{Name: "user", Kind: String, Optional: true, Path: "spec.user", Desc: "The user the process runs as: a name or a number, optionally followed by :group."},
		{Name: "replicas", Kind: Int, Optional: true, Computed: true, Stable: true, Path: "spec.replicas", Desc: "How many copies run. Changing it adds or removes replicas without touching the others."},
		{Name: "milli_cpu", Kind: Int, Optional: true, Computed: true, Stable: true, Path: "spec.milliCpu", Desc: "The CPU limit of each replica in thousandths of a CPU: 1000 is one CPU."},
		{Name: "memory_mib", Kind: Int, Optional: true, Computed: true, Stable: true, Path: "spec.memoryMib", Desc: "The memory limit of each replica in MiB."},
		{Name: "health_check", Kind: Object, Optional: true, Path: "spec.healthCheck", Desc: "Asks each replica whether it serves; a replica counts as running only while it passes, and is started again after repeated failures. It connects over the loopback of the replica, so the program has to listen on 0.0.0.0 or 127.0.0.1. Without it the HEALTHCHECK of the image is run.", Nested: []Attr{
			{Name: "port", Kind: Int, Required: true, Desc: "The port to connect to."},
			{Name: "path", Kind: String, Optional: true, Desc: "Asked for with an HTTP GET; 200 to 399 passes. Without it, accepting the connection passes."},
			{Name: "interval_seconds", Kind: Int, Optional: true, Desc: "Seconds between checks, 10 by default."},
			{Name: "timeout_seconds", Kind: Int, Optional: true, Desc: "Seconds one check may take, 2 by default."},
			{Name: "failure_threshold", Kind: Int, Optional: true, Desc: "Failed checks in a row before the replica is started again, 3 by default."},
			{Name: "start_period_seconds", Kind: Int, Optional: true, Desc: "Seconds a new replica has to pass its first check, 60 by default."},
		}},
		{Name: "ports", Kind: List, Optional: true, Path: "spec.ports", Desc: "The ports of the service address: one address in the network that spreads connections over the running replicas (see service_address). Firewall rules apply to the target port.", Nested: []Attr{
			{Name: "port", Kind: Int, Required: true, Desc: "The port of the service address."},
			{Name: "target_port", Kind: Int, Optional: true, Computed: true, Stable: true, Desc: "The port the replicas listen on, the same as port by default."},
			{Name: "protocol", Kind: String, Optional: true, Computed: true, Stable: true, Enum: "PORT_PROTOCOL_", Desc: "tcp (the default) or udp."},
		}},
		{Name: "public_port", Kind: Int, Optional: true, Path: "spec.publicPort", Desc: "The TCP port of ports that gets an HTTPS address on the internet (see public_url). The port has to speak HTTP. Without one the service is reached only in its network. The organization needs public addresses for containers enabled."},
		{Name: "subnet_id", Kind: String, Required: true, ForceNew: true, Path: "spec.subnetId", Desc: "The subnet the replicas get their network interfaces in (adatage_subnet)."},
		{Name: "restart_policy", Kind: String, Optional: true, Computed: true, Stable: true, Path: "spec.restartPolicy", Enum: "RESTART_POLICY_", Desc: "always (the default), on_failure or never: what happens when the process of a replica exits."},
		{Name: "power_state", Kind: String, Optional: true, Computed: true, Stable: true, Action: true, Path: "spec.desiredState", Enum: "DESIRED_STATE_", Desc: "running (the default) or stopped. Changing it starts or stops every replica."},
		{Name: "region", Kind: String, Computed: true, Stable: true},
		{Name: "phase", Kind: String, Computed: true, Path: "status.phase", Enum: "CONTAINER_PHASE_", Desc: "pulling, pending, running, degraded, stopped, deleting or failed."},
		{Name: "ready_replicas", Kind: Int, Computed: true, Path: "status.readyReplicas", Desc: "How many replicas run."},
		{Name: "service_address", Kind: String, Computed: true, Path: "status.serviceAddress", Desc: "The address of a container with ports."},
		{Name: "public_url", Kind: String, Computed: true, Path: "status.publicUrl", Desc: "The address on the internet of a container with a public_port. It appears a moment after the port is set."},
		{Name: "image_digest", Kind: String, Computed: true, Path: "status.image.sourceDigest", Desc: "The digest of the image the container runs."},
		etagAttr(),
		createdAttr(),
	}
}

func containerResource() *Resource {
	attrs := containerAttrs()
	spec := Spec{
		Name:    "container",
		Desc:    "A container service: replicas of one image that run in gVisor sandboxes on the platform's nodes, in a subnet of a VPC network. A new image, command, environment, size or number of replicas is rolled out one replica at a time. The name, the zone and the subnet cannot be changed.",
		Service: svcContainer, Noun: "Container", Field: "container", IDField: "containerId", Attrs: attrs, Ready: containerSettled,
	}
	r := standard(spec)
	get := func(ctx context.Context, c *client.Client, id string) (map[string]any, error) {
		return spec.get(ctx, c, id)
	}
	r.Update = func(ctx context.Context, c *client.Client, plan, state Values) error {
		id := state.Str("id")
		power := func(method string, want states) error {
			if _, err := c.Do(ctx, svcContainer, method, map[string]any{"projectId": c.Project, "containerId": id, "requestId": requestID()}); err != nil {
				return err
			}

			return waitState(ctx, func() (map[string]any, error) { return get(ctx, c, id) }, want)
		}
		wantPower, hadPower := plan.Str("power_state"), state.Str("power_state")
		if wantPower == "" {
			wantPower = hadPower
		}
		if wantPower == "stopped" && hadPower != "stopped" {
			if err := power("StopContainer", containerStopped); err != nil {
				return err
			}
		}
		if err := spec.update(ctx, c, plan, state); err != nil {
			return err
		}
		if wantPower == "running" && hadPower == "stopped" {
			return power("StartContainer", containerRunning)
		}

		return nil
	}

	return r
}
