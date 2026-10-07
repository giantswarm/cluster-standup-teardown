package vcluster

import (
	"github.com/giantswarm/clustertest/v5/pkg/application"
	"github.com/giantswarm/clustertest/v5/pkg/client"
	"github.com/giantswarm/clustertest/v5/pkg/logger"
	"github.com/giantswarm/clustertest/v5/pkg/organization"
	"github.com/giantswarm/clustertest/v5/pkg/utils"
)

const (
	// Provider is the provider name clustertest uses for vcluster based test clusters
	Provider application.Provider = "vcluster"

	// ChartName is the name of the vcluster Helm chart
	ChartName = "vcluster"
	// ChartVersion is the pinned version of the vcluster Helm chart
	ChartVersion = "0.37.2"
)

// ClusterBuilder is the vcluster ClusterBuilder
type ClusterBuilder struct {
	CustomKubeContext string
}

// NewClusterApp builds a new vcluster Cluster.
// The lifecycle of the vcluster is handled by clustertest, so the Cluster has no Release
// and its ClusterApp only references the vcluster chart.
// The provided clusterValuesOverrides are cluster app values and are ignored.
func (c *ClusterBuilder) NewClusterApp(clusterName string, orgName string, clusterValuesOverrides []string) *application.Cluster {
	if clusterName == "" {
		clusterName = utils.GenerateRandomName("t")
	}
	if orgName == "" {
		orgName = utils.GenerateRandomName("t")
	}

	if len(clusterValuesOverrides) > 0 {
		logger.Log("Ignoring cluster values overrides as they are not supported by the vcluster provider")
	}

	org := organization.New(orgName)

	cluster := application.NewClusterApp(clusterName, Provider)
	cluster.ClusterApp = application.New(clusterName, ChartName).WithVersion(ChartVersion)

	return cluster.WithOrg(org)
}

// KubeContext returns the known KubeConfig context that this builder expects
func (c *ClusterBuilder) KubeContext() string {
	if c.CustomKubeContext != "" {
		return c.CustomKubeContext
	}
	return "vcluster"
}

// ReadyChecks returns no extra checks as clustertest already waits for the vcluster to be ready
func (c *ClusterBuilder) ReadyChecks() []func(*client.Client) {
	return []func(*client.Client){}
}
