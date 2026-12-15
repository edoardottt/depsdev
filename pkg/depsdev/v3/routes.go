/*

depsdev - CLI client for deps.dev API.
Free access to dependencies, licenses, advisories, and other critical health and security signals for open source package versions.


@author: edoardottt, https://edoardottt.com/

@repository: https://github.com/edoardottt/depsdev

@license: https://github.com/edoardottt/depsdev/blob/main/LICENSE

*/

package depsdev

const (
	// API base path.
	V3BasePath = `https://api.deps.dev/v3`

	// API routes.
	GetPackagePath              = `/systems/%s/packages/%s`
	GetPackageDownloadStatsPath = `/systems/%s/packages/%s:downloadStats`
	GetVersionPath              = `/systems/%s/packages/%s/versions/%s`
	GetDependenciesPath         = `/systems/%s/packages/%s/versions/%s:dependencies`
	GetProjectPath              = `/projects/%s`
	GetAdvisoryPath             = `/advisories/%s`
	// GetFindingsPath               = `/systems/%s/packages/%s:findings`.
	// GetFindingsVersionPath        = `/systems/%s/packages/%s/versions/%s:findings`.
	QueryPath                     = `/query`
	GetRequirementsPath           = `/systems/%s/packages/%s/versions/%s:requirements`
	GetProjectPackageVersionsPath = `/projects/%s:packageversions`
)
