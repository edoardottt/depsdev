/*

depsdev - CLI client for deps.dev API.
Free access to dependencies, licenses, advisories, and other critical health and security signals for open source package versions.


@author: edoardottt, https://edoardottt.com/

@repository: https://github.com/edoardottt/depsdev

@license: https://github.com/edoardottt/depsdev/blob/main/LICENSE

*/

package depsdev_test

import (
	"encoding/json"
	"testing"
	"time"

	def "github.com/edoardottt/depsdev/pkg/depsdev/definitions"
	"github.com/stretchr/testify/require"
)

func TestFindingBatchRequestSetsOneKey(t *testing.T) {
	tests := []struct {
		name     string
		request  def.FindingBatchRequest
		expected string
	}{
		{
			name:     "package key",
			request:  def.FindingBatchRequest{PackageKey: def.PackageKey{System: "NPM", Name: "react"}},
			expected: `{"packageKey":{"system":"NPM","name":"react"}}`,
		},
		{
			name:     "version key",
			request:  def.FindingBatchRequest{VersionKey: def.VersionKey{System: "NPM", Name: "react", Version: "18.2.0"}},
			expected: `{"versionKey":{"system":"NPM","name":"react","version":"18.2.0"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.request)
			require.NoError(t, err)
			require.JSONEq(t, tt.expected, string(got))
		})
	}
}

func TestResultsArtifacts(t *testing.T) {
	var r def.Results

	err := json.Unmarshal([]byte(`{"results":[{"version":{},"artifacts":[{"url":"https://example.com/a.jar"}]}]}`), &r)
	require.NoError(t, err)
	require.Equal(t, []def.Artifact{{URL: "https://example.com/a.jar"}}, r.Results[0].Artifacts)
}

func TestPackageVersionsRelation(t *testing.T) {
	var p def.PackageVersions

	err := json.Unmarshal([]byte(`{"versions":[{
		"versionKey":{"system":"GO","name":"github.com/edoardottt/depsdev","version":"v0.2.3"},
		"relationType":"SOURCE_REPO",
		"relationProvenance":"GO_ORIGIN",
		"slsaProvenances":[],
		"attestations":[]
	}]}`), &p)
	require.NoError(t, err)

	require.Equal(t, []def.PackageVersion{{
		VersionKey:         def.VersionKey{System: "GO", Name: "github.com/edoardottt/depsdev", Version: "v0.2.3"},
		RelationType:       "SOURCE_REPO",
		RelationProvenance: "GO_ORIGIN",
		SlsaProvenance:     []def.SlsaProvenance{},
		Attestations:       []def.Attestation{},
	}}, p.Versions)
}

func TestPypiExternalDependencies(t *testing.T) {
	var r def.Requirements

	err := json.Unmarshal([]byte(`{"pypi":{"externalDependencies":[
		{"name":"libpq","versionSpecifier":">=9","environmentMarker":"os_name == \"posix\""}
	]}}`), &r)
	require.NoError(t, err)

	require.Equal(t, []def.PypiExternalDependency{{
		Name:              "libpq",
		VersionSpecifier:  ">=9",
		EnvironmentMarker: `os_name == "posix"`,
	}}, r.Pypi.ExternalDependencies)
}

func TestProjectBatchResponseRequest(t *testing.T) {
	var r def.ProjectBatchResponse

	err := json.Unmarshal([]byte(`{"responses":[{
		"request":{"projectKey":{"id":"github.com/facebook/react"}},
		"project":{"projectKey":{"id":"github.com/facebook/react"}}
	}],"nextPageToken":""}`), &r)
	require.NoError(t, err)
	require.Equal(t, "github.com/facebook/react", r.Responses[0].Request.ProjectKey.ID)
}

func TestVersionIsDeprecatedKey(t *testing.T) {
	got, err := json.Marshal(def.Version{IsDeprecated: true})
	require.NoError(t, err)

	var m map[string]any

	require.NoError(t, json.Unmarshal(got, &m))
	require.Contains(t, m, "isDeprecated")
	require.NotContains(t, m, "IsDeprecated")
}

func TestPackageDownloadStats(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected def.PackageDownloadStats
	}{
		{
			name: "all-time downloads",
			input: `{"packageKey":{"system":"NUGET","name":"newtonsoft.json"},
				"observed":"2026-12-15T08:28:45.804587432Z","totalDownloads":"10038357843"}`,
			expected: def.PackageDownloadStats{
				PackageKey:     def.PackageKey{System: "NUGET", Name: "newtonsoft.json"},
				Observed:       time.Date(2026, time.December, 15, 8, 28, 45, 804587432, time.UTC),
				TotalDownloads: "10038357843",
			},
		},
		{
			name: "downloads over the last 30 days",
			input: `{"packageKey":{"system":"PYPI","name":"requests"},
				"observed":"2026-12-10T05:08:45.973301579Z","downloads30Days":"1510428438"}`,
			expected: def.PackageDownloadStats{
				PackageKey:      def.PackageKey{System: "PYPI", Name: "requests"},
				Observed:        time.Date(2026, time.December, 10, 5, 8, 45, 973301579, time.UTC),
				Downloads30Days: "1510428438",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got def.PackageDownloadStats

			require.NoError(t, json.Unmarshal([]byte(tt.input), &got))
			require.Equal(t, tt.expected, got)
		})
	}
}

func TestPackageDownloadStatsKeys(t *testing.T) {
	got, err := json.Marshal(def.PackageDownloadStats{TotalDownloads: "1", Downloads30Days: "2"})
	require.NoError(t, err)

	var m map[string]any

	require.NoError(t, json.Unmarshal(got, &m))
	require.Equal(t, "1", m["totalDownloads"])
	require.Equal(t, "2", m["downloads30Days"])
	require.Contains(t, m, "observed")
}

func TestMavenResolvedFields(t *testing.T) {
	const dependency = `{"name":"${groupId}:api","version":"${project.version}","scope":"","optional":"",
		"resolvedName":"org.example:api","resolvedVersion":"1.2.3","origin":"management",
		"resolvedScope":"provided","resolvedType":"test-jar","resolvedClassifier":"tests","resolvedOptional":"true"}`

	var r def.Requirements

	err := json.Unmarshal([]byte(`{"maven":{
		"dependencies":[`+dependency+`],
		"dependencyManagement":[`+dependency+`],
		"profiles":[{"id":"p","dependencies":[`+dependency+`],"dependencyManagement":[`+dependency+`]}]
	}}`), &r)
	require.NoError(t, err)

	expected := def.MavenDependency{
		Name:               "${groupId}:api",
		Version:            "${project.version}",
		ResolvedName:       "org.example:api",
		ResolvedVersion:    "1.2.3",
		Origin:             "management",
		ResolvedScope:      "provided",
		ResolvedType:       "test-jar",
		ResolvedClassifier: "tests",
		ResolvedOptional:   "true",
	}

	require.Equal(t, []def.MavenDependency{expected}, r.Maven.Dependencies)
	require.Equal(t, []def.MavenDependency{expected}, r.Maven.DependencyManagement)
	require.Len(t, r.Maven.Profiles, 1)
	require.Equal(t, []def.MavenDependency{expected}, r.Maven.Profiles[0].Dependencies)
	require.Equal(t, []def.MavenDependency{expected}, r.Maven.Profiles[0].DependencyManagement)

	got, err := json.Marshal(expected)
	require.NoError(t, err)
	require.JSONEq(t, `{"name":"${groupId}:api","version":"${project.version}",
		"resolvedName":"org.example:api","resolvedVersion":"1.2.3","origin":"management",
		"resolvedScope":"provided","resolvedType":"test-jar","resolvedClassifier":"tests","resolvedOptional":"true"}`, string(got))
}
