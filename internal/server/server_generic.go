package server

import (
	"path/filepath"
	"time"

	"github.com/kosli-dev/cli/internal/envreport"
)

// PathsWorkloads re-shapes the typed paths report into workloads, one per named
// path, so the --generic path sends what the same fingerprinting found. A relative
// path is reported from cwd; cwd is passed in, as hostname is, so that is testable.
func PathsWorkloads(spec *PathsSpec, data []*ServerData, hostname, cwd string) []envreport.Workload {
	workloads := []envreport.Workload{}
	for _, fingerprinted := range data {
		observation := pathObservation{
			hostname: hostname,
			cwd:      cwd,
			modified: fingerprinted.CreationTimestamp,
		}
		for name, sha := range fingerprinted.Digests {
			workloads = append(workloads, observation.workload(name, sha, spec.Artifacts[name]))
		}
	}
	return workloads
}

type pathObservation struct {
	hostname string
	cwd      string
	modified int64
}

// A spec can name one path twice with different excludes, so the workload ID
// uses the name.
func (o pathObservation) workload(name, sha string, pathSpec ArtifactPathSpec) envreport.Workload {
	path := pathSpec.Path
	if !filepath.IsAbs(path) {
		path = filepath.Join(o.cwd, path)
	}
	return envreport.Workload{
		ID:   o.hostname + ":" + name,
		Name: name,
		Kind: "path",
		Metadata: map[string]any{
			"file.path":          path,
			"kosli.path.exclude": append([]string{}, pathSpec.Exclude...),
		},
		Components: []envreport.Component{{
			Name:     name,
			Artifact: envreport.Artifact{Name: name, Fingerprint: &sha},
		}},
		Instances: []envreport.Instance{{StartedAt: envreport.UTCTime(time.Unix(o.modified, 0))}},
	}
}
