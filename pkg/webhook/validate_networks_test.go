package webhook

import (
	"testing"

	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	. "github.com/k8snetworkplumbingwg/sriov-network-operator/api/v1"
	"github.com/k8snetworkplumbingwg/sriov-network-operator/controllers"
	"github.com/k8snetworkplumbingwg/sriov-network-operator/pkg/vars"
)

func TestValidate_NetworkNamespace(t *testing.T) {
	defer func(previous string) { vars.Namespace = previous }(vars.Namespace)
	vars.Namespace = "operator-namespace"

	testCases := []struct {
		name       string
		network    controllers.NetworkCRInstance
		shouldFail bool
	}{
		{
			name:       "SriovNetwork in operator namespace with empty NetworkNamespace",
			network:    &SriovNetwork{ObjectMeta: metav1.ObjectMeta{Namespace: "operator-namespace"}, Spec: SriovNetworkSpec{NetworkNamespace: ""}},
			shouldFail: false,
		},
		{
			name:       "SriovNetwork in operator namespace with custom NetworkNamespace",
			network:    &SriovNetwork{ObjectMeta: metav1.ObjectMeta{Namespace: "operator-namespace"}, Spec: SriovNetworkSpec{NetworkNamespace: "xxx"}},
			shouldFail: false,
		},
		{
			name:       "SriovNetwork in custom namespace with empty NetworkNamespace",
			network:    &SriovNetwork{ObjectMeta: metav1.ObjectMeta{Namespace: "xxx"}, Spec: SriovNetworkSpec{NetworkNamespace: ""}},
			shouldFail: false,
		},
		{
			name:       "SriovIBNetwork in operator namespace with empty NetworkNamespace",
			network:    &SriovIBNetwork{ObjectMeta: metav1.ObjectMeta{Namespace: "operator-namespace"}, Spec: SriovIBNetworkSpec{NetworkNamespace: ""}},
			shouldFail: false,
		},
		{
			name:       "SriovIBNetwork in operator namespace with custom NetworkNamespace",
			network:    &SriovIBNetwork{ObjectMeta: metav1.ObjectMeta{Namespace: "operator-namespace"}, Spec: SriovIBNetworkSpec{NetworkNamespace: "xxx"}},
			shouldFail: false,
		},
		{
			name:       "SriovIBNetwork in custom namespace with empty NetworkNamespace",
			network:    &SriovIBNetwork{ObjectMeta: metav1.ObjectMeta{Namespace: "xxx"}, Spec: SriovIBNetworkSpec{NetworkNamespace: ""}},
			shouldFail: false,
		},
		{
			name:       "OVSNetwork in operator namespace with empty NetworkNamespace",
			network:    &OVSNetwork{ObjectMeta: metav1.ObjectMeta{Namespace: "operator-namespace"}, Spec: OVSNetworkSpec{NetworkNamespace: ""}},
			shouldFail: false,
		},
		{
			name:       "OVSNetwork in operator namespace with custom NetworkNamespace",
			network:    &OVSNetwork{ObjectMeta: metav1.ObjectMeta{Namespace: "operator-namespace"}, Spec: OVSNetworkSpec{NetworkNamespace: "xxx"}},
			shouldFail: false,
		},
		{
			name:       "OVSNetwork in custom namespace with empty NetworkNamespace",
			network:    &OVSNetwork{ObjectMeta: metav1.ObjectMeta{Namespace: "xxx"}, Spec: OVSNetworkSpec{NetworkNamespace: ""}},
			shouldFail: false,
		},
		{
			name:       "SriovNetwork in custom namespace with custom NetworkNamespace",
			network:    &SriovNetwork{ObjectMeta: metav1.ObjectMeta{Namespace: "xxx"}, Spec: SriovNetworkSpec{NetworkNamespace: "yyy"}},
			shouldFail: true,
		},
		{
			name:       "SriovIBNetwork in custom namespace with custom NetworkNamespace",
			network:    &SriovIBNetwork{ObjectMeta: metav1.ObjectMeta{Namespace: "xxx"}, Spec: SriovIBNetworkSpec{NetworkNamespace: "yyy"}},
			shouldFail: true,
		},
		{
			name:       "OVSNetwork in custom namespace with custom NetworkNamespace",
			network:    &OVSNetwork{ObjectMeta: metav1.ObjectMeta{Namespace: "xxx"}, Spec: OVSNetworkSpec{NetworkNamespace: "yyy"}},
			shouldFail: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateNetworkNamespace(tc.network)
			if tc.shouldFail && err == nil {
				t.Error("expected error but got none")
			}
			if !tc.shouldFail && err != nil {
				t.Errorf("expected no error but got: %v", err)
			}
		})
	}
}

func TestValidate_Networks_CniConfig(t *testing.T) {
	defer func(previous string) { vars.Namespace = previous }(vars.Namespace)
	vars.Namespace = "operator-namespace"

	testCases := []struct {
		name         string
		ipam         string
		metaPlugins  string
		capabilities string
		shouldFail   bool
	}{
		{
			name: "empty CNI fields",
		},
		{
			name: "host-local IPAM",
			ipam: `{"type":"host-local","subnet":"10.10.10.0/24"}`,
		},
		{
			name: "dhcp IPAM",
			ipam: `{"type":"dhcp"}`,
		},
		{
			name: "whereabouts IPAM",
			ipam: `{"type":"whereabouts","range":"10.10.10.0/24"}`,
		},
		{
			name: "static IPAM",
			ipam: `{"type":"static","addresses":[{"address":"10.10.10.10/24"}]}`,
		},
		{
			name:        "single meta-plugin",
			metaPlugins: `{"type":"vrf","vrfname":"red"}`,
		},
		{
			name:        "multiple meta-plugins",
			metaPlugins: `{"type":"tuning"} , {"type":"bandwidth","egressRate":"100M"}`,
		},
		{
			name:        "rdma meta-plugin",
			metaPlugins: `{"type":"rdma"}`,
		},
		{
			name:         "capabilities",
			capabilities: `{"ips":true,"mac":true}`,
		},
		{
			name:       "unsupported IPAM plugin type",
			ipam:       `{"type":"host-device","deviceID":"0000:03:00.0"}`,
			shouldFail: true,
		},
		{
			name:       "IPAM without type",
			ipam:       `{"subnet":"10.10.10.0/24"}`,
			shouldFail: true,
		},
		{
			name:       "IPAM with non-string type",
			ipam:       `{"type":42}`,
			shouldFail: true,
		},
		{
			name:       "IPAM not JSON",
			ipam:       "host-local",
			shouldFail: true,
		},
		{
			name:       "IPAM with trailing garbage",
			ipam:       `{"type":"host-local"} trailing`,
			shouldFail: true,
		},
		{
			name:       "IPAM trying to escape into a second plugin",
			ipam:       `{"type":"host-local"},{"type":"host-device"}`,
			shouldFail: true,
		},
		{
			name:       "IPAM null",
			ipam:       `null`,
			shouldFail: true,
		},
		{
			name:        "unsupported meta-plugin type",
			metaPlugins: `{"type":"host-device","deviceID":"0000:03:00.0"}`,
			shouldFail:  true,
		},
		{
			name:        "meta-plugin trying to escape into a second plugin",
			metaPlugins: `{"type":"vrf"} , {"type":"host-device"}`,
			shouldFail:  true,
		},
		{
			name:        "meta-plugin without type",
			metaPlugins: `{"vrfname":"red"}`,
			shouldFail:  true,
		},
		{
			name:        "meta-plugins with trailing comma",
			metaPlugins: `{"type":"vrf"},`,
			shouldFail:  true,
		},
		{
			name:         "capabilities not JSON",
			capabilities: "foo",
			shouldFail:   true,
		},
		{
			name:         "capabilities trying to escape into a plugin",
			capabilities: `{"ips":true},{"type":"host-device"}`,
			shouldFail:   true,
		},
		{
			name:         "capabilities array",
			capabilities: `["ips"]`,
			shouldFail:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var networks []controllers.NetworkCRInstance

			sriovNetwork := &SriovNetwork{
				ObjectMeta: metav1.ObjectMeta{Name: "net"},
				Spec:       SriovNetworkSpec{IPAM: tc.ipam, MetaPluginsConfig: tc.metaPlugins, Capabilities: tc.capabilities},
			}
			sriovNetwork.SetNamespace(vars.Namespace)
			networks = append(networks, sriovNetwork)

			ibNetwork := &SriovIBNetwork{
				ObjectMeta: metav1.ObjectMeta{Name: "net"},
				Spec:       SriovIBNetworkSpec{IPAM: tc.ipam, MetaPluginsConfig: tc.metaPlugins, Capabilities: tc.capabilities},
			}
			ibNetwork.SetNamespace(vars.Namespace)
			networks = append(networks, ibNetwork)

			ovsNetwork := &OVSNetwork{
				ObjectMeta: metav1.ObjectMeta{Name: "net"},
				Spec:       OVSNetworkSpec{IPAM: tc.ipam, MetaPluginsConfig: tc.metaPlugins, Capabilities: tc.capabilities},
			}
			ovsNetwork.SetNamespace(vars.Namespace)
			networks = append(networks, ovsNetwork)

			for _, network := range networks {
				var err error

				switch n := network.(type) {
				case *SriovNetwork:
					_, _, err = validateSriovNetwork(n, admissionv1.Create)
				case *SriovIBNetwork:
					_, _, err = validateSriovIBNetwork(n, admissionv1.Create)
				case *OVSNetwork:
					_, _, err = validateOVSNetwork(n, admissionv1.Create)
				}

				if tc.shouldFail && err == nil {
					t.Errorf("expected %s validation to fail", network.GetObjectKind())
				}
				if !tc.shouldFail && err != nil {
					t.Errorf("expected %s validation to succeed, got: %v", network.GetObjectKind(), err)
				}
			}
		})
	}
}

func TestValidate_Networks_Delete(t *testing.T) {
	defer func(previous string) { vars.Namespace = previous }(vars.Namespace)
	vars.Namespace = "operator-namespace"

	// a pre-existing object with now-invalid fields must stay deletable
	sriovNetwork := &SriovNetwork{Spec: SriovNetworkSpec{IPAM: `{"type":"host-device"}`}}
	sriovNetwork.SetNamespace("tenant-namespace")
	if ok, _, err := validateSriovNetwork(sriovNetwork, admissionv1.Delete); err != nil || !ok {
		t.Errorf("expected deletion to be allowed, got ok=%v err=%v", ok, err)
	}

	ibNetwork := &SriovIBNetwork{Spec: SriovIBNetworkSpec{IPAM: `{"type":"host-device"}`}}
	ibNetwork.SetNamespace("tenant-namespace")
	if ok, _, err := validateSriovIBNetwork(ibNetwork, admissionv1.Delete); err != nil || !ok {
		t.Errorf("expected deletion to be allowed, got ok=%v err=%v", ok, err)
	}

	ovsNetwork := &OVSNetwork{Spec: OVSNetworkSpec{IPAM: `{"type":"host-device"}`}}
	ovsNetwork.SetNamespace("tenant-namespace")
	if ok, _, err := validateOVSNetwork(ovsNetwork, admissionv1.Delete); err != nil || !ok {
		t.Errorf("expected deletion to be allowed, got ok=%v err=%v", ok, err)
	}
}
