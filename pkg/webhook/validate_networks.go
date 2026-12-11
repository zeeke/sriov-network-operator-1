package webhook

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	v1 "k8s.io/api/admission/v1"

	sriovnetworkv1 "github.com/k8snetworkplumbingwg/sriov-network-operator/api/v1"
	"github.com/k8snetworkplumbingwg/sriov-network-operator/controllers"
	"github.com/k8snetworkplumbingwg/sriov-network-operator/pkg/vars"
)

// The strings below are spliced verbatim into the CNI configuration of the
// NetworkAttachmentDefinitions rendered for the network CRs. A "type" key inside
// them selects which CNI binary executes on the node, so a namespace user able
// to create these CRs must not be able to reference arbitrary plugin names.
// Keep the lists aligned with the plugins documented in doc/api/ and test fixtures.
var (
	// supportedIPAMTypes are the IPAM plugin types accepted in .spec.ipam.
	supportedIPAMTypes = []string{"host-local", "dhcp", "whereabouts", "static"}
	// supportedMetaPluginTypes are the meta-plugin types accepted in
	// .spec.metaPluginsConfig (also serialized as metaPlugins).
	supportedMetaPluginTypes = []string{"vrf", "rdma", "tuning", "bandwidth"}
)

func validateSriovNetwork(cr *sriovnetworkv1.SriovNetwork, operation v1.Operation) (bool, []string, error) {
	if operation == v1.Delete {
		return true, nil, nil
	}

	if err := validateNetworkNamespace(cr); err != nil {
		return false, nil, err
	}

	if err := validateNetworkCniConfig(cr.Spec.IPAM, cr.Spec.MetaPluginsConfig, cr.Spec.Capabilities); err != nil {
		return false, nil, err
	}

	return true, nil, nil
}

func validateSriovIBNetwork(cr *sriovnetworkv1.SriovIBNetwork, operation v1.Operation) (bool, []string, error) {
	if operation == v1.Delete {
		return true, nil, nil
	}

	if err := validateNetworkNamespace(cr); err != nil {
		return false, nil, err
	}

	if err := validateNetworkCniConfig(cr.Spec.IPAM, cr.Spec.MetaPluginsConfig, cr.Spec.Capabilities); err != nil {
		return false, nil, err
	}

	return true, nil, nil
}

func validateOVSNetwork(cr *sriovnetworkv1.OVSNetwork, operation v1.Operation) (bool, []string, error) {
	if operation == v1.Delete {
		return true, nil, nil
	}

	if err := validateNetworkNamespace(cr); err != nil {
		return false, nil, err
	}

	if err := validateNetworkCniConfig(cr.Spec.IPAM, cr.Spec.MetaPluginsConfig, cr.Spec.Capabilities); err != nil {
		return false, nil, err
	}

	return true, nil, nil
}

func validateNetworkNamespace(cr controllers.NetworkCRInstance) error {
	if cr.GetNamespace() != vars.Namespace && cr.NetworkNamespace() != "" {
		return fmt.Errorf(".Spec.NetworkNamespace field can't be specified if the resource is not in the %s namespace", vars.Namespace)
	}

	return nil
}

// validateNetworkCniConfig validates the raw CNI configuration strings of the
// network CRs. The renderer interpolates them verbatim into the CNI JSON of the
// owned NetworkAttachmentDefinitions, so every one of them must be
// syntactically closed (a single JSON object, or a comma-separated list of
// objects for metaPluginsConfig) and must reference an allowlisted plugin type.
func validateNetworkCniConfig(ipam, metaPluginsConfig, capabilities string) error {
	if ipam != "" {
		objects, err := decodeCniConfigObjects(ipam)
		if err != nil {
			return fmt.Errorf(".Spec.IPAM must be a single JSON object: %w", err)
		}
		if len(objects) != 1 {
			return fmt.Errorf(".Spec.IPAM must be a single JSON object, got %d", len(objects))
		}
		if err := validateCniPluginType(".Spec.IPAM", objects[0], supportedIPAMTypes); err != nil {
			return err
		}
	}

	if metaPluginsConfig != "" {
		objects, err := decodeCniConfigObjects(metaPluginsConfig)
		if err != nil {
			return fmt.Errorf(".Spec.MetaPluginsConfig must be a JSON object or a comma-separated list of JSON objects: %w", err)
		}
		for _, object := range objects {
			if err := validateCniPluginType(".Spec.MetaPluginsConfig", object, supportedMetaPluginTypes); err != nil {
				return err
			}
		}
	}

	if capabilities != "" {
		objects, err := decodeCniConfigObjects(capabilities)
		if err != nil {
			return fmt.Errorf(".Spec.Capabilities must be a single JSON object: %w", err)
		}
		if len(objects) != 1 {
			return fmt.Errorf(".Spec.Capabilities must be a single JSON object, got %d", len(objects))
		}
	}

	return nil
}

// validateCniPluginType checks that a CNI configuration object references a
// supported plugin through its "type" key.
func validateCniPluginType(field string, object map[string]interface{}, supported []string) error {
	value, ok := object["type"]
	if !ok {
		return fmt.Errorf("%s must specify a plugin \"type\"", field)
	}

	pluginType, ok := value.(string)
	if !ok {
		return fmt.Errorf("%s plugin \"type\" must be a string", field)
	}
	if !slices.Contains(supported, pluginType) {
		return fmt.Errorf("%s references unsupported plugin type %q, supported types are: %s",
			field, pluginType, strings.Join(supported, ", "))
	}

	return nil
}

// decodeCniConfigObjects parses a CNI configuration string consisting of one or
// more comma-separated JSON objects. Empty input is valid and yields no
// objects. Everything that is not a plain JSON object (arrays, scalars, null),
// and any trailing garbage, is rejected so the string cannot structurally
// escape the position it is spliced into inside the rendered CNI JSON.
func decodeCniConfigObjects(config string) ([]map[string]interface{}, error) {
	rest := strings.TrimSpace(config)
	if rest == "" {
		return nil, nil
	}

	var objects []map[string]interface{}
	for {
		decoder := json.NewDecoder(strings.NewReader(rest))
		object := map[string]interface{}{}
		if err := decoder.Decode(&object); err != nil {
			return nil, err
		}
		if object == nil {
			return nil, fmt.Errorf("JSON object expected, got null")
		}
		objects = append(objects, object)

		remaining := strings.TrimSpace(rest[decoder.InputOffset():])
		if remaining == "" {
			return objects, nil
		}
		if remaining[0] != ',' {
			return nil, fmt.Errorf("unexpected character '%c' after JSON object, expected ','", remaining[0])
		}
		rest = strings.TrimSpace(remaining[1:])
		if rest == "" {
			return nil, fmt.Errorf("trailing comma")
		}
	}
}
