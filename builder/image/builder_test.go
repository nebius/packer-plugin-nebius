package image

import (
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hcldec"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/packer-plugin-nebius/builder/common"
	"github.com/hashicorp/packer-plugin-sdk/rpc"
	"github.com/hashicorp/packer-plugin-sdk/template/config"
)

func TestNetworkParsing(t *testing.T) {
	wireSpec, err := rpc.ToProto(new(Builder).ConfigSpec())
	if err != nil {
		t.Fatal(err)
	}
	spec, err := wireSpec.FromProto()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		source  string
		want    common.NetworkConfig
		wantErr string
	}{
		{name: "omitted network"},
		{name: "empty network", source: `network {}`},
		{
			name: "all network fields",
			source: `network {
				subnet_id = "subnet-id"
				associate_public_ip_address = true
				public_allocation_id = "allocation-id"
				security_groups = [{ id = "sg-first" }, { id = "sg-second" }]
			}`,
			want: common.NetworkConfig{
				SubnetID:                 "subnet-id",
				AssociatePublicIpAddress: true,
				PublicAllocationID:       "allocation-id",
				SecurityGroups:           []common.SecurityGroupConfig{{ID: "sg-first"}, {ID: "sg-second"}},
			},
		},
		{
			name:   "automatic public IP",
			source: `network { associate_public_ip_address = true }`,
			want:   common.NetworkConfig{AssociatePublicIpAddress: true},
		},
		{
			name:   "preallocated public IP",
			source: `network { public_allocation_id = "allocation-id" }`,
			want:   common.NetworkConfig{PublicAllocationID: "allocation-id"},
		},
		{
			name:   "empty security groups",
			source: `network { security_groups = [] }`,
			want:   common.NetworkConfig{SecurityGroups: []common.SecurityGroupConfig{}},
		},
		{
			name:    "missing security group ID",
			source:  `network { security_groups = [{ id = "sg-first" }, {}] }`,
			wantErr: "network.security_groups[1].id is required",
		},
		{
			name:    "security group given as a string",
			source:  `network { security_groups = ["sg-first"] }`,
			wantErr: "map of string required",
		},
		{
			name:    "invalid public IP flag",
			source:  `network { associate_public_ip_address = "sometimes" }`,
			wantErr: "a bool is required",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseNetwork(spec, tc.source)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("got error %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("decoded network = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func parseNetwork(spec hcldec.Spec, source string) (common.NetworkConfig, error) {
	file, diags := hclsyntax.ParseConfig([]byte(source), "test.pkr.hcl", hcl.InitialPos)
	if diags.HasErrors() || file == nil {
		return common.NetworkConfig{}, diags
	}
	value, diags := hcldec.Decode(file.Body, spec, nil)
	if diags.HasErrors() {
		return common.NetworkConfig{}, diags
	}
	var cfg Config
	if err := config.Decode(&cfg, &config.DecodeOpts{PluginType: BuilderId}, value); err != nil {
		return common.NetworkConfig{}, err
	}
	return cfg.NetworkConfig, cfg.NetworkConfig.Validate()
}
