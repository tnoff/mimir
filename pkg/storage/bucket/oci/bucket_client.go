// SPDX-License-Identifier: AGPL-3.0-only

package oci

import (
	"github.com/go-kit/log"
	"github.com/thanos-io/objstore"
	ocistore "github.com/thanos-io/objstore/providers/oci"
	yaml "go.yaml.in/yaml/v3"
)

// NewBucketClient creates a new OCI Object Storage bucket client.
func NewBucketClient(cfg Config, _ string, logger log.Logger) (objstore.Bucket, error) {
	if cfg.BucketName == "" {
		return nil, ErrNoBucketName
	}

	// Hand the thanos provider only the keys that are set: it starts from its own defaults (timeouts, connection
	// pool) and unmarshals the YAML over them, so a fully populated struct would reset those to zero.
	bucketConfig := map[string]string{
		"provider": cfg.Provider,
		"bucket":   cfg.BucketName,
	}
	if cfg.Region != "" {
		bucketConfig["region"] = cfg.Region
	}
	if cfg.Namespace != "" {
		bucketConfig["namespace"] = cfg.Namespace
	}

	serialized, err := yaml.Marshal(bucketConfig)
	if err != nil {
		return nil, err
	}

	return ocistore.NewBucket(logger, serialized, nil)
}
