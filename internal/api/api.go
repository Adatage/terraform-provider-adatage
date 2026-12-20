// Package api knows the public APIs of Adatage Cloud from the descriptors the platform publishes: which method lives on which host,
// and what a request to it may hold. Every request the provider sends is checked against them first, so a field the API does not have
// is an error here and not a surprise in production.
package api

import (
	_ "embed"
	"fmt"
	"strings"
	"sync"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

//go:embed descriptors.binpb
var descriptorSet []byte

var (
	once  sync.Once
	files *protoregistry.Files
	types *dynamicpb.Types
	fault error
)

func load() {
	set := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(descriptorSet, set); err != nil {
		fault = fmt.Errorf("read the API descriptors: %w", err)

		return
	}
	f, err := protodesc.NewFiles(set)
	if err != nil {
		fault = fmt.Errorf("resolve the API descriptors: %w", err)

		return
	}
	files, types = f, dynamicpb.NewTypes(f)
}

// Method is one unary method of a public API.
type Method struct {
	Service string
	Name    string
	// Host is the API domain the method is served on: compute, network, blockstorage, iam, resourcemanager or fleet.
	Host   string
	Path   string
	Input  protoreflect.MessageDescriptor
	Output protoreflect.MessageDescriptor
}

// Lookup finds a method by the full name of its service, such as cloud.compute.v1.InstanceService, and its name.
func Lookup(service, method string) (*Method, error) {
	once.Do(load)
	if fault != nil {
		return nil, fault
	}
	d, err := files.FindDescriptorByName(protoreflect.FullName(service))
	if err != nil {
		return nil, fmt.Errorf("the API has no service %s", service)
	}
	sd, ok := d.(protoreflect.ServiceDescriptor)
	if !ok {
		return nil, fmt.Errorf("%s is not a service", service)
	}
	md := sd.Methods().ByName(protoreflect.Name(method))
	if md == nil {
		return nil, fmt.Errorf("%s has no method %s", service, method)
	}
	if md.IsStreamingClient() || md.IsStreamingServer() {
		return nil, fmt.Errorf("%s.%s is a stream", service, method)
	}

	return &Method{Service: service, Name: method, Host: Domain(service), Path: "/" + service + "/" + method, Input: md.Input(), Output: md.Output()}, nil
}

// Domain is the API domain of a service: cloud.compute.v1.InstanceService is on compute.
func Domain(service string) string {
	parts := strings.Split(service, ".")
	if len(parts) >= 2 && parts[0] == "cloud" {
		return parts[1]
	}

	return ""
}

// Encode checks a request body against the method's input message and returns it as the JSON the API expects: a field the message does
// not have, a value of the wrong type or an enum name that does not exist is refused.
func (m *Method) Encode(body map[string]any) ([]byte, error) {
	raw, err := marshal(body)
	if err != nil {
		return nil, err
	}
	msg := dynamicpb.NewMessage(m.Input)
	if err := (protojson.UnmarshalOptions{Resolver: types}).Unmarshal(raw, msg); err != nil {
		return nil, fmt.Errorf("the request is not valid for %s: %w", m.Name, err)
	}

	return protojson.MarshalOptions{Resolver: types}.Marshal(msg)
}

// HasField tells whether the method's input has a field of that name, at the top level.
func (m *Method) HasField(name string) bool {
	return m.Input.Fields().ByName(protoreflect.Name(name)) != nil
}

// Message makes an empty message of a type in the descriptors, for the fake API and the tests.
func Message(name string) (proto.Message, error) {
	once.Do(load)
	if fault != nil {
		return nil, fault
	}
	d, err := files.FindDescriptorByName(protoreflect.FullName(name))
	if err != nil {
		return nil, err
	}
	md, ok := d.(protoreflect.MessageDescriptor)
	if !ok {
		return nil, fmt.Errorf("%s is not a message", name)
	}

	return dynamicpb.NewMessage(md), nil
}

// Types resolves the messages an Any holds.
func Types() *dynamicpb.Types {
	once.Do(load)

	return types
}

// Files is the registry of the API descriptors.
func Files() *protoregistry.Files {
	once.Do(load)

	return files
}
