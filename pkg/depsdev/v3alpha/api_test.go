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
	"log"
	"net/http"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/edoardottt/depsdev/pkg/client"
	def "github.com/edoardottt/depsdev/pkg/depsdev/definitions"
	depsdev "github.com/edoardottt/depsdev/pkg/depsdev/v3alpha"
	"github.com/edoardottt/depsdev/pkg/input"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	api = depsdev.NewV3AlphaAPI()
)

func TestGetPackage(t *testing.T) {
	result := `{
	"packageKey":{
		"system":"NPM",
		"name":"defangjs"
	},
	"purl":"pkg:npm/defangjs",
	"versions":[
		{
			"versionKey":{
				"system":"NPM",
				"name":"defangjs",
				"version":"1.0.0"
			},
			"purl":"pkg:npm/defangjs@1.0.0",
			"publishedAt":"2022-03-10T19:53:06Z",
			"isDefault":false,
			"isDeprecated":false
		},
		{
			"versionKey":{
				"system":"NPM",
				"name":"defangjs",
				"version":"1.0.1"
			},
			"purl":"pkg:npm/defangjs@1.0.1",
			"publishedAt":"2022-03-11T13:44:30Z",
			"isDefault":false,
			"isDeprecated":false
		},
		{
			"versionKey":{
				"system":"NPM",
				"name":"defangjs",
				"version":"1.0.2"
			},
			"purl":"pkg:npm/defangjs@1.0.2",
			"publishedAt":"2022-03-11T13:52:09Z",
			"isDefault":false,
			"isDeprecated":false
		},
		{
			"versionKey":{
				"system":"NPM",
				"name":"defangjs",
				"version":"1.0.3"
			},
			"purl":"pkg:npm/defangjs@1.0.3",
			"publishedAt":"2022-03-12T15:41:16Z",
			"isDefault":false,
			"isDeprecated":false
		},
		{
			"versionKey":{
				"system":"NPM",
				"name":"defangjs",
				"version":"1.0.4"
			},
			"purl":"pkg:npm/defangjs@1.0.4",
			"publishedAt":"2022-03-17T18:13:31Z",
			"isDefault":false,
			"isDeprecated":false
		},
		{
			"versionKey":{
				"system":"NPM",
				"name":"defangjs",
				"version":"1.0.5"
			},
			"purl":"pkg:npm/defangjs@1.0.5",
			"publishedAt":"2022-05-07T13:17:15Z",
			"isDefault":false,
			"isDeprecated":false
		},
		{
			"versionKey":{
				"system":"NPM",
				"name":"defangjs",
				"version":"1.0.6"
			},
			"purl":"pkg:npm/defangjs@1.0.6",
			"publishedAt":"2022-09-17T12:46:20Z",
			"isDefault":false,
			"isDeprecated":false
		},
		{
			"versionKey":{
				"system":"NPM",
				"name":"defangjs",
				"version":"1.0.7"
			},
			"purl":"pkg:npm/defangjs@1.0.7",
			"publishedAt":"2023-05-16T09:48:31Z",
			"isDefault":true,
			"isDeprecated":false
		}
	]
}`

	t.Run("GetPackage npm defangjs", func(t *testing.T) {
		got, err := api.GetPackage("npm", "defangjs")
		require.Nil(t, err)

		var d def.Package

		if err := json.Unmarshal([]byte(result), &d); err != nil {
			log.Fatal(err)
		}

		require.Equal(t, d, got)
	})
}

func TestGetPackageDownloadStats(t *testing.T) {
	// no checking of the actual counts, nor of which counts are set besides the one asserted,
	// because they change over time (the docs list the registries reporting each count as "currently").
	// we just ensure the call to the API and unmarshaling of the response works properly
	t.Run("GetPackageDownloadStats cargo serde", func(t *testing.T) {
		got, err := api.GetPackageDownloadStats("cargo", "serde")
		require.Nil(t, err)

		require.Equal(t, def.PackageKey{System: "CARGO", Name: "serde"}, got.PackageKey)
		assert.False(t, got.Observed.IsZero())

		total, err := strconv.ParseInt(got.TotalDownloads, 10, 64)
		require.NoError(t, err)
		assert.Positive(t, total)
	})

	t.Run("GetPackageDownloadStats pypi requests", func(t *testing.T) {
		got, err := api.GetPackageDownloadStats("pypi", "requests")
		require.Nil(t, err)

		require.Equal(t, def.PackageKey{System: "PYPI", Name: "requests"}, got.PackageKey)
		assert.False(t, got.Observed.IsZero())

		recent, err := strconv.ParseInt(got.Downloads30Days, 10, 64)
		require.NoError(t, err)
		assert.Positive(t, recent)
	})

	t.Run("GetPackageDownloadStats not found", func(t *testing.T) {
		_, err := api.GetPackageDownloadStats("cargo", "depsdev-this-package-does-not-exist")

		var apiError *client.ErrorResponse

		require.ErrorAs(t, err, &apiError)
		require.Equal(t, http.StatusNotFound, apiError.StatusCode)
	})

	t.Run("GetPackageDownloadStats invalid package manager", func(t *testing.T) {
		_, err := api.GetPackageDownloadStats("invalid", "serde")
		require.ErrorIs(t, err, input.ErrInvalidPackageManager)
	})
}

func TestGetVersion(t *testing.T) {
	result := `{
  "versionKey": {
    "system": "NPM",
    "name": "defangjs",
    "version": "1.0.7"
  },
  "publishedAt": "2023-05-16T09:48:31Z",
  "isDefault": true,
  "licenses": [
    "GPL-3.0"
  ],
  "AdvisoryKeys": [],
  "licenseDetails": [
    {
      "license": "GPL-3.0",
      "spdx": "GPL-3.0"
    }
  ],
  "links": [
    {
      "label": "HOMEPAGE",
      "url": "https://github.com/edoardottt/defangjs#readme"
    },
    {
      "label": "ISSUE_TRACKER",
      "url": "https://github.com/edoardottt/defangjs/issues"
    },
    {
      "label": "ORIGIN",
      "url": "https://registry.npmjs.org/defangjs/1.0.7"
    },
    {
      "label": "SOURCE_REPO",
      "url": "git+https://github.com/edoardottt/defangjs.git"
    }
  ],
  "purl": "pkg:npm/defangjs@1.0.7",
  "slsaProvenances": [],
  "attestations": [],
  "registries": [
    "https://registry.npmjs.org/"
  ],
  "relatedProjects": [
    {
      "projectKey": {
        "id": "github.com/edoardottt/defangjs"
      },
      "relationProvenance": "UNVERIFIED_METADATA",
      "relationType": "ISSUE_TRACKER"
    },
    {
      "projectKey": {
        "id": "github.com/edoardottt/defangjs"
      },
      "relationProvenance": "UNVERIFIED_METADATA",
      "relationType": "SOURCE_REPO"
    }
  ],
  "upstreamIdentifiers": [
    {
      "packageName": "defangjs",
      "versionString": "1.0.7",
      "source": "NPM_NPMJS_ORG"
    }
  ],
  "cooldown": {
    "end": "2023-05-31T09:48:31Z"
  },
  "projectStatus": {}
}`

	t.Run("GetVersion npm defangjs 1.0.7", func(t *testing.T) {
		got, err := api.GetVersion("npm", "defangjs", "1.0.7")
		require.Nil(t, err)

		var v def.Version

		if err := json.Unmarshal([]byte(result), &v); err != nil {
			log.Fatal(err)
		}

		require.Equal(t, v, got)
	})
}

func TestGetRequirements(t *testing.T) {
	result := `{
		"npm": {
		  "dependencies": {
			"dependencies": [
			  {
				"name": "fast-redact",
				"requirement": "^3.0.0"
			  },
			  {
				"name": "fast-safe-stringify",
				"requirement": "^2.0.8"
			  },
			  {
				"name": "flatstr",
				"requirement": "^1.0.12"
			  },
			  {
				"name": "pino-std-serializers",
				"requirement": "^3.1.0"
			  },
			  {
				"name": "process-warning",
				"requirement": "^1.0.0"
			  },
			  {
				"name": "quick-format-unescaped",
				"requirement": "^4.0.3"
			  },
			  {
				"name": "sonic-boom",
				"requirement": "^1.0.2"
			  }
			],
			"devDependencies": [
			  {
				"name": "airtap",
				"requirement": "4.0.3"
			  },
			  {
				"name": "benchmark",
				"requirement": "^2.1.4"
			  },
			  {
				"name": "bole",
				"requirement": "^4.0.0"
			  },
			  {
				"name": "bunyan",
				"requirement": "^1.8.14"
			  },
			  {
				"name": "docsify-cli",
				"requirement": "^4.4.1"
			  },
			  {
				"name": "eslint",
				"requirement": "^7.17.0"
			  },
			  {
				"name": "eslint-config-standard",
				"requirement": "^16.0.2"
			  },
			  {
				"name": "eslint-plugin-import",
				"requirement": "^2.22.1"
			  },
			  {
				"name": "eslint-plugin-node",
				"requirement": "^11.1.0"
			  },
			  {
				"name": "eslint-plugin-promise",
				"requirement": "^5.1.0"
			  },
			  {
				"name": "execa",
				"requirement": "^5.0.0"
			  },
			  {
				"name": "fastbench",
				"requirement": "^1.0.1"
			  },
			  {
				"name": "flush-write-stream",
				"requirement": "^2.0.0"
			  },
			  {
				"name": "import-fresh",
				"requirement": "^3.2.1"
			  },
			  {
				"name": "log",
				"requirement": "^6.0.0"
			  },
			  {
				"name": "loglevel",
				"requirement": "^1.6.7"
			  },
			  {
				"name": "pino-pretty",
				"requirement": "^5.0.0"
			  },
			  {
				"name": "pre-commit",
				"requirement": "^1.2.2"
			  },
			  {
				"name": "proxyquire",
				"requirement": "^2.1.3"
			  },
			  {
				"name": "pump",
				"requirement": "^3.0.0"
			  },
			  {
				"name": "semver",
				"requirement": "^7.0.0"
			  },
			  {
				"name": "split2",
				"requirement": "^3.1.1"
			  },
			  {
				"name": "steed",
				"requirement": "^1.1.3"
			  },
			  {
				"name": "strip-ansi",
				"requirement": "^6.0.0"
			  },
			  {
				"name": "tap",
				"requirement": "^15.0.1"
			  },
			  {
				"name": "tape",
				"requirement": "^5.0.0"
			  },
			  {
				"name": "through2",
				"requirement": "^4.0.0"
			  },
			  {
				"name": "winston",
				"requirement": "^3.3.3"
			  }
			],
			"optionalDependencies": [],
			"peerDependencies": [],
			"bundleDependencies": [],
			"PeerDependencyMetadata": []
		  },
		  "Bundled": [],
		  "CPU": [],
		  "OS": []
		}
	  }`

	t.Run("GetRequirements npm pino 6.14.0", func(t *testing.T) {
		got, err := api.GetRequirements("npm", "pino", "6.14.0")
		require.Nil(t, err)

		var r def.Requirements

		if err := json.Unmarshal([]byte(result), &r); err != nil {
			log.Fatal(err)
		}

		require.Equal(t, r, got)
	})

	t.Run("GetRequirements go github.com/spf13/cobra v1.10.2", func(t *testing.T) {
		got, err := api.GetRequirements("go", "github.com/spf13/cobra", "v1.10.2")
		require.Nil(t, err)

		assert.NotEmpty(t, got.Go.DirectDependencies)
	})

	t.Run("GetRequirements pypi requests 2.31.0", func(t *testing.T) {
		got, err := api.GetRequirements("pypi", "requests", "2.31.0")
		require.Nil(t, err)

		assert.NotEmpty(t, got.Pypi.Dependencies)
	})

	t.Run("GetRequirements cargo serde 1.0.200", func(t *testing.T) {
		got, err := api.GetRequirements("cargo", "serde", "1.0.200")
		require.Nil(t, err)

		assert.NotEmpty(t, got.Cargo.Dependencies)
	})

	t.Run("GetRequirements maven org.apache.logging.log4j:log4j-core 2.17.1", func(t *testing.T) {
		got, err := api.GetRequirements("maven", "org.apache.logging.log4j:log4j-core", "2.17.1")
		require.Nil(t, err)

		// the dependencies reflect the effective POM: the version of log4j-api
		// is not declared in the version's POM, it is only known once resolved.
		i := slices.IndexFunc(got.Maven.Dependencies, func(d def.MavenDependency) bool {
			return d.ResolvedName == "org.apache.logging.log4j:log4j-api"
		})
		require.NotEqual(t, -1, i)
		assert.Equal(t, "2.17.1", got.Maven.Dependencies[i].ResolvedVersion)
		assert.Equal(t, "false", got.Maven.Dependencies[i].ResolvedOptional)
		assert.NotEmpty(t, got.Maven.DependencyManagement)
	})
}

func TestGetDependencies(t *testing.T) {
	result := `{
		"nodes": [
		  {
			"versionKey": {
			  "system": "NPM",
			  "name": "pino",
			  "version": "6.14.0"
			},
			"relation": "SELF",
			"errors": []
		  },
		  {
			"versionKey": {
			  "system": "NPM",
			  "name": "atomic-sleep",
			  "version": "1.0.0"
			},
			"relation": "INDIRECT",
			"errors": []
		  },
		  {
			"versionKey": {
			  "system": "NPM",
			  "name": "fast-redact",
			  "version": "3.5.0"
			},
			"relation": "DIRECT",
			"errors": []
		  },
		  {
			"versionKey": {
			  "system": "NPM",
			  "name": "fast-safe-stringify",
			  "version": "2.1.1"
			},
			"relation": "DIRECT",
			"errors": []
		  },
		  {
			"versionKey": {
			  "system": "NPM",
			  "name": "flatstr",
			  "version": "1.0.12"
			},
			"relation": "DIRECT",
			"errors": []
		  },
		  {
			"versionKey": {
			  "system": "NPM",
			  "name": "pino-std-serializers",
			  "version": "3.2.0"
			},
			"relation": "DIRECT",
			"errors": []
		  },
		  {
			"versionKey": {
			  "system": "NPM",
			  "name": "process-warning",
			  "version": "1.0.0"
			},
			"relation": "DIRECT",
			"errors": []
		  },
		  {
			"versionKey": {
			  "system": "NPM",
			  "name": "quick-format-unescaped",
			  "version": "4.0.4"
			},
			"relation": "DIRECT",
			"errors": []
		  },
		  {
			"versionKey": {
			  "system": "NPM",
			  "name": "sonic-boom",
			  "version": "1.4.1"
			},
			"relation": "DIRECT",
			"errors": []
		  }
		],
		"edges": [
		  {
			"toNode": 2,
			"requirement": "^3.0.0"
		  },
		  {
			"toNode": 3,
			"requirement": "^2.0.8"
		  },
		  {
			"toNode": 4,
			"requirement": "^1.0.12"
		  },
		  {
			"toNode": 5,
			"requirement": "^3.1.0"
		  },
		  {
			"toNode": 6,
			"requirement": "^1.0.0"
		  },
		  {
			"toNode": 7,
			"requirement": "^4.0.3"
		  },
		  {
			"toNode": 8,
			"requirement": "^1.0.2"
		  },
		  {
			"fromNode": 8,
			"toNode": 1,
			"requirement": "^1.0.0"
		  },
		  {
			"fromNode": 8,
			"toNode": 4,
			"requirement": "^1.0.12"
		  }
		]
	  }`

	t.Run("GetDependencies npm pino 6.14.0", func(t *testing.T) {
		got, err := api.GetDependencies("npm", "pino", "6.14.0")
		require.Nil(t, err)

		var d def.Dependencies

		if err := json.Unmarshal([]byte(result), &d); err != nil {
			log.Fatal(err)
		}

		require.Equal(t, d, got)
	})
}

func TestGetDependents(t *testing.T) {
	t.Run("GetDependents npm pino 9.0.0", func(t *testing.T) {
		got, err := api.GetDependents("npm", "pino", "9.0.0")
		require.Nil(t, err)

		require.GreaterOrEqual(t, got.DependentCount, 0)
		require.GreaterOrEqual(t, got.DirectDependentCount, 0)
		require.GreaterOrEqual(t, got.IndirectDependentCount, 0)
	})
}

func TestGetProject(t *testing.T) {
	t.Run("GetProject npm defangjs", func(t *testing.T) {
		got, err := api.GetProject("github.com/edoardottt/defangjs")
		require.Nil(t, err)

		// no checking of the actual value because they can change over time
		// we just ensure the call to the API and unmarshaling of the response works properly
		assert.NotEmpty(t, got)
	})
}

func TestGetProjectPackageVersions(t *testing.T) {
	t.Run("GetProjectPackageVersions npm defangjs", func(t *testing.T) {
		got, err := api.GetProjectPackageVersions("github.com/edoardottt/defangjs")
		require.Nil(t, err)

		// no checking of the actual value because they can change over time
		// we just ensure the call to the API and unmarshaling of the response works properly
		require.NotEmpty(t, got.Versions)
		assert.NotEmpty(t, got.Versions[0].RelationType)
		assert.NotEmpty(t, got.Versions[0].RelationProvenance)
	})
}

func TestGetAdvisory(t *testing.T) {
	result := `{
		"advisoryKey": {
		  "id": "GHSA-jfh8-c2jp-5v3q"
		},
		"url": "https://osv.dev/vulnerability/GHSA-jfh8-c2jp-5v3q",
		"title": "Remote code injection in Log4j",
		"aliases": [
		  "CVE-2021-44228"
		],
		"cvss3Score": 10,
		"cvss3Vector": "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:C/C:H/I:H/A:H/E:H"
	  }`

	t.Run("GetAdvisory GHSA-jfh8-c2jp-5v3q", func(t *testing.T) {
		got, err := api.GetAdvisory("GHSA-jfh8-c2jp-5v3q")
		require.Nil(t, err)

		var a def.Advisory

		if err := json.Unmarshal([]byte(result), &a); err != nil {
			log.Fatal(err)
		}

		require.Equal(t, a, got)
	})
}

func TestPurlLookup(t *testing.T) {
	t.Run("PurlLookup", func(t *testing.T) {
		result := `{
		"version": {
			"versionKey": {
			"system": "NPM",
			"name": "@colors/colors",
			"version": "1.5.0"
			},
			"purl": "pkg:npm/%40colors/colors@1.5.0",
			"publishedAt": "2022-02-12T07:39:04Z",
			"isDefault": false,
			"isDeprecated": false,
			"licenses": [
			"MIT"
			],
			"licenseDetails": [
			{
				"license": "MIT",
				"spdx": "MIT"
			}
			],
			"advisoryKeys": [],
			"links": [
			{
				"label": "HOMEPAGE",
				"url": "https://github.com/DABH/colors.js"
			},
			{
				"label": "ISSUE_TRACKER",
				"url": "https://github.com/DABH/colors.js/issues"
			},
			{
				"label": "ORIGIN",
				"url": "https://registry.npmjs.org/@colors%2Fcolors/1.5.0"
			},
			{
				"label": "SOURCE_REPO",
				"url": "git+ssh://git@github.com/DABH/colors.js.git"
			}
			],
			"slsaProvenances": [],
			"attestations": [],
			"registries": [
			"https://registry.npmjs.org/"
			],
			"relatedProjects": [
			{
				"projectKey": {
				"id": "github.com/dabh/colors.js"
				},
				"relationProvenance": "UNVERIFIED_METADATA",
				"relationType": "ISSUE_TRACKER"
			},
			{
				"projectKey": {
				"id": "github.com/dabh/colors.js"
				},
				"relationProvenance": "UNVERIFIED_METADATA",
				"relationType": "SOURCE_REPO"
			}
			],
			"upstreamIdentifiers": [
			{
				"packageName": "@colors/colors",
				"versionString": "1.5.0",
				"source": "NPM_NPMJS_ORG"
			}
			],
			"cooldown": {
			"end": "2022-02-27T07:39:04Z"
			}
		}
		}`

		got, err := api.PurlLookup("pkg:npm/%40colors/colors@1.5.0")
		require.Nil(t, err)

		var a def.Purl

		if err := json.Unmarshal([]byte(result), &a); err != nil {
			log.Fatal(err)
		}

		require.Equal(t, a, got)
	})

	t.Run("PurlLookup batch multi pages", func(t *testing.T) {
		const N = 300

		reqs := def.PurlBatchBody{
			Requests:  []def.PurlBatchRequest{},
			PageToken: "",
		}

		projects := make([]def.PurlBatchRequest, 0, N)
		for i := 0; i < N; i++ {
			projects = append(projects, def.PurlBatchRequest{Purl: "pkg:npm/%40colors/colors@1.5.0"})
		}

		reqs.Requests = projects

		iter, err := api.PurlLookupBatch(reqs)

		require.Nil(t, err)
		assert.NotNil(t, iter)

		defer iter.Close()

		results, err := consumeIter(iter)
		require.NoError(t, err)

		assert.Equal(t, N, len(results))
	})
}

func TestGetVersionBatch(t *testing.T) {
	t.Run("GetVersion batch", func(t *testing.T) {
		iter, err := api.GetVersionBatch(def.VersionBatchBody{
			Requests: []def.VersionBatchRequest{
				{
					VersionKey: def.VersionKey{
						System:  "NPM",
						Name:    "@colors/colors",
						Version: "1.5.0",
					},
				},
				{
					VersionKey: def.VersionKey{
						System:  "NPM",
						Name:    "defangjs",
						Version: "1.0.7",
					},
				},
			},
			PageToken: "",
		})

		require.Nil(t, err)
		assert.NotNil(t, iter)

		defer iter.Close()

		expected := []def.Version{
			{
				VersionKey: def.VersionKey{
					System:  "NPM",
					Name:    "@colors/colors",
					Version: "1.5.0",
				},
				IsDefault: false,
				Licenses:  []string{"MIT"},
				LicenseDetails: []def.LicenseDetail{
					{
						License: "MIT",
						Spdx:    "MIT",
					},
				},
				AdvisoryKeys:   []def.AdvisoryKey{},
				SlsaProvenance: []def.SlsaProvenance{},
				Links: []def.Link{
					{
						Label: "HOMEPAGE",
						URL:   "https://github.com/DABH/colors.js"},
					{
						Label: "ISSUE_TRACKER",
						URL:   "https://github.com/DABH/colors.js/issues",
					},
					{
						Label: "ORIGIN",
						URL:   "https://registry.npmjs.org/@colors%2Fcolors/1.5.0",
					},
					{
						Label: "SOURCE_REPO",
						URL:   "git+ssh://git@github.com/DABH/colors.js.git",
					},
				},
				Purl:         "pkg:npm/%40colors/colors@1.5.0",
				Attestations: []def.Attestation{},
				PublishedAt:  time.Date(2022, time.February, 12, 7, 39, 4, 0, time.UTC),
				Registries:   []string{"https://registry.npmjs.org/"},
				RelatedProjects: []def.RelatedProject{
					{
						ProjectKey:         def.ProjectKey{ID: "github.com/dabh/colors.js"},
						RelationProvenance: "UNVERIFIED_METADATA",
						RelationType:       "ISSUE_TRACKER",
					},
					{
						ProjectKey:         def.ProjectKey{ID: "github.com/dabh/colors.js"},
						RelationProvenance: "UNVERIFIED_METADATA",
						RelationType:       "SOURCE_REPO"},
				},
				UpstreamIdentifiers: []def.UpstreamIdentifier{
					{
						PackageName:   "@colors/colors",
						VersionString: "1.5.0",
						Source:        "NPM_NPMJS_ORG",
					},
				},
				Cooldown: def.Cooldown{End: "2022-02-27T07:39:04Z"},
			},
			{
				VersionKey: def.VersionKey{
					System:  "NPM",
					Name:    "defangjs",
					Version: "1.0.7",
				},
				IsDefault: true,
				Licenses:  []string{"GPL-3.0"},
				LicenseDetails: []def.LicenseDetail{
					{
						License: "GPL-3.0",
						Spdx:    "GPL-3.0",
					},
				},
				AdvisoryKeys:   []def.AdvisoryKey{},
				Purl:           "pkg:npm/defangjs@1.0.7",
				SlsaProvenance: []def.SlsaProvenance{},
				Links: []def.Link{
					{
						Label: "HOMEPAGE",
						URL:   "https://github.com/edoardottt/defangjs#readme",
					},
					{

						Label: "ISSUE_TRACKER",
						URL:   "https://github.com/edoardottt/defangjs/issues",
					},
					{

						Label: "ORIGIN",
						URL:   "https://registry.npmjs.org/defangjs/1.0.7",
					},
					{

						Label: "SOURCE_REPO",
						URL:   "git+https://github.com/edoardottt/defangjs.git",
					},
				},
				Attestations: make([]def.Attestation, 0),
				PublishedAt:  time.Date(2023, time.May, 16, 9, 48, 31, 0, time.UTC),
				Registries:   []string{"https://registry.npmjs.org/"},
				RelatedProjects: []def.RelatedProject{
					{
						ProjectKey:         def.ProjectKey{ID: "github.com/edoardottt/defangjs"},
						RelationProvenance: "UNVERIFIED_METADATA",
						RelationType:       "ISSUE_TRACKER",
					},
					{
						ProjectKey:         def.ProjectKey{ID: "github.com/edoardottt/defangjs"},
						RelationProvenance: "UNVERIFIED_METADATA",
						RelationType:       "SOURCE_REPO",
					},
				},
				UpstreamIdentifiers: []def.UpstreamIdentifier{
					{
						PackageName:   "defangjs",
						VersionString: "1.0.7",
						Source:        "NPM_NPMJS_ORG",
					},
				},
				Cooldown: def.Cooldown{End: "2023-05-31T09:48:31Z"},
			},
		}
		results, err := consumeIter(iter)
		require.NoError(t, err)

		assert.Equal(t, expected, results)
	})
}

func TestGetProjectBatch(t *testing.T) {
	t.Run("GetProject batch", func(t *testing.T) {
		iter, err := api.GetProjectBatch(def.ProjectBatchBody{
			Requests: []def.ProjectBatchRequest{
				{
					ProjectKey: def.ProjectKey{
						ID: "github.com/facebook/react",
					},
				},
				{
					ProjectKey: def.ProjectKey{
						ID: "github.com/angular/angular",
					},
				},
			},
			PageToken: "",
		})

		require.Nil(t, err)
		assert.NotNil(t, iter)

		defer iter.Close()

		results, err := consumeIter(iter)
		require.NoError(t, err)

		assert.Equal(t, 2, len(results))
	})

	t.Run("GetProject batch multi pages", func(t *testing.T) {
		const N = 300

		reqs := def.ProjectBatchBody{
			Requests:  []def.ProjectBatchRequest{},
			PageToken: "",
		}

		projects := make([]def.ProjectBatchRequest, 0, N)
		for i := 0; i < N; i++ {
			projects = append(projects, def.ProjectBatchRequest{ProjectKey: def.ProjectKey{ID: "github.com/edoardottt/depsdev"}})
		}

		reqs.Requests = projects

		iter, err := api.GetProjectBatch(reqs)

		require.Nil(t, err)
		assert.NotNil(t, iter)

		defer iter.Close()

		results, err := consumeIter(iter)
		require.NoError(t, err)

		assert.Equal(t, N, len(results))
	})
}
func TestPurlLookupBatch(t *testing.T) {
	t.Run("PurlLookup batch", func(t *testing.T) {
		iter, err := api.PurlLookupBatch((def.PurlBatchBody{
			Requests: []def.PurlBatchRequest{
				{
					Purl: "pkg:npm/%40colors/colors@1.5.0",
				},
				{
					Purl: "pkg:nuget/castle.core@5.1.1",
				},
			},
			PageToken: "",
		}))

		require.Nil(t, err)
		assert.NotNil(t, iter)

		defer iter.Close()

		results, err := consumeIter(iter)
		require.NoError(t, err)

		assert.Equal(t, 2, len(results))
	})

	t.Run("PurlLookup batch multi pages", func(t *testing.T) {
		const N = 300

		reqs := def.PurlBatchBody{
			Requests:  []def.PurlBatchRequest{},
			PageToken: "",
		}

		projects := make([]def.PurlBatchRequest, 0, N)
		for i := 0; i < N; i++ {
			projects = append(projects, def.PurlBatchRequest{Purl: "pkg:npm/%40colors/colors@1.5.0"})
		}

		reqs.Requests = projects

		iter, err := api.PurlLookupBatch(reqs)

		require.Nil(t, err)
		assert.NotNil(t, iter)

		defer iter.Close()

		results, err := consumeIter(iter)
		require.NoError(t, err)

		assert.Equal(t, N, len(results))
	})
}

func TestQuery(t *testing.T) {
	result := `{
		"results": [
			{
			"version": {
				"versionKey": {
				"system": "NPM",
				"name": "defangjs",
				"version": "1.0.7"
				},
				"purl": "pkg:npm/defangjs@1.0.7",
				"publishedAt": "2023-05-16T09:48:31Z",
				"isDefault": true,
				"isDeprecated": false,
				"licenses": [
				"GPL-3.0"
				],
				"licenseDetails": [
				{
					"license": "GPL-3.0",
					"spdx": "GPL-3.0"
				}
				],
				"advisoryKeys": [],
				"links": [
				{
					"label": "HOMEPAGE",
					"url": "https://github.com/edoardottt/defangjs#readme"
				},
				{
					"label": "ISSUE_TRACKER",
					"url": "https://github.com/edoardottt/defangjs/issues"
				},
				{
					"label": "ORIGIN",
					"url": "https://registry.npmjs.org/defangjs/1.0.7"
				},
				{
					"label": "SOURCE_REPO",
					"url": "git+https://github.com/edoardottt/defangjs.git"
				}
				],
				"slsaProvenances": [],
				"attestations": [],
				"registries": [
				"https://registry.npmjs.org/"
				],
				"relatedProjects": [
				{
					"projectKey": {
					"id": "github.com/edoardottt/defangjs"
					},
					"relationProvenance": "UNVERIFIED_METADATA",
					"relationType": "ISSUE_TRACKER"
				},
				{
					"projectKey": {
					"id": "github.com/edoardottt/defangjs"
					},
					"relationProvenance": "UNVERIFIED_METADATA",
					"relationType": "SOURCE_REPO"
				}
				],
				"upstreamIdentifiers": [],
				"cooldown": {"end": "2023-05-31T09:48:31Z"}
			},
			"artifacts": []
			}
		]
		}`

	t.Run("Query versionKey.system=NPM&versionKey.name=defangjs&versionKey.version=1.0.7", func(t *testing.T) {
		got, err := api.Query("versionKey.system=NPM&versionKey.name=defangjs&versionKey.version=1.0.7")
		require.Nil(t, err)

		var a def.Results

		if err := json.Unmarshal([]byte(result), &a); err != nil {
			log.Fatal(err)
		}

		require.Equal(t, a, got)
	})

	t.Run("Query hash.type=SHA1&hash.value=ulXBPXrC%2FUTfnMgHRFVxmjPzdbk%3D", func(t *testing.T) {
		got, err := api.Query("hash.type=SHA1&hash.value=ulXBPXrC%2FUTfnMgHRFVxmjPzdbk%3D")
		require.Nil(t, err)

		require.NotEmpty(t, got.Results)
		assert.NotEmpty(t, got.Results[0].Artifacts)
	})
}

func TestGetFindingsBatch(t *testing.T) {
	t.Run("GetFindings batch package and version", func(t *testing.T) {
		iter, err := api.GetFindingsBatch(def.FindingBatchBody{
			Requests: []def.FindingBatchRequest{
				{
					PackageKey: def.PackageKey{
						System: "NPM",
						Name:   "react",
					},
				},
				{
					VersionKey: def.VersionKey{
						System:  "NPM",
						Name:    "react",
						Version: "18.2.0",
					},
				},
			},
			PageToken: "",
		})

		require.Nil(t, err)
		assert.NotNil(t, iter)

		defer iter.Close()

		results, err := consumeIter(iter)
		require.NoError(t, err)

		require.Equal(t, 2, len(results))
		require.NotNil(t, results[0].PackageKey)
		assert.Equal(t, "react", results[0].PackageKey.Name)
		require.NotNil(t, results[1].VersionKey)
		assert.Equal(t, "18.2.0", results[1].VersionKey.Version)
	})

	t.Run("GetFindings batch invalid package manager", func(t *testing.T) {
		_, err := api.GetFindingsBatch(def.FindingBatchBody{
			Requests: []def.FindingBatchRequest{
				{
					PackageKey: def.PackageKey{
						System: "invalid",
						Name:   "react",
					},
				},
			},
		})

		require.ErrorIs(t, err, input.ErrInvalidPackageManager)
	})
}

func consumeIter[T any](iter *depsdev.Iterator[T]) ([]T, error) {
	l := []T{}

	for iter.Next() {
		v, err := iter.Item()
		if err != nil {
			return nil, err
		}

		l = append(l, v)
	}

	return l, nil
}
