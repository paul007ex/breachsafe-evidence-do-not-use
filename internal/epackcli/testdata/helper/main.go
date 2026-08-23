// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Command helper is a deterministic test double for the pinned ePack process contract.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const commit = "878ccdf734dcd16fb51467eb2a4c2e5ce0fd54e8"

func main() {
	if len(os.Args) < 2 {
		os.Exit(64)
	}
	recordArguments(os.Args[1], os.Args[1:])
	recordEnvironment(os.Args[1])
	mode := readMode()
	if mode == "cancel" && os.Args[1] == "build" {
		time.Sleep(30 * time.Second)
	}
	if mode == "stderr-overflow" && os.Args[1] == "build" {
		_, _ = fmt.Fprintln(os.Stderr, strings.Repeat("diagnostic", 1024))
		os.Exit(7)
	}
	if mode == "stderr-secret-overflow" && os.Args[1] == "build" {
		_, _ = fmt.Fprint(os.Stderr, mustWorkingDirectory())
		os.Exit(7)
	}
	if mode == "stdout-overflow" && os.Args[1] == "build" {
		_, _ = fmt.Fprintln(os.Stdout, strings.Repeat("result", 1024))
		return
	}
	if mode == "stdout-redaction-expansion" && os.Args[1] == "build" {
		_, _ = fmt.Fprint(os.Stdout, strings.Repeat("--quiet", 10))
		return
	}
	if mode == "build-exit" && os.Args[1] == "build" {
		_, _ = fmt.Fprintf(os.Stderr, "failed near %s with %s\n", mustWorkingDirectory(), strings.Join(os.Args, " "))
		os.Exit(7)
	}
	if mode == "verify-exit" && os.Args[1] == "verify" {
		os.Exit(2)
	}

	switch os.Args[1] {
	case "version":
		writeVersion(mode)
	case "build":
		writeBuild(mode)
	case "verify":
		writeVerify(mode)
	default:
		os.Exit(64)
	}
}

func writeVersion(mode string) {
	if mode == "malformed-version" {
		_, _ = fmt.Fprintln(os.Stdout, `{`)
		return
	}
	result := map[string]any{
		"version":            "0.3.0",
		"commit":             commit,
		"build_date":         "test",
		"go_version":         runtime.Version(),
		"os":                 runtime.GOOS,
		"arch":               runtime.GOARCH,
		"components_enabled": false,
	}
	if mode == "missing-components-field" {
		delete(result, "components_enabled")
	}
	if mode == "wrong-case-components-field" {
		delete(result, "components_enabled")
		result["COMPONENTS_ENABLED"] = false
	}
	if mode == "duplicate-components-field" {
		writeJSONWithDuplicate(result, `"components_enabled":false`)
		return
	}
	writeJSON(result)
}

func writeBuild(mode string) {
	if len(os.Args) < 6 {
		os.Exit(64)
	}
	output := os.Args[6]
	stream := argumentValue("--stream")
	if err := os.WriteFile(output, []byte("fake evidence pack\n"), 0o600); err != nil {
		os.Exit(74)
	}
	if mode == "missing-output" {
		_ = os.Remove(output)
	}
	if mode == "malformed-build" {
		_, _ = fmt.Fprintln(os.Stdout, `{"path":`)
		return
	}
	writeJSON(map[string]string{"path": output, "stream": stream})
}

func writeVerify(mode string) {
	result := map[string]any{
		"verified":           true,
		"stream":             "breachsafe/evidence",
		"pack_digest":        "sha256:" + strings.Repeat("a", 64),
		"artifact_count":     3,
		"attestation_count":  0,
		"attestations":       nil,
		"artifact_errors":    nil,
		"pack_digest_error":  "",
		"attestation_errors": nil,
		"embedded_errors":    nil,
	}
	if mode == "verify-contract" {
		result["artifact_count"] = 2
	}
	if mode == "verify-extra-field" {
		result["unexpected"] = true
	}
	if mode == "verify-missing-attestation-count" {
		delete(result, "attestation_count")
	}
	if mode == "verify-missing-pack-digest-error" {
		delete(result, "pack_digest_error")
	}
	if mode == "verify-duplicate-attestation-count" {
		writeJSONWithDuplicate(result, `"attestation_count":0`)
		return
	}
	writeJSON(result)
}

func argumentValue(name string) string {
	for index := 1; index+1 < len(os.Args); index++ {
		if os.Args[index] == name {
			return os.Args[index+1]
		}
	}
	return ""
}

func recordArguments(operation string, arguments []string) {
	contents, err := json.Marshal(arguments)
	if err != nil {
		os.Exit(70)
	}
	name := filepath.Join(mustWorkingDirectory(), ".helper-"+operation+"-argv.json")
	if err := os.WriteFile(name, append(contents, '\n'), 0o600); err != nil {
		os.Exit(74)
	}
}

func recordEnvironment(operation string) {
	contents, err := json.Marshal(os.Environ())
	if err != nil {
		os.Exit(70)
	}
	name := filepath.Join(mustWorkingDirectory(), ".helper-"+operation+"-env.json")
	if err := os.WriteFile(name, append(contents, '\n'), 0o600); err != nil {
		os.Exit(74)
	}
}

func readMode() string {
	contents, err := os.ReadFile(filepath.Join(mustWorkingDirectory(), ".helper-mode"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(contents))
}

func mustWorkingDirectory() string {
	directory, err := os.Getwd()
	if err != nil {
		os.Exit(74)
	}
	return directory
}

func writeJSON(value any) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		os.Exit(74)
	}
}

func writeJSONWithDuplicate(value any, duplicate string) {
	contents, err := json.Marshal(value)
	if err != nil || len(contents) == 0 || contents[len(contents)-1] != '}' {
		os.Exit(74)
	}
	_, _ = fmt.Fprintf(os.Stdout, "%s,%s}\n", contents[:len(contents)-1], duplicate)
}
