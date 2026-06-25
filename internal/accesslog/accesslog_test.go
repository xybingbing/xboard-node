package accesslog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDailyLoggerWritesJSONLineByDay(t *testing.T) {
	dir := t.TempDir()
	logger, err := NewDailyLogger(dir)
	if err != nil {
		t.Fatalf("NewDailyLogger: %v", err)
	}

	when := time.Date(2026, 6, 25, 9, 39, 10, 0, time.Local)
	logger.Log(Record{
		Time:        when,
		Network:     "tcp",
		UID:         7,
		Email:       "user@example.com",
		UUID:        "uuid-1",
		SourceIP:    "1.1.1.1",
		Destination: "example.com:443",
	})
	if err := logger.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "access-2026-06-25.log"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(data[:len(data)-1], &got); err != nil {
		t.Fatalf("json line: %v", err)
	}
	if got["network"] != "tcp" || got["email"] != "user@example.com" || got["destination"] != "example.com:443" {
		t.Fatalf("unexpected record: %#v", got)
	}
}

func TestDailyLoggerRecreatesDeletedCurrentFile(t *testing.T) {
	dir := t.TempDir()
	logger, err := newDailyLogger(dir, 10*time.Millisecond)
	if err != nil {
		t.Fatalf("NewDailyLogger: %v", err)
	}

	when := time.Date(2026, 6, 25, 9, 39, 10, 0, time.Local)
	logger.Log(Record{Time: when, Network: "tcp", UID: 1, Email: "first@example.com", UUID: "uuid-1", SourceIP: "1.1.1.1", Destination: "a.example:443"})

	path := filepath.Join(dir, "access-2026-06-25.log")
	deadline := time.Now().Add(time.Second)
	for {
		if _, err := os.Stat(path); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("access log was not created")
		}
		time.Sleep(10 * time.Millisecond)
	}

	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	deadline = time.Now().Add(time.Second)
	for {
		if _, err := os.Stat(path); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("access log was not recreated")
		}
		time.Sleep(10 * time.Millisecond)
	}

	logger.Log(Record{Time: when, Network: "udp", UID: 2, Email: "second@example.com", UUID: "uuid-2", SourceIP: "2.2.2.2", Destination: "b.example:443"})
	if err := logger.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !json.Valid(data[:len(data)-1]) {
		t.Fatalf("invalid json line after recreate: %s", data)
	}
	var got map[string]any
	if err := json.Unmarshal(data[:len(data)-1], &got); err != nil {
		t.Fatalf("json line: %v", err)
	}
	if got["email"] != "second@example.com" {
		t.Fatalf("recreated file should contain later record, got %#v", got)
	}
}
