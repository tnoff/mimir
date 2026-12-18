// SPDX-License-Identifier: AGPL-3.0-only

package oci

import (
	"flag"
	"fmt"
	"slices"
	"strings"

	"github.com/pkg/errors"
)

const (
	// ProviderResourcePrincipal signs with the OCI resource principal of the workload. The session token (RPST) and
	// private key are read from the files named by the OCI_RESOURCE_PRINCIPAL_* environment variables, and the token
	// file is re-read as it is replaced, so a sidecar can keep it refreshed.
	ProviderResourcePrincipal = "resource-principal"
	// ProviderDefault uses the OCI SDK's default configuration (the ~/.oci/config file and its environment variables).
	ProviderDefault = "default"
	// ProviderInstancePrincipal signs with the principal of the compute instance the process runs on.
	ProviderInstancePrincipal = "instance-principal"
	// ProviderOKEWorkloadIdentity signs with the OKE workload identity of the pod (needs an enhanced OKE cluster).
	ProviderOKEWorkloadIdentity = "oke-workload-identity"
)

var (
	supportedProviders = []string{ProviderResourcePrincipal, ProviderDefault, ProviderInstancePrincipal, ProviderOKEWorkloadIdentity}

	// ErrUnsupportedProvider is returned for a provider that is not one of the supported values.
	ErrUnsupportedProvider = fmt.Errorf("unsupported OCI provider (supported values: %s)", strings.Join(supportedProviders, ", "))
	// ErrNoBucketName is returned when a bucket client is created with no bucket name.
	ErrNoBucketName = errors.New("the OCI bucket name must be set")
)

// Config holds the config options for an OCI Object Storage backend.
type Config struct {
	Provider   string `yaml:"provider"`
	BucketName string `yaml:"bucket_name"`
	Region     string `yaml:"region"`
	Namespace  string `yaml:"namespace"`
}

// RegisterFlags registers the flags for OCI Object Storage.
func (cfg *Config) RegisterFlags(f *flag.FlagSet) {
	cfg.RegisterFlagsWithPrefix("", f)
}

// RegisterFlagsWithPrefix registers the flags for OCI Object Storage with the provided prefix.
func (cfg *Config) RegisterFlagsWithPrefix(prefix string, f *flag.FlagSet) {
	f.StringVar(&cfg.Provider, prefix+"oci.provider", ProviderResourcePrincipal, fmt.Sprintf("How requests to OCI Object Storage are authenticated. Supported values are: %s.", strings.Join(supportedProviders, ", ")))
	f.StringVar(&cfg.BucketName, prefix+"oci.bucket-name", "", "OCI Object Storage bucket name.")
	f.StringVar(&cfg.Region, prefix+"oci.region", "", "OCI region of the bucket, for example us-ashburn-1. With the resource-principal provider it overrides OCI_RESOURCE_PRINCIPAL_REGION, which is otherwise required.")
	f.StringVar(&cfg.Namespace, prefix+"oci.namespace", "", "OCI Object Storage namespace of the tenancy. When empty it is looked up on start, which needs a permission (read objectstorage-namespaces) that a policy scoped to one bucket does not grant, so set it in that case.")
}

// Validate checks the config.
func (cfg *Config) Validate() error {
	if !slices.Contains(supportedProviders, cfg.Provider) {
		return ErrUnsupportedProvider
	}
	// The bucket name is not checked here: Mimir validates every storage block (alertmanager included) whether or
	// not the component runs, so a name required here would force a bucket for storage that is never used. The
	// check is in NewBucketClient, which only runs for the storage a component actually opens.
	return nil
}
