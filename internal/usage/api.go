package usage

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/rishabh/codex-auth-tui/internal/model"
	"github.com/rishabh/codex-auth-tui/internal/store"
)

type APIFetcher struct{}

func (APIFetcher) Fetch(ctx context.Context, st store.Store, profile model.Profile) (*model.UsageSnapshot, error) {
	raw, err := os.ReadFile(st.Paths.ProfileAuth(profile.Alias))
	if err != nil {
		return nil, err
	}
	var auth map[string]any
	if err := json.Unmarshal(raw, &auth); err != nil {
		return nil, err
	}
	token, _ := auth["access_token"].(string)
	if token == "" {
		return nil, fmt.Errorf("profile has no access_token for api usage refresh")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://chatgpt.com/backend-api/wham/usage", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("api usage refresh returned 401: login required")
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("api usage refresh returned status %d", resp.StatusCode)
	}
	var data any
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	snapshot := &model.UsageSnapshot{Source: "api", UpdatedAt: time.Now().UTC(), Status: "fresh"}
	walkUsage(data, snapshot)
	if snapshot.Primary == nil && snapshot.Secondary == nil && snapshot.Credits == nil {
		return nil, fmt.Errorf("api response contained no usage data")
	}
	return snapshot, nil
}
