package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/Adatage/terraform-provider-adatage/internal/client"
)

const (
	svcApp        = "cloud.apps.v1.AppService"
	svcDeployment = "cloud.apps.v1.DeploymentService"
)

func appAttrs() []Attr {
	return []Attr{
		idAttr("appId"),
		{Name: "zone", Kind: String, Required: true, ForceNew: true, Desc: "The zone, for example eu-central-01a."},
		{Name: "name", Kind: String, Required: true, ForceNew: true, Desc: "The name of the application, unique in the project and the first part of its address: up to 40 lowercase letters, digits and hyphens."},
		labelsAttr(),
		{Name: "repository", Kind: Object, Optional: true, Path: "spec.repository", Desc: "Builds the application from a public Git repository. Either this or image is set.", Nested: []Attr{
			{Name: "url", Kind: String, Required: true, Desc: "The https address of the repository."},
			{Name: "branch", Kind: String, Optional: true, Desc: "A branch or tag; the default branch without it. A new commit is built by the next deployment, not by Terraform."},
			{Name: "directory", Kind: String, Optional: true, Desc: "The directory of the application, such as services/web; the root of the repository without it."},
			{Name: "start_command", Kind: String, Optional: true, Desc: "Starts the application, when the detected command is not right."},
		}},
		{Name: "image", Kind: Object, Optional: true, Path: "spec.image", Desc: "Runs a container image. Either this or repository is set.", Nested: []Attr{
			{Name: "image", Kind: String, Required: true, Desc: "The image: one of the project's registry (web:1.2) or a public one (ghcr.io/acme/web:1.2)."},
			{Name: "command", Kind: StringList, Optional: true, Desc: "Replaces the entrypoint of the image."},
			{Name: "args", Kind: StringList, Optional: true, Desc: "Replaces the arguments of the image."},
		}},
		{Name: "env", Kind: StringMap, Optional: true, Path: "spec.env", Desc: "Variables of the application, also set while it is built. Changing them does not build it again. PORT is set by the platform."},
		{Name: "secrets", Kind: StringMap, Optional: true, Sensitive: true, Local: true, Desc: "Variables that are stored encrypted, are not set while the application is built and cannot be read back. A change made outside Terraform is not noticed. The values are kept in the state."},
		{Name: "port", Kind: Int, Optional: true, Computed: true, Stable: true, Path: "spec.port", Desc: "The port the application listens on, on 0.0.0.0; it finds it in PORT. 8080 by default for a public application. A private one may set 0 to listen on nothing: then it only has to keep running."},
		{Name: "exposure", Kind: String, Optional: true, Computed: true, Stable: true, Path: "spec.exposure", Enum: "EXPOSURE_", Desc: "public (the default) gives the application an https address. private is for one that nobody calls, such as a scheduler or a worker: it reaches the internet and nothing reaches it."},
		{Name: "health_path", Kind: String, Optional: true, Path: "spec.healthPath", Desc: "Asked for with an HTTP GET; a new version serves once it answers 200 to 399. Without it, an open port is enough. It needs a port."},
		{Name: "replicas", Kind: Int, Optional: true, Computed: true, Stable: true, Path: "spec.replicas", Desc: "How many copies run, 1 to 50."},
		{Name: "milli_cpu", Kind: Int, Optional: true, Computed: true, Stable: true, Path: "spec.milliCpu", Desc: "The CPU limit of each replica in thousandths of a CPU: 1000 is one CPU."},
		{Name: "memory_mib", Kind: Int, Optional: true, Computed: true, Stable: true, Path: "spec.memoryMib", Desc: "The memory limit of each replica in MiB."},
		{Name: "power_state", Kind: String, Optional: true, Computed: true, Stable: true, Action: true, Path: "spec.desiredState", Enum: "DESIRED_STATE_", Desc: "running (the default) or stopped."},
		{Name: "url", Kind: String, Computed: true, Path: "status.url", Desc: "The public address, empty for a private application."},
		{Name: "phase", Kind: String, Computed: true, Path: "status.phase", Enum: "APP_PHASE_", Desc: "deploying, running, degraded, stopped, failed or deleting."},
		{Name: "active_deployment_id", Kind: String, Computed: true, Path: "status.activeDeploymentId", Desc: "The deployment that serves."},
		etagAttr(),
		createdAttr(),
	}
}

// deployed waits until a deployment serves, and says why when it does not.
func deployed(ctx context.Context, c *client.Client, id string) error {
	if id == "" || id == "0" {
		return nil
	}

	return waitState(ctx, func() (map[string]any, error) {
		return c.Call(ctx, svcDeployment, "GetDeployment", map[string]any{"deploymentId": id})
	}, states{
		path: "state", ready: []string{"DEPLOYMENT_STATE_ACTIVE", "DEPLOYMENT_STATE_SUPERSEDED"},
		failed: []string{"DEPLOYMENT_STATE_FAILED", "DEPLOYMENT_STATE_CANCELED"},
	})
}

func oneSource(plan Values) error {
	if plan.Has("repository") == plan.Has("image") {
		return fmt.Errorf("set either repository or image")
	}

	return nil
}

func appResource() *Resource {
	attrs := appAttrs()
	spec := Spec{
		Name:    "app",
		Desc:    "An application on the application platform: it is built from a public Git repository, or taken from a container image, and served over HTTPS. Creating or changing one waits until the new version serves, and fails with the reason when it does not; the version before keeps serving then. The name and the zone cannot be changed.",
		Service: svcApp, Noun: "App", Field: "app", IDField: "appId", Attrs: attrs, Direct: true,
	}
	r := standard(spec)
	secrets := func(v Values) map[string]any {
		m, _ := v.known("secrets").(map[string]any)

		return m
	}
	r.Create = func(ctx context.Context, c *client.Client, plan Values) (Values, error) {
		if err := oneSource(plan); err != nil {
			return nil, err
		}
		req := map[string]any{"app": message(attrs, plan, false), "requestId": requestID()}
		if s := secrets(plan); len(s) > 0 {
			req["secrets"] = s
		}
		app, err := c.Call(ctx, svcApp, "CreateApp", req)
		if err != nil {
			return nil, err
		}

		return ids("id", str(app, "appId")), deployed(ctx, c, str(app, "status.latestDeploymentId"))
	}
	r.Update = func(ctx context.Context, c *client.Client, plan, state Values) error {
		if err := oneSource(plan); err != nil {
			return err
		}
		id := state.Str("id")
		power := func(method string) error {
			_, err := c.Call(ctx, svcApp, method, map[string]any{"appId": id})

			return err
		}
		had := state.Str("power_state")
		want := plan.Str("power_state")
		if want == "" {
			want = had
		}
		if want == "stopped" && had != "stopped" {
			if err := power("StopApp"); err != nil {
				return err
			}
		}
		if err := updateApp(ctx, c, attrs, plan, state, secrets(plan), secrets(state)); err != nil {
			return err
		}
		if want == "running" && had == "stopped" {
			return power("StartApp")
		}

		return nil
	}
	r.Delete = func(ctx context.Context, c *client.Client, state Values) error {
		id := map[string]any{"appId": state.Str("id")}
		if _, err := c.Call(ctx, svcApp, "DeleteApp", id); err != nil {
			return gone(err)
		}

		return waitGone(ctx, func() (map[string]any, error) { return c.Call(ctx, svcApp, "GetApp", id) })
	}

	return r
}

// updateApp sends what changed together with the secrets, so that it is one deployment, and waits for it.
func updateApp(ctx context.Context, c *client.Client, attrs []Attr, plan, state Values, want, had map[string]any) error {
	app, mask := changes(attrs, plan, state)
	var paths []string
	for _, p := range strings.Split(mask, ",") {
		// The source that was taken out is replaced by naming the other one.
		if p == "" || p == "spec.repository" && !plan.Has("repository") || p == "spec.image" && !plan.Has("image") {
			continue
		}
		paths = append(paths, p)
	}
	set, remove := map[string]any{}, []any{}
	for name, value := range want {
		if had[name] != value {
			set[name] = value
		}
	}
	for name := range had {
		if _, ok := want[name]; !ok {
			remove = append(remove, name)
		}
	}
	if len(paths) == 0 && len(set) == 0 && len(remove) == 0 {
		return nil
	}
	app["projectId"], app["appId"] = c.Project, state.Str("id")
	req := map[string]any{"app": app, "updateMask": strings.Join(paths, ","), "setSecrets": set, "removeSecrets": remove}
	before, err := c.Call(ctx, svcApp, "GetApp", map[string]any{"appId": state.Str("id")})
	if err != nil {
		return err
	}
	after, err := c.Call(ctx, svcApp, "UpdateApp", req)
	if err != nil {
		return err
	}
	if d := str(after, "status.latestDeploymentId"); d != str(before, "status.latestDeploymentId") {
		return deployed(ctx, c, d)
	}

	return nil
}
