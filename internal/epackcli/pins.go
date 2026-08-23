// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package epackcli

const (
	pinnedVersion   = "0.3.0"
	pinnedCommit    = "878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8"
	pinnedBuildDate = "unknown"
	pinnedGoVersion = "go1.26.0"
)

func pinnedIdentity(goos, goarch string) (Identity, bool) {
	identity := Identity{
		Version:           pinnedVersion,
		Commit:            pinnedCommit,
		BuildDate:         pinnedBuildDate,
		GoVersion:         pinnedGoVersion,
		OS:                goos,
		Arch:              goarch,
		ComponentsEnabled: false,
	}
	switch goos + "/" + goarch {
	case "darwin/amd64":
		identity.ArtifactSHA256 = "92f055bcdae446e01f383a2eaabc4e691997804573de27508fb3097bea560adf"
		identity.ArtifactSize = 21728176
	case "darwin/arm64":
		identity.ArtifactSHA256 = "6d3456d0052cd944a40a47dc2d400ba720bdd4b7c15ebb97c9d55b46ad5c3903"
		identity.ArtifactSize = 20427650
	case "linux/amd64":
		identity.ArtifactSHA256 = "3fb1170974e730234d2b58fc5ad9041aca0afd2289ab8a5bb1cdae55bca8cfd1"
		identity.ArtifactSize = 21119138
	case "linux/arm64":
		identity.ArtifactSHA256 = "d8c3d1b0083c658b912bd4bcd8a57f08393ede2d01db424e753fac049a5a37c5"
		identity.ArtifactSize = 19726498
	default:
		return Identity{}, false
	}
	return identity, true
}
