package vcluster

import (
	"testing"
)

func TestNewClusterApp(t *testing.T) {
	cluster := (&ClusterBuilder{}).NewClusterApp("test-cluster", "test-org", []string{"global:\n  foo: bar\n"})

	if cluster.Provider != Provider {
		t.Errorf("expected provider %q, got %q", Provider, cluster.Provider)
	}
	if cluster.Organization == nil || cluster.Organization.Name != "test-org" {
		t.Errorf("expected org %q, got %v", "test-org", cluster.Organization)
	}
	if cluster.GetNamespace() != "org-test-org" {
		t.Errorf("expected namespace %q, got %q", "org-test-org", cluster.GetNamespace())
	}
	if cluster.Release.Version != "" || cluster.Release.Commit != "" {
		t.Errorf("expected no release, got %v", cluster.Release)
	}
	if cluster.ClusterApp == nil {
		t.Fatal("expected ClusterApp to be set")
	}
	if cluster.ClusterApp.AppName != ChartName || cluster.ClusterApp.Version != ChartVersion {
		t.Errorf("expected chart %s@%s, got %s@%s", ChartName, ChartVersion, cluster.ClusterApp.AppName, cluster.ClusterApp.Version)
	}
	if cluster.ClusterApp.InstallName != "test-cluster" {
		t.Errorf("expected install name %q, got %q", "test-cluster", cluster.ClusterApp.InstallName)
	}
	if cluster.ClusterApp.Values != "\n" {
		t.Errorf("expected cluster values overrides to be ignored, got %q", cluster.ClusterApp.Values)
	}
}

func TestNewClusterApp_RandomNames(t *testing.T) {
	cluster := (&ClusterBuilder{}).NewClusterApp("", "", nil)

	if cluster.Name == "" || cluster.Organization.Name == "" {
		t.Errorf("expected generated names, got cluster %q and org %q", cluster.Name, cluster.Organization.Name)
	}
}

func TestReadyChecks(t *testing.T) {
	checks := (&ClusterBuilder{}).ReadyChecks()
	if checks == nil || len(checks) != 0 {
		t.Errorf("expected an empty, non-nil list of checks, got %v", checks)
	}
}
