// SPDX-License-Identifier: AGPL-3.0-only

package oci

import (
	"flag"
	"testing"

	"github.com/go-kit/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func TestConfig_RegisterFlags(t *testing.T) {
	var cfg Config
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	cfg.RegisterFlagsWithPrefix("blocks-storage.", fs)

	require.NoError(t, fs.Parse([]string{
		"-blocks-storage.oci.bucket-name=blocks",
		"-blocks-storage.oci.region=us-sanjose-1",
		"-blocks-storage.oci.namespace=tnoff",
	}))

	assert.Equal(t, Config{Provider: ProviderResourcePrincipal, BucketName: "blocks", Region: "us-sanjose-1", Namespace: "tnoff"}, cfg)
}

func TestConfig_YAML(t *testing.T) {
	var cfg Config
	require.NoError(t, yaml.Unmarshal([]byte(`
provider: resource-principal
bucket_name: blocks
region: us-sanjose-1
namespace: tnoff
`), &cfg))

	assert.Equal(t, Config{Provider: ProviderResourcePrincipal, BucketName: "blocks", Region: "us-sanjose-1", Namespace: "tnoff"}, cfg)
	assert.NoError(t, cfg.Validate())
}

func TestConfig_Validate(t *testing.T) {
	for name, tc := range map[string]struct {
		cfg      Config
		expected error
	}{
		"resource principal":          {cfg: Config{Provider: ProviderResourcePrincipal, BucketName: "b"}},
		"default":                     {cfg: Config{Provider: ProviderDefault, BucketName: "b"}},
		"instance principal":          {cfg: Config{Provider: ProviderInstancePrincipal, BucketName: "b"}},
		"oke workload identity":       {cfg: Config{Provider: ProviderOKEWorkloadIdentity, BucketName: "b"}},
		"missing bucket name":         {cfg: Config{Provider: ProviderResourcePrincipal}}, // checked when a client is created
		"unsupported provider":        {cfg: Config{Provider: "raw", BucketName: "b"}, expected: ErrUnsupportedProvider},
		"empty provider":              {cfg: Config{BucketName: "b"}, expected: ErrUnsupportedProvider},
		"unknown provider, no bucket": {cfg: Config{Provider: "nope"}, expected: ErrUnsupportedProvider},
	} {
		t.Run(name, func(t *testing.T) {
			assert.ErrorIs(t, tc.cfg.Validate(), tc.expected)
		})
	}
}

func TestNewBucketClient_UnsupportedProvider(t *testing.T) {
	// The thanos provider rejects the name before it creates any client, so nothing here reaches the network.
	_, err := NewBucketClient(Config{Provider: "bogus", BucketName: "b"}, "test", log.NewNopLogger())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported OCI provider")
}

func TestNewBucketClient_NoBucketName(t *testing.T) {
	_, err := NewBucketClient(Config{Provider: ProviderResourcePrincipal}, "test", log.NewNopLogger())
	assert.ErrorIs(t, err, ErrNoBucketName)
}
