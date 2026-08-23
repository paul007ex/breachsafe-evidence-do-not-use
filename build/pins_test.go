// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package build

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

const (
	epackCommit     = "878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8"
	specCommit      = "9b44a84b5fbf23103e0240e148f5678667aa2613"
	coreLockSHA256  = "bf45d030bb177eb70f18a2a7df3f6b1928b8d8546f82822faf4a27305ff37e12"
	specLockSHA256  = "012dc9c7365b35720e105ac69acf35794d6f8b51778a70caca1b5f764d7ff724"
	allowlistSHA256 = "ce25521aa8499cdc060e989e811017ab134b425959883119da829ef993f03660"
)

type coreLock struct {
	SchemaVersion int    `json:"schema_version"`
	Name          string `json:"name"`
	Version       string `json:"version"`
	Tag           string `json:"tag"`
	Source        struct {
		Repository string `json:"repository"`
		Commit     string `json:"commit"`
		License    string `json:"license"`
	} `json:"source"`
	Release struct {
		PageURL         string      `json:"page_url"`
		AssetBaseURL    string      `json:"asset_base_url"`
		PublishedAt     string      `json:"published_at"`
		GitHubImmutable bool        `json:"github_immutable"`
		Checksums       lockedAsset `json:"checksums"`
	} `json:"release"`
	ExpectedVersion struct {
		Version           string `json:"version"`
		Commit            string `json:"commit"`
		GoVersion         string `json:"go_version"`
		BuildDate         string `json:"build_date"`
		ComponentsEnabled bool   `json:"components_enabled"`
	} `json:"expected_version"`
	SLSA struct {
		VerifierVersion string `json:"verifier_version"`
		SourceURI       string `json:"source_uri"`
		SourceTag       string `json:"source_tag"`
		BuilderID       string `json:"builder_id"`
	} `json:"slsa"`
	EvidencePackSpecCommit string         `json:"evidence_pack_spec_commit"`
	Licenses               []lockedAsset  `json:"licenses"`
	Artifacts              []coreArtifact `json:"artifacts"`
}

type lockedAsset struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	URL    string `json:"url,omitempty"`
	SHA256 string `json:"sha256"`
}

type coreArtifact struct {
	GOOS             string `json:"goos"`
	GOARCH           string `json:"goarch"`
	Name             string `json:"name"`
	Size             int64  `json:"size"`
	SHA256           string `json:"sha256"`
	ProvenanceName   string `json:"provenance_name"`
	ProvenanceSize   int64  `json:"provenance_size"`
	ProvenanceSHA256 string `json:"provenance_sha256"`
}

type snapshotLock struct {
	SchemaVersion       int    `json:"schema_version"`
	Repository          string `json:"repository"`
	Commit              string `json:"commit"`
	RepositoryTreeSHA1  string `json:"repository_tree_sha1"`
	Status              string `json:"status"`
	ManifestSpecVersion string `json:"manifest_spec_version"`
	License             string `json:"license"`
	Specification       struct {
		TreeSHA1  string `json:"tree_sha1"`
		FileCount int    `json:"file_count"`
	} `json:"specification"`
	Vectors struct {
		Version            string `json:"version"`
		TreeSHA1           string `json:"tree_sha1"`
		FileCount          int    `json:"file_count"`
		Allowlist          string `json:"allowlist"`
		AllowlistFileCount int    `json:"allowlist_file_count"`
		AllowlistSHA256    string `json:"allowlist_sha256"`
		RecordedResults    struct {
			Passed                     int `json:"passed"`
			Skipped                    int `json:"skipped"`
			Failed                     int `json:"failed"`
			Total                      int `json:"total"`
			OrdinaryRunSkippedTopLevel int `json:"ordinary_run_skipped_top_level"`
		} `json:"recorded_results"`
	} `json:"vectors"`
	Qualifications []string `json:"qualifications"`
}

func TestCoreLockIsExactAndComplete(t *testing.T) {
	t.Parallel()

	contents := readFile(t, "epack-core.lock.json")
	assertSHA256(t, "epack-core.lock.json", contents, coreLockSHA256)
	lock := decodeJSON[coreLock](t, contents)

	if lock.SchemaVersion != 1 || lock.Name != "epack-core" || lock.Version != "0.3.0" || lock.Tag != "v0.3.0" ||
		lock.Source.Repository != "https://github.com/locktivity/epack" || lock.Source.Commit != epackCommit ||
		lock.Source.License != "Apache-2.0" || lock.EvidencePackSpecCommit != specCommit ||
		lock.Release.GitHubImmutable || lock.Release.PublishedAt != "2026-07-27T19:24:22Z" {
		t.Fatal("core source or release identity drifted")
	}
	if lock.ExpectedVersion.Version != lock.Version || lock.ExpectedVersion.Commit != lock.Source.Commit ||
		lock.ExpectedVersion.GoVersion != "go1.26.0" || lock.ExpectedVersion.BuildDate != "unknown" ||
		lock.ExpectedVersion.ComponentsEnabled {
		t.Fatal("native version identity drifted or components became enabled")
	}
	if lock.Release.Checksums.Name != "checksums.txt" || lock.Release.Checksums.Size != 1496 ||
		lock.Release.Checksums.SHA256 != "6b8f321f3f3065b4b0302d23fd06628cc5f40d8245fae175f61f523fb248cf86" ||
		lock.SLSA.VerifierVersion != "v2.7.1" || lock.SLSA.SourceURI != "github.com/locktivity/epack" ||
		lock.SLSA.SourceTag != lock.Tag || !strings.HasSuffix(lock.SLSA.BuilderID, "@refs/tags/v2.1.0") {
		t.Fatal("checksum or SLSA identity drifted")
	}
	if len(lock.Licenses) != 2 || lock.Licenses[0].Name != "LICENSE" || lock.Licenses[1].Name != "NOTICE" {
		t.Fatal("LICENSE or NOTICE pin is missing")
	}
	if strings.Contains(strings.ToLower(string(contents)), "latest") {
		t.Fatal("moving latest reference entered the lock")
	}

	want := map[string][2]string{
		"darwin/amd64": {"92f055bcdae446e01f383a2eaabc4e691997804573de27508fb3097bea560adf", "07ebd88cfeba88aac1a274ff09c872bfc4035e0ad3f28c734926a0f9ef103ee1"},
		"darwin/arm64": {"6d3456d0052cd944a40a47dc2d400ba720bdd4b7c15ebb97c9d55b46ad5c3903", "0195aa099f1ad56089ce2561ff2ddc5cf163cb7abf1d5255cb9f4442773805f1"},
		"linux/amd64":  {"3fb1170974e730234d2b58fc5ad9041aca0afd2289ab8a5bb1cdae55bca8cfd1", "9e5b52d407787000694473c9ad4b83205aae07fec1cf0dec4dd4284b058c7ef3"},
		"linux/arm64":  {"d8c3d1b0083c658b912bd4bcd8a57f08393ede2d01db424e753fac049a5a37c5", "f9f3949b1bb22e0f38ac966a9c5b327dae758368964fea3ab2ef8175ee486e67"},
	}
	if len(lock.Artifacts) != len(want) {
		t.Fatalf("platform artifacts = %d, want %d", len(lock.Artifacts), len(want))
	}
	seen := make(map[string]bool)
	for _, artifact := range lock.Artifacts {
		platform := artifact.GOOS + "/" + artifact.GOARCH
		digests, ok := want[platform]
		if !ok || seen[platform] || artifact.Name != "epack-core-"+artifact.GOOS+"-"+artifact.GOARCH ||
			artifact.ProvenanceName != artifact.Name+".intoto.jsonl" || artifact.Size < 1 || artifact.ProvenanceSize < 1 ||
			artifact.SHA256 != digests[0] || artifact.ProvenanceSHA256 != digests[1] {
			t.Fatalf("unsafe or duplicate platform artifact %q", platform)
		}
		seen[platform] = true
	}
}

func TestSpecificationLockAndAllowlistAreExact(t *testing.T) {
	t.Parallel()

	contents := readFile(t, "evidence-pack-spec.lock.json")
	assertSHA256(t, "evidence-pack-spec.lock.json", contents, specLockSHA256)
	lock := decodeJSON[snapshotLock](t, contents)
	results := lock.Vectors.RecordedResults
	if lock.SchemaVersion != 1 || lock.Repository != "https://github.com/locktivity/evidence-pack" ||
		lock.Commit != specCommit || lock.RepositoryTreeSHA1 != "ad129ff115be4dc0955b8fb9fd6180aa3f1f6d9b" ||
		lock.Status != "draft-candidate" || lock.ManifestSpecVersion != "1.0" || lock.License != "Apache-2.0" ||
		lock.Specification.TreeSHA1 != "67f979ad8e2bea441d04f12ea34ba8a7ba0138a8" || lock.Specification.FileCount != 8 ||
		lock.Vectors.Version != "1.0" || lock.Vectors.TreeSHA1 != "6e750b3f4203aabba1c5f09858e52797d096df0e" ||
		lock.Vectors.FileCount != 67 || lock.Vectors.Allowlist != "build/evidence-pack-spec-files.sha256" ||
		lock.Vectors.AllowlistFileCount != 77 || lock.Vectors.AllowlistSHA256 != allowlistSHA256 ||
		results.Passed != 353 || results.Skipped != 4 || results.Failed != 3 || results.Total != 360 ||
		results.OrdinaryRunSkippedTopLevel != 41 || len(lock.Qualifications) != 3 {
		t.Fatal("specification, vector, outcome, or qualification pin drifted")
	}

	allowlist := readFile(t, "evidence-pack-spec-files.sha256")
	assertSHA256(t, "evidence-pack-spec-files.sha256", allowlist, allowlistSHA256)
	paths := parseAllowlist(t, allowlist)
	if len(paths) != 77 || !slices.IsSorted(paths) || paths[0] != "LICENSE" || paths[1] != "NOTICE" ||
		countPrefix(paths, "spec/v1/") != 8 || countPrefix(paths, "test-vectors/") != 67 {
		t.Fatal("allowlist path set is incomplete, duplicated, or unsorted")
	}
}

func readFile(t *testing.T, fileName string) []byte {
	t.Helper()
	var contents []byte
	var err error
	switch fileName {
	case "epack-core.lock.json":
		contents, err = os.ReadFile("epack-core.lock.json")
	case "evidence-pack-spec.lock.json":
		contents, err = os.ReadFile("evidence-pack-spec.lock.json")
	case "evidence-pack-spec-files.sha256":
		contents, err = os.ReadFile("evidence-pack-spec-files.sha256")
	default:
		t.Fatalf("unsupported test file %q", fileName)
	}
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", fileName, err)
	}
	return contents
}

func decodeJSON[T any](t *testing.T, contents []byte) T {
	t.Helper()
	var value T
	decoder := json.NewDecoder(bytes.NewReader(contents))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		t.Fatalf("Decode() trailing JSON error = %v", err)
	}
	return value
}

func assertSHA256(t *testing.T, name string, contents []byte, want string) {
	t.Helper()
	digest := sha256.Sum256(contents)
	if got := hex.EncodeToString(digest[:]); got != want {
		t.Fatalf("%s SHA-256 = %s, want %s", name, got, want)
	}
}

func parseAllowlist(t *testing.T, contents []byte) []string {
	t.Helper()
	seen := make(map[string]bool)
	var paths []string
	scanner := bufio.NewScanner(bytes.NewReader(contents))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || len(fields[0]) != 64 || strings.HasPrefix(fields[1], "/") ||
			strings.Contains(fields[1], "../") || seen[fields[1]] {
			t.Fatalf("unsafe allowlist line %q", line)
		}
		seen[fields[1]] = true
		paths = append(paths, fields[1])
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan allowlist: %v", err)
	}
	return paths
}

func countPrefix(values []string, prefix string) int {
	count := 0
	for _, value := range values {
		if strings.HasPrefix(value, prefix) {
			count++
		}
	}
	return count
}
