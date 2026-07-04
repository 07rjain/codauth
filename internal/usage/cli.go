package usage

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"time"

	"github.com/rishabh/codex-auth-tui/internal/model"
	"github.com/rishabh/codex-auth-tui/internal/store"
)

type CLIFetcher struct{}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcResponse struct {
	ID     int             `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  any             `json:"error"`
}

func (CLIFetcher) Fetch(ctx context.Context, st store.Store, profile model.Profile) (*model.UsageSnapshot, error) {
	cmd := exec.CommandContext(ctx, "codex", "-s", "read-only", "-a", "untrusted", "app-server")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	responses := make(chan rpcResponse, 4)
	errs := make(chan error, 1)
	go readRPC(stdout, responses, errs)
	go io.Copy(io.Discard, stderr)
	if err := writeRPC(stdin, rpcRequest{JSONRPC: "2.0", ID: 1, Method: "initialize", Params: map[string]any{"client": "codex-auth-tui"}}); err != nil {
		return nil, err
	}
	if err := writeRPC(stdin, rpcRequest{JSONRPC: "2.0", ID: 2, Method: "account/read"}); err != nil {
		return nil, err
	}
	if err := writeRPC(stdin, rpcRequest{JSONRPC: "2.0", ID: 3, Method: "account/rateLimits/read"}); err != nil {
		return nil, err
	}
	snapshot := &model.UsageSnapshot{Source: "cli", UpdatedAt: time.Now().UTC(), Status: "fresh"}
	deadline := time.After(10 * time.Second)
	seenRate := false
	for !seenRate {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline:
			return nil, fmt.Errorf("codex app-server timed out")
		case err := <-errs:
			return nil, err
		case resp := <-responses:
			if resp.Error != nil {
				return nil, fmt.Errorf("codex app-server rpc error: %v", resp.Error)
			}
			switch resp.ID {
			case 2:
				applyIdentity(snapshot, resp.Result)
			case 3:
				applyRateLimits(snapshot, resp.Result)
				seenRate = true
			}
		}
	}
	if snapshot.Primary == nil && snapshot.Secondary == nil && snapshot.Credits == nil {
		return nil, fmt.Errorf("codex app-server returned no usage data")
	}
	return snapshot, nil
}

func writeRPC(w io.Writer, req rpcRequest) error {
	raw, err := json.Marshal(req)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(raw))
	return err
}

func readRPC(r io.Reader, out chan<- rpcResponse, errs chan<- error) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		var resp rpcResponse
		if err := json.Unmarshal(scanner.Bytes(), &resp); err == nil && resp.ID != 0 {
			out <- resp
		}
	}
	if err := scanner.Err(); err != nil {
		errs <- err
	}
}

func applyIdentity(snapshot *model.UsageSnapshot, raw json.RawMessage) {
	var data map[string]any
	if json.Unmarshal(raw, &data) != nil {
		return
	}
	// Identity is persisted in profile metadata for now; future UI can expose this.
	_ = data
}

func applyRateLimits(snapshot *model.UsageSnapshot, raw json.RawMessage) {
	var data any
	if json.Unmarshal(raw, &data) != nil {
		return
	}
	walkUsage(data, snapshot)
}

func walkUsage(v any, snapshot *model.UsageSnapshot) {
	switch x := v.(type) {
	case map[string]any:
		label := ""
		if s, ok := x["label"].(string); ok {
			label = s
		}
		if label == "" {
			if s, ok := x["name"].(string); ok {
				label = s
			}
		}
		percent := percentFromMap(x)
		reset := resetFromMap(x)
		if percent >= 0 {
			window := &model.UsageWindow{Label: label, UsedPercent: percent, ResetsAt: reset}
			lower := label
			if lower == "" || lower == "5h" || lower == "session" || lower == "primary" {
				if snapshot.Primary == nil {
					if window.Label == "" {
						window.Label = "5h"
					}
					snapshot.Primary = window
					return
				}
			}
			if snapshot.Secondary == nil {
				if window.Label == "" {
					window.Label = "weekly"
				}
				snapshot.Secondary = window
				return
			}
		}
		for _, child := range x {
			walkUsage(child, snapshot)
		}
	case []any:
		for _, child := range x {
			walkUsage(child, snapshot)
		}
	}
}

func percentFromMap(m map[string]any) float64 {
	for _, key := range []string{"usedPercent", "usagePercent", "percentUsed", "used_percentage", "used_percent"} {
		if f, ok := number(m[key]); ok {
			return f
		}
	}
	if used, ok := number(m["used"]); ok {
		if limit, ok := number(m["limit"]); ok && limit > 0 {
			return used / limit * 100
		}
	}
	if remaining, ok := number(m["remainingPercent"]); ok {
		return 100 - remaining
	}
	return -1
}

func resetFromMap(m map[string]any) *time.Time {
	for _, key := range []string{"resetsAt", "resetAt", "reset_at"} {
		if s, ok := m[key].(string); ok {
			if t, err := time.Parse(time.RFC3339, s); err == nil {
				return &t
			}
		}
	}
	for _, key := range []string{"resetInSec", "resetSeconds", "secondsUntilReset"} {
		if f, ok := number(m[key]); ok {
			t := time.Now().UTC().Add(time.Duration(f) * time.Second)
			return &t
		}
	}
	for _, key := range []string{"resets_at", "reset_at_unix", "resetUnix"} {
		if f, ok := number(m[key]); ok {
			t := time.Unix(int64(f), 0).UTC()
			return &t
		}
	}
	return nil
}

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}
