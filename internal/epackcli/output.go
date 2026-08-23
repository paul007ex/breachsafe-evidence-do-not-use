// SPDX-FileCopyrightText: BreachSAFE
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package epackcli

import (
	"cmp"
	"slices"
	"strings"
)

type boundedBuffer struct {
	bytes     []byte
	limit     int64
	truncated bool
}

func (b *boundedBuffer) Write(value []byte) (int, error) {
	written := len(value)
	remaining := b.limit - int64(len(b.bytes))
	if remaining <= 0 {
		b.truncated = b.truncated || written > 0
		return written, nil
	}
	keep := len(value)
	if int64(keep) > remaining {
		keep = int(remaining)
		b.truncated = true
	}
	b.bytes = append(b.bytes, value[:keep]...)
	return written, nil
}

func redact(value []byte, limit int64, secrets ...string) (string, bool) {
	redacted := string(value)
	secrets = slices.DeleteFunc(secrets, func(secret string) bool { return secret == "" })
	slices.SortFunc(secrets, func(left, right string) int { return cmp.Compare(len(right), len(left)) })
	for _, secret := range secrets {
		redacted = strings.ReplaceAll(redacted, secret, "<redacted>")
	}
	if int64(len(redacted)) > limit {
		return redacted[:int(limit)], true
	}
	return redacted, false
}

func boundedDiagnostic(value []byte, limit int64, rawTruncated bool, secrets ...string) (string, bool) {
	if rawTruncated {
		const marker = "<truncated>"
		if int64(len(marker)) > limit {
			return marker[:int(limit)], true
		}
		return marker, true
	}
	return redact(value, limit, secrets...)
}
