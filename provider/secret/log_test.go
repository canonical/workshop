// Copyright (c) 2026 Canonical Ltd
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License version 3 as
// published by the Free Software Foundation.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <http://www.gnu.org/licenses/>.

package secret

import (
	"context"
	"log/slog"
	"slices"
	"sync"
)

// loggedRecord is one record a recordingHandler received.
type loggedRecord struct {
	attrs   []slog.Attr
	level   slog.Level
	message string
}

// recordingHandler is a log handler that keeps every record it receives,
// with the attributes added through WithAttrs.
type recordingHandler struct {
	attrs []slog.Attr
	log   *recordLog
}

// recordLog is the records shared by a recordingHandler and the handlers
// derived from it.
type recordLog struct {
	mu      sync.Mutex
	records []loggedRecord
}

// atLevel returns the records kept so far at level.
func (l *recordLog) atLevel(level slog.Level) []loggedRecord {
	l.mu.Lock()
	defer l.mu.Unlock()

	records := []loggedRecord{}
	for _, record := range l.records {
		if record.level == level {
			records = append(records, record)
		}
	}
	return records
}

// Enabled accepts every level.
func (recordingHandler) Enabled(context.Context, slog.Level) bool {
	return true
}

// Handle keeps the record with the handler's attributes.
func (h recordingHandler) Handle(_ context.Context, record slog.Record) error {
	attrs := make([]slog.Attr, 0, len(h.attrs)+record.NumAttrs())
	attrs = slices.AppendSeq(attrs, slices.Values(h.attrs))
	attrs = slices.AppendSeq(attrs, record.Attrs)

	h.log.mu.Lock()
	defer h.log.mu.Unlock()
	h.log.records = append(h.log.records, loggedRecord{
		attrs:   attrs,
		level:   record.Level,
		message: record.Message,
	})
	return nil
}

// newRecordingLogger returns a logger whose records are kept in the
// returned log.
func newRecordingLogger() (*slog.Logger, *recordLog) {
	log := &recordLog{}
	return slog.New(recordingHandler{log: log}), log
}

// value returns the record's top-level attribute named key.
func (r loggedRecord) value(key string) (slog.Value, bool) {
	for _, attr := range r.attrs {
		if attr.Key == key {
			return attr.Value, true
		}
	}
	return slog.Value{}, false
}

// WithAttrs returns a handler that adds attrs to every record.
func (h recordingHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return recordingHandler{
		attrs: slices.Concat(h.attrs, attrs),
		log:   h.log,
	}
}

// WithGroup returns the handler unchanged; the framework does not use
// handler groups.
func (h recordingHandler) WithGroup(string) slog.Handler {
	return h
}
