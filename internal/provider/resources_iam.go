package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/Adatage/terraform-provider-adatage/internal/client"
)

// The IAM service answers its writes with the resource itself and not with an operation.

func iamRoleResource() *Resource {
	attrs := []Attr{
		{Name: "id", Kind: String, Computed: true, Stable: true, Path: "slug", Desc: "The slug of the role."},
		{Name: "slug", Kind: String, Required: true, ForceNew: true, Desc: "The identifier of the role: lowercase letters, numbers and hyphens. It cannot be changed."},
		{Name: "name", Kind: String, Required: true, Desc: "The display name of the role."},
		descriptionAttr(),
		{Name: "permissions", Kind: StringList, Required: true, Desc: "The permissions the role grants, such as compute.instances.get."},
		etagAttr(),
		createdAttr(),
	}
	scope := func(c *client.Client, m map[string]any) map[string]any {
		m["projectId"] = c.Project

		return m
	}
	return &Resource{
		Name: "iam_role", Desc: "A custom role of the project: a named set of permissions that bindings grant to members.", Attrs: attrs,
		Read: func(ctx context.Context, c *client.Client, state Values) (map[string]any, error) {
			obj, err := c.Call(ctx, svcRole, "GetRole", scope(c, map[string]any{"slug": state.Str("id")}))

			return obj, gone(err)
		},
		Create: func(ctx context.Context, c *client.Client, plan Values) (Values, error) {
			body := scope(c, map[string]any{"slug": plan.Str("slug"), "role": message(attrs, plan, false)})
			delete(body["role"].(map[string]any), "slug")
			obj, err := c.Call(ctx, svcRole, "CreateRole", body)
			if err != nil {
				return nil, err
			}

			return ids("id", str(obj, "slug")), nil
		},
		Update: func(ctx context.Context, c *client.Client, plan, state Values) error {
			res, mask := changes(attrs, plan, state)
			if mask == "" {
				return nil
			}
			res["slug"] = state.Str("id")
			res["projectId"] = c.Project
			_, err := c.Call(ctx, svcRole, "UpdateRole", map[string]any{"role": res, "updateMask": mask})

			return err
		},
		Delete: func(ctx context.Context, c *client.Client, state Values) error {
			_, err := c.Call(ctx, svcRole, "DeleteRole", scope(c, map[string]any{"slug": state.Str("id")}))

			return gone(err)
		},
	}
}

func serviceAccountResource() *Resource {
	attrs := []Attr{
		idAttr("serviceAccountId"),
		{Name: "display_name", Kind: String, Required: true, Desc: "The name of the service account."},
		descriptionAttr(),
		{Name: "disabled", Kind: Bool, Optional: true, Computed: true, Stable: true, Desc: "A disabled service account cannot sign in; its keys stay."},
		{Name: "key_count", Kind: Int, Computed: true, Desc: "The number of keys."},
		etagAttr(),
		createdAttr(),
	}
	return &Resource{
		Name: "service_account", Desc: "A service account of the project: an identity for programs, which sign in with a key (adatage_service_account_key). Grant it roles with adatage_iam_binding.", Attrs: attrs,
		Read: func(ctx context.Context, c *client.Client, state Values) (map[string]any, error) {
			obj, err := c.Call(ctx, svcServiceAccount, "GetServiceAccount", map[string]any{"serviceAccountId": state.Str("id")})

			return obj, gone(err)
		},
		Create: func(ctx context.Context, c *client.Client, plan Values) (Values, error) {
			obj, err := c.Call(ctx, svcServiceAccount, "CreateServiceAccount", map[string]any{"serviceAccount": message(attrs, plan, false), "requestId": requestID()})
			if err != nil {
				return nil, err
			}

			return ids("id", str(obj, "serviceAccountId")), nil
		},
		Update: func(ctx context.Context, c *client.Client, plan, state Values) error {
			res, mask := changes(attrs, plan, state)
			if mask == "" {
				return nil
			}
			res["serviceAccountId"] = state.Str("id")
			res["projectId"] = c.Project
			if etag := state.Str("etag"); etag != "" {
				res["etag"] = etag
			}
			_, err := c.Call(ctx, svcServiceAccount, "UpdateServiceAccount", map[string]any{"serviceAccount": res, "updateMask": mask})

			return err
		},
		Delete: func(ctx context.Context, c *client.Client, state Values) error {
			_, err := c.Call(ctx, svcServiceAccount, "DeleteServiceAccount", map[string]any{"serviceAccountId": state.Str("id")})

			return gone(err)
		},
	}
}

func serviceAccountKeyResource() *Resource {
	attrs := []Attr{
		{Name: "id", Kind: String, Computed: true, Stable: true, Desc: "service_account_id/key_id."},
		{Name: "service_account_id", Kind: String, Required: true, ForceNew: true, Desc: "The service account the key signs in as."},
		{Name: "display_name", Kind: String, Optional: true, ForceNew: true, Desc: "A name for the key."},
		{Name: "key_id", Kind: String, Computed: true, Stable: true, Desc: "The id of the key."},
		{Name: "credentials", Kind: String, Computed: true, Sensitive: true, Local: true, Desc: "The credentials file, as JSON, for the provider or a program. The platform shows it once, when it makes the key; it is kept in the state."},
		{Name: "public_key_fingerprint", Kind: String, Computed: true, Stable: true},
		createdAttr(),
	}
	return &Resource{
		Name: "service_account_key", Desc: "A key of a service account. The platform makes the key pair and gives the credentials once; they are kept (sensitive) in the state. A key cannot be changed: a new key replaces it.", Attrs: attrs,
		Read: func(ctx context.Context, c *client.Client, state Values) (map[string]any, error) {
			list, err := c.Call(ctx, svcServiceAccount, "ListServiceAccountKeys", map[string]any{"serviceAccountId": state.Str("service_account_id")})
			if err != nil {
				return nil, gone(err)
			}
			for _, k := range asList(list["keys"]) {
				if m, ok := k.(map[string]any); ok && str(m, "keyId") == state.Str("key_id") {
					m["id"] = state.Str("id")

					return m, nil
				}
			}

			return nil, errGone
		},
		Create: func(ctx context.Context, c *client.Client, plan Values) (Values, error) {
			key := map[string]any{}
			if plan.Str("display_name") != "" {
				key["displayName"] = plan.Str("display_name")
			}
			res, err := c.Call(ctx, svcServiceAccount, "CreateServiceAccountKey", map[string]any{"serviceAccountId": plan.Str("service_account_id"), "key": key})
			if err != nil {
				return nil, err
			}
			keyID := str(res, "key.keyId")

			return ids("id", plan.Str("service_account_id")+"/"+keyID, "key_id", keyID, "credentials", str(res, "credentials")), nil
		},
		Delete: func(ctx context.Context, c *client.Client, state Values) error {
			_, err := c.Call(ctx, svcServiceAccount, "DeleteServiceAccountKey", map[string]any{"serviceAccountId": state.Str("service_account_id"), "keyId": state.Str("key_id")})

			return gone(err)
		},
		ImportFields: []string{"service_account_id", "key_id"},
		ImportParse: func(id string) (Values, error) {
			sa, key, ok := strings.Cut(id, "/")
			if !ok || sa == "" || key == "" {
				return nil, fmt.Errorf("the id is service_account_id/key_id")
			}

			return ids("id", id, "service_account_id", sa, "key_id", key), nil
		},
	}
}

func iamBindingResource() *Resource {
	attrs := []Attr{
		{Name: "id", Kind: String, Computed: true, Stable: true, Desc: "member_type/member_id/role."},
		{Name: "member_type", Kind: String, Required: true, ForceNew: true, Desc: "user or service_account."},
		{Name: "member_id", Kind: String, Required: true, ForceNew: true, Desc: "The id of the user or of the service account."},
		{Name: "role", Kind: String, Required: true, ForceNew: true, Desc: "The role granted: the slug of a built-in or custom role, such as viewer."},
		createdAttr(),
	}
	member := func(v Values) map[string]any {
		t := "MEMBER_TYPE_USER"
		if v.Str("member_type") == "service_account" {
			t = "MEMBER_TYPE_SERVICE_ACCOUNT"
		}

		return map[string]any{"type": t, "id": v.Str("member_id")}
	}
	return &Resource{
		Name: "iam_binding", Desc: "Grants a role to a user or a service account on the project.", Attrs: attrs,
		Read: func(ctx context.Context, c *client.Client, state Values) (map[string]any, error) {
			list, err := listAll(ctx, c, svcBinding, "ListBindings", "bindings", map[string]any{"projectId": c.Project, "member": member(state), "pageSize": 100})
			if err != nil {
				return nil, gone(err)
			}
			for _, m := range list {
				if str(m, "role") == state.Str("role") && str(m, "member.id") == state.Str("member_id") {
					return map[string]any{"id": state.Str("id"), "memberType": state.Str("member_type"), "memberId": state.Str("member_id"), "role": state.Str("role"), "createTime": m["createTime"]}, nil
				}
			}

			return nil, errGone
		},
		Create: func(ctx context.Context, c *client.Client, plan Values) (Values, error) {
			if _, err := c.Call(ctx, svcBinding, "AddBinding", map[string]any{"projectId": c.Project, "member": member(plan), "role": plan.Str("role")}); err != nil {
				return nil, err
			}

			return ids("id", plan.Str("member_type")+"/"+plan.Str("member_id")+"/"+plan.Str("role")), nil
		},
		Delete: func(ctx context.Context, c *client.Client, state Values) error {
			_, err := c.Call(ctx, svcBinding, "RemoveBinding", map[string]any{"projectId": c.Project, "member": member(state), "role": state.Str("role")})

			return gone(err)
		},
		ImportFields: []string{"member_type", "member_id", "role"},
		ImportParse: func(id string) (Values, error) {
			p := strings.SplitN(id, "/", 3)
			if len(p) != 3 {
				return nil, fmt.Errorf("the id is member_type/member_id/role")
			}

			return ids("id", id, "member_type", p[0], "member_id", p[1], "role", p[2]), nil
		},
	}
}
