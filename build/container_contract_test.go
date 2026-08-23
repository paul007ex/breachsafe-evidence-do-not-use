// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestContainerDockerfileIsClosedScratchAssembly(t *testing.T) {
	t.Parallel()

	contents, err := os.ReadFile(filepath.Join("container", "Dockerfile"))
	if err != nil {
		t.Fatalf("ReadFile(container/Dockerfile) error = %v", err)
	}
	text := string(contents)

	required := []string{
		"ARG SOURCE_DATE_EPOCH\n",
		"FROM scratch\n",
		"COPY --chown=0:0 --chmod=0555 breachsafe-evidence /opt/breachsafe/bin/breachsafe-evidence\n",
		"COPY --chown=0:0 --chmod=0555 epack-core /opt/breachsafe/bin/epack-core\n",
		"COPY --chown=0:0 licenses/ /licenses/\n",
		"COPY --chown=65532:65532 --chmod=0700 output/ /output/\n",
		"USER 65532:65532\n",
		"VOLUME [\"/output\"]\n",
		"STOPSIGNAL SIGTERM\n",
		"ENTRYPOINT [\"/opt/breachsafe/bin/breachsafe-evidence\"]\n",
		"CMD [\"seal\"]\n",
		"com.breachsafe.epack-core.sha256=\"${EPACK_CORE_SHA256}\"",
		"com.breachsafe.evidence-pack.spec-commit=\"${EVIDENCE_PACK_SPEC_COMMIT}\"",
	}
	for _, fragment := range required {
		if !strings.Contains(text, fragment) {
			t.Fatalf("container Dockerfile is missing %q", fragment)
		}
	}

	if strings.Count(text, "FROM ") != 1 || strings.Count(text, "\nCOPY ") != 4 {
		t.Fatal("container Dockerfile stage or copy allowlist drifted")
	}
	for _, forbidden := range []string{
		"\nADD ", "\nRUN ", "\nENV ", "\nEXPOSE ", "\nHEALTHCHECK ",
		"http://", "https://github.com/locktivity/epack/releases", ":latest",
		"/bin/sh", "/bin/bash", " apk ", " apt ", " dnf ", " yum ",
	} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("container Dockerfile contains forbidden fragment %q", forbidden)
		}
	}
}

func TestContainerAssemblerRejectsUnsafeShapeWithoutMutation(t *testing.T) {
	t.Parallel()

	script := filepath.Join(".", "assemble-container-context.sh")
	info, err := os.Stat(script)
	if err != nil {
		t.Fatalf("Stat(%s) error = %v", script, err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Fatal("container assembler is not executable")
	}

	root := t.TempDir()
	releaseDir := filepath.Join(root, "release")
	coreDir := filepath.Join(root, "core")
	for _, directory := range []string{releaseDir, coreDir} {
		if err := os.Mkdir(directory, 0o700); err != nil {
			t.Fatalf("Mkdir(%s) error = %v", directory, err)
		}
	}

	existingOutput := filepath.Join(root, "existing")
	if err := os.Mkdir(existingOutput, 0o700); err != nil {
		t.Fatalf("Mkdir(%s) error = %v", existingOutput, err)
	}
	sentinel := filepath.Join(existingOutput, "sentinel")
	if err := os.WriteFile(sentinel, []byte("preserve"), 0o600); err != nil {
		t.Fatalf("WriteFile(%s) error = %v", sentinel, err)
	}

	runAssemblerExpectFailure(t, script, "386", releaseDir, coreDir, "0.0.0-test",
		strings.Repeat("a", 40), filepath.Join(root, "invalid-arch"))
	runAssemblerExpectFailure(t, script, "amd64", "relative", coreDir, "0.0.0-test",
		strings.Repeat("a", 40), filepath.Join(root, "relative-input"))
	runAssemblerExpectFailure(t, script, "amd64", releaseDir, coreDir, "invalid version",
		strings.Repeat("a", 40), filepath.Join(root, "invalid-version"))
	runAssemblerExpectFailure(t, script, "amd64", releaseDir, coreDir, "0.0.0-test",
		"short", filepath.Join(root, "invalid-commit"))
	runAssemblerExpectFailure(t, script, "amd64", releaseDir, coreDir, "0.0.0-test",
		strings.Repeat("a", 40), filepath.Join(root, "wrong-commit"))
	runAssemblerExpectFailure(t, script, "amd64", releaseDir, coreDir, "0.0.0-test",
		strings.Repeat("a", 40), existingOutput)

	// #nosec G304 -- sentinel is a fixed name inside this test's private temporary directory.
	contents, err := os.ReadFile(sentinel)
	if err != nil || string(contents) != "preserve" {
		t.Fatalf("existing output changed: contents = %q, error = %v", contents, err)
	}

	missingOutput := filepath.Join(root, "missing-input-output")
	runAssemblerExpectFailure(t, script, "amd64", releaseDir, coreDir, "0.0.0-test",
		strings.Repeat("a", 40), missingOutput)
	if _, err := os.Lstat(missingOutput); !os.IsNotExist(err) {
		t.Fatalf("failed verification created output: error = %v", err)
	}
}

func runAssemblerExpectFailure(t *testing.T, script string, args ...string) {
	t.Helper()
	// #nosec G204 -- the repository-owned script and every argument are fixed or test-owned values.
	command := exec.Command("bash", append([]string{script}, args...)...)
	output, err := command.CombinedOutput()
	if err == nil {
		t.Fatalf("assembler unexpectedly succeeded: %s", output)
	}
	if len(output) == 0 || strings.Contains(string(output), "panic") {
		t.Fatalf("assembler failure is not diagnostic: %q", output)
	}
}
