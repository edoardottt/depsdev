/*

depsdev - CLI client for deps.dev API.
Free access to dependencies, licenses, advisories, and other critical health and security signals for open source package versions.


@author: edoardottt, https://edoardottt.com/

@repository: https://github.com/edoardottt/depsdev

@license: https://github.com/edoardottt/depsdev/blob/main/LICENSE

*/

package depsdev

import "time"

type Package struct {
	PackageKey PackageKey `json:"packageKey,omitempty"`
	Versions   []Version  `json:"versions,omitempty"`
	Purl       string     `json:"purl,omitempty"`
}

type PackageKey struct {
	System string `json:"system,omitempty"`
	Name   string `json:"name,omitempty"`
}

type VersionKey struct {
	System  string `json:"system,omitempty"`
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
}

type SimilarlyNamedPackages struct {
	PackageKey PackageKey `json:"packageKey,omitempty"`
	Packages   []Package  `json:"packages,omitempty"`
}

// PackageDownloadStats holds download statistics for a package, as reported by its upstream registry.
// Which statistics are set depends on the package management system.
// Download counts are 64-bit integers that the API encodes as decimal strings.
type PackageDownloadStats struct {
	// PackageKey may differ from the name in the request, due to canonicalization.
	PackageKey PackageKey `json:"packageKey,omitempty"`
	// Observed is when the download statistics were observed by deps.dev.
	Observed time.Time `json:"observed,omitempty"`
	// TotalDownloads is the all-time number of downloads of the package.
	// Set only for systems whose registries report all-time downloads (currently Cargo, NuGet and RubyGems).
	TotalDownloads string `json:"totalDownloads,omitempty"`
	// Downloads30Days is the number of downloads of the package over the last 30 days
	// (or the last month, depending on the registry).
	// Set only for systems whose registries report recent downloads (currently npm and PyPI).
	Downloads30Days string `json:"downloads30Days,omitempty"`
}
