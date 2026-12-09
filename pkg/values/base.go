package values

import (
	"github.com/giantswarm/clustertest/v5/pkg/utils"
	"sigs.k8s.io/yaml"
)

type baseValues struct {
	Global global `json:"global" yaml:"global"`
}

type global struct {
	Metadata metadata       `json:"metadata" yaml:"metadata"`
	Apps     map[string]any `json:"apps" yaml:"apps"`
}

type metadata struct {
	Labels map[string]string `json:"labels" yaml:"labels"`
}

// BuildBaseValues generates a base set of cluster values that are relevant for all test clusters
func BuildBaseValues() string {
	v := baseValues{
		Global: global{
			Metadata: metadata{
				Labels: utils.GetBaseLabels(),
			},
		},
	}

	v.Global.Metadata.Labels["monitoring.giantswarm.io/prometheus-volume-size"] = "small"

	// Hubble flow metrics name the workloads that network policies deny.
	v.Global.Apps = map[string]any{
		"cilium": map[string]any{
			"values": map[string]any{
				"hubble": map[string]any{
					"metrics": map[string]any{
						"enabled": []string{
							hubbleMetricContext("drop"),
							hubbleMetricContext("policy"),
						},
					},
				},
			},
		},
		"ciliumServiceMonitors": map[string]any{
			"values": map[string]any{
				"hubbleMetrics": map[string]any{
					"enabled": true,
				},
			},
		},
	}

	bytes, _ := yaml.Marshal(v)
	return string(bytes)
}

func hubbleMetricContext(metric string) string {
	return metric + ":sourceContext=workload-name|reserved-identity;destinationContext=workload-name|reserved-identity;labelsContext=source_namespace,destination_namespace,traffic_direction"
}
