package provider

import (
	"context"

	"github.com/Adatage/terraform-provider-adatage/internal/client"
)

// Spec describes a resource of the usual shape: Get, Create, Update and Delete of a noun, where the writes answer with an operation.
type Spec struct {
	Name  string
	Desc  string
	Attrs []Attr
	// Service is the full name of the API service, such as cloud.network.v1.NetworkService; the methods are Get, Create, Update and Delete
	// followed by Noun.
	Service string
	Noun    string
	// Field is the field of the requests that holds the resource, IDField the field of the resource that holds its ID, and ReqID the field
	// of the Get and Delete requests that does (IDField when empty).
	Field, IDField, ReqID string
	// Ready says when a new resource can be used; empty means as soon as the operation is done.
	Ready states
	// Direct marks a Create that answers with the resource itself and not with an operation, and a Delete that answers with nothing.
	Direct bool
	// Extra adds fields to the Create request that are not part of the resource.
	Extra func(plan Values, req map[string]any)
	// NoUpdate marks a resource that has no Update: every change replaces it.
	NoUpdate bool
}

func (s *Spec) reqID() string {
	if s.ReqID != "" {
		return s.ReqID
	}

	return s.IDField
}

func (s *Spec) get(ctx context.Context, c *client.Client, id string) (map[string]any, error) {
	obj, err := c.Call(ctx, s.Service, "Get"+s.Noun, map[string]any{s.reqID(): id})

	return obj, gone(err)
}

// created finds the ID of what an operation made: in the resource it answers with, or at the end of the name of its target.
func (s *Spec) created(op client.Operation) string {
	if id := str(op.Response, s.IDField); id != "" {
		return id
	}

	return lastSegment(op.Target)
}

func standard(s Spec) *Resource {
	r := &Resource{Name: s.Name, Desc: s.Desc, Attrs: s.Attrs}
	r.Read = func(ctx context.Context, c *client.Client, state Values) (map[string]any, error) {
		return s.get(ctx, c, state.Str("id"))
	}
	r.Create = func(ctx context.Context, c *client.Client, plan Values) (Values, error) {
		req := map[string]any{s.Field: message(s.Attrs, plan, false), "requestId": requestID()}
		if s.Extra != nil {
			s.Extra(plan, req)
		}
		var id string
		if s.Direct {
			obj, err := c.Call(ctx, s.Service, "Create"+s.Noun, req)
			if err != nil {
				return nil, err
			}
			id = str(obj, s.IDField)

			return ids("id", id), nil
		}
		op, err := c.Do(ctx, s.Service, "Create"+s.Noun, req)
		if id = s.created(op); err != nil || id == "" {
			if err == nil {
				err = errNoID
			}
			if id != "" {
				return ids("id", id), err
			}

			return nil, err
		}
		if s.Ready.path != "" {
			return ids("id", id), waitState(ctx, func() (map[string]any, error) { return s.get(ctx, c, id) }, s.Ready)
		}

		return ids("id", id), nil
	}
	if !s.NoUpdate {
		r.Update = func(ctx context.Context, c *client.Client, plan, state Values) error {
			return s.update(ctx, c, plan, state)
		}
	}
	r.Delete = func(ctx context.Context, c *client.Client, state Values) error {
		id := state.Str("id")
		if s.Direct {
			_, err := c.Call(ctx, s.Service, "Delete"+s.Noun, map[string]any{s.reqID(): id})

			return gone(err)
		}
		if _, err := c.Do(ctx, s.Service, "Delete"+s.Noun, map[string]any{s.reqID(): id, "requestId": requestID()}); err != nil {
			return gone(err)
		}

		return waitGone(ctx, func() (map[string]any, error) { return s.get(ctx, c, id) })
	}

	return r
}

// update sends what changed, as the fields of the resource and an update mask.
func (s *Spec) update(ctx context.Context, c *client.Client, plan, state Values) error {
	res, mask := changes(s.Attrs, plan, state)
	if mask == "" {
		return nil
	}
	res["projectId"] = c.Project
	res[s.IDField] = state.Str("id")
	if etag := state.Str("etag"); etag != "" {
		res["etag"] = etag
	}
	_, err := c.Do(ctx, s.Service, "Update"+s.Noun, map[string]any{s.Field: res, "updateMask": mask, "requestId": requestID()})

	return err
}

var errNoID = errorString("the operation named no resource")

type errorString string

func (e errorString) Error() string { return string(e) }
