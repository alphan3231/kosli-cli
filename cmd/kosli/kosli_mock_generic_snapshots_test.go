package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"time"

	"github.com/kosli-dev/cli/internal/envreport"
)

func (mock *kosliMock) reportGenericSnapshot(w http.ResponseWriter, r *http.Request) {
	env := mock.findEnvironment(w, r)
	if env == nil {
		return
	}
	artifacts, err := readMockGenericSnapshotArtifacts(r)
	if err != nil {
		mockError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	// A generic report with the same artifact identities as the current
	// snapshot leaves its index unchanged, including after a typed report.
	if n := len(env.snapshots); n > 0 {
		last := env.snapshots[n-1]
		if maps.Equal(mockSnapshotArtifactCounts(last.Artifacts), mockSnapshotArtifactCounts(artifacts)) {
			mockJSON(w, http.StatusOK, last)
			return
		}
	}

	mockJSON(w, http.StatusOK, recordMockSnapshot(env, artifacts))
}

func readMockGenericSnapshotArtifacts(r *http.Request) ([]mockSnapshotArtifact, error) {
	var report envreport.Report
	if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
		return nil, err
	}
	if report.SchemaVersion != "1" || !report.Scope.All {
		return nil, fmt.Errorf("expected a full version 1 snapshot report")
	}

	artifacts := make([]mockSnapshotArtifact, 0, len(report.Claims))
	for _, claim := range report.Claims {
		artifact, err := mockPathSnapshotArtifact(claim)
		if err != nil {
			return nil, err
		}
		artifacts = append(artifacts, artifact)
	}
	return artifacts, nil
}

func mockPathSnapshotArtifact(claim envreport.Claim) (mockSnapshotArtifact, error) {
	workload := claim.Workload
	if claim.Type != "workload.observed" || workload.Kind != "path" {
		return mockSnapshotArtifact{}, fmt.Errorf("expected an observed path workload")
	}
	if len(workload.Components) != 1 || len(workload.Instances) != 1 {
		return mockSnapshotArtifact{}, fmt.Errorf("expected a single component and instance for a path workload")
	}
	artifact := workload.Components[0].Artifact
	if artifact.Fingerprint == nil || !mockSHA256.MatchString(*artifact.Fingerprint) {
		return mockSnapshotArtifact{}, fmt.Errorf("expected a SHA-256 path artifact fingerprint")
	}
	started, err := time.Parse(time.RFC3339, workload.Instances[0].StartedAt)
	if err != nil {
		return mockSnapshotArtifact{}, err
	}
	return mockSnapshotArtifact{
		Name:              artifact.Name,
		Fingerprint:       *artifact.Fingerprint,
		CreationTimestamp: []int64{started.Unix()},
		Annotation:        map[string]int{"now": 1},
	}, nil
}

type mockSnapshotArtifactIdentity struct {
	name        string
	fingerprint string
}

func mockSnapshotArtifactCounts(artifacts []mockSnapshotArtifact) map[mockSnapshotArtifactIdentity]int {
	counts := make(map[mockSnapshotArtifactIdentity]int, len(artifacts))
	for _, artifact := range artifacts {
		counts[mockSnapshotArtifactIdentity{name: artifact.Name, fingerprint: artifact.Fingerprint}]++
	}
	return counts
}
