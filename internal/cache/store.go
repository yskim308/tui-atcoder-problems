package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/young/tui-atcoder-problems/internal/api"
)

const (
	appCacheDirName = "tui-atcoder-problems"
	resourceTTL     = 12 * time.Hour
	ratingTTL       = 6 * time.Hour
)

var resourceFiles = []string{
	"contests.json",
	"merged-problems.json",
	"contest-problem.json",
	"problem-models.json",
}

// ResourceMeta tracks HTTP caching headers and fetch timestamps per file.
type ResourceMeta struct {
	ETag         string    `json:"etag,omitempty"`
	LastModified string    `json:"last_modified,omitempty"`
	FetchedAt    time.Time `json:"fetched_at"`
}

// Store manages local disk caching for kenkoooo resources, submissions, and rating history.
type Store struct {
	Dir string
}

// NewDefaultStore creates a Store under os.UserCacheDir()/tui-atcoder-problems.
func NewDefaultStore() (*Store, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("locate user cache dir: %w", err)
	}
	dir := filepath.Join(base, appCacheDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}
	return &Store{Dir: dir}, nil
}

// NewStore creates a Store at a specific directory (useful for tests).
func NewStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{Dir: dir}, nil
}

func (s *Store) metaPath() string {
	return filepath.Join(s.Dir, "meta.json")
}

func (s *Store) loadMeta() map[string]ResourceMeta {
	meta := make(map[string]ResourceMeta)
	data, err := os.ReadFile(s.metaPath())
	if err != nil {
		return meta
	}
	_ = json.Unmarshal(data, &meta)
	return meta
}

func (s *Store) saveMeta(meta map[string]ResourceMeta) error {
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return atomicWriteFile(s.metaPath(), data)
}

// LoadResources loads cached static resources from disk.
// stale is true if any file is missing or older than resourceTTL.
func (s *Store) LoadResources() (res *api.Resources, stale bool, err error) {
	meta := s.loadMeta()
	now := time.Now()
	for _, f := range resourceFiles {
		if _, statErr := os.Stat(filepath.Join(s.Dir, f)); statErr != nil {
			return nil, true, os.ErrNotExist
		}
		m, ok := meta[f]
		if !ok || now.Sub(m.FetchedAt) > resourceTTL {
			stale = true
		}
	}

	res = &api.Resources{}
	if err := readJSON(filepath.Join(s.Dir, "contests.json"), &res.Contests); err != nil {
		return nil, true, err
	}
	if err := readJSON(filepath.Join(s.Dir, "merged-problems.json"), &res.Problems); err != nil {
		return nil, true, err
	}
	if err := readJSON(filepath.Join(s.Dir, "contest-problem.json"), &res.ContestProblems); err != nil {
		return nil, true, err
	}
	if err := readJSON(filepath.Join(s.Dir, "problem-models.json"), &res.ProblemModels); err != nil {
		return nil, true, err
	}
	return res, stale, nil
}

// SyncResources fetches or revalidates all static resources and persists them to disk.
func (s *Store) SyncResources(ctx context.Context, client *api.Client, force bool) (*api.Resources, error) {
	meta := s.loadMeta()
	now := time.Now()

	for _, f := range resourceFiles {
		path := filepath.Join(s.Dir, f)
		_, statErr := os.Stat(path)
		m := meta[f]

		if !force && statErr == nil && now.Sub(m.FetchedAt) <= resourceTTL {
			continue
		}

		etag := m.ETag
		lastMod := m.LastModified
		if force || statErr != nil {
			etag = ""
			lastMod = ""
		}

		result, err := client.FetchResource(ctx, f, etag, lastMod)
		if err != nil {
			return nil, err
		}
		if !result.NotModified {
			if err := atomicWriteFile(path, result.Body); err != nil {
				return nil, fmt.Errorf("write %s: %w", f, err)
			}
		}
		meta[f] = ResourceMeta{
			ETag:         result.ETag,
			LastModified: result.LastModified,
			FetchedAt:    now,
		}
	}

	_ = s.saveMeta(meta)
	res, _, err := s.LoadResources()
	return res, err
}

func sanitizeUser(user string) string {
	return strings.ToLower(strings.TrimSpace(user))
}

func (s *Store) submissionsPath(user string) string {
	return filepath.Join(s.Dir, fmt.Sprintf("submissions_%s.json", sanitizeUser(user)))
}

// LoadSubmissions returns cached submissions for a user, or an empty slice if none exist.
func (s *Store) LoadSubmissions(user string) ([]api.Submission, error) {
	if strings.TrimSpace(user) == "" {
		return nil, nil
	}
	var subs []api.Submission
	err := readJSON(s.submissionsPath(user), &subs)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return subs, err
}

// SaveSubmissions persists a user's submissions to disk.
func (s *Store) SaveSubmissions(user string, subs []api.Submission) error {
	if strings.TrimSpace(user) == "" {
		return nil
	}
	data, err := json.Marshal(subs)
	if err != nil {
		return err
	}
	return atomicWriteFile(s.submissionsPath(user), data)
}

// MergeSubmissions combines existing and incoming submissions, deduplicating by ID
// and sorting ascending by (EpochSecond, ID).
func MergeSubmissions(existing, incoming []api.Submission) []api.Submission {
	byID := make(map[int64]api.Submission, len(existing)+len(incoming))
	for _, s := range existing {
		byID[s.ID] = s
	}
	for _, s := range incoming {
		byID[s.ID] = s
	}

	merged := make([]api.Submission, 0, len(byID))
	for _, s := range byID {
		merged = append(merged, s)
	}
	sort.Slice(merged, func(i, j int) bool {
		if merged[i].EpochSecond != merged[j].EpochSecond {
			return merged[i].EpochSecond < merged[j].EpochSecond
		}
		return merged[i].ID < merged[j].ID
	})
	return merged
}

// SyncSubmissions incrementally fetches new submissions for a user and updates the cache.
func (s *Store) SyncSubmissions(ctx context.Context, client *api.Client, user string, onProgress func(int)) ([]api.Submission, error) {
	user = strings.TrimSpace(user)
	if user == "" {
		return nil, nil
	}

	existing, err := s.LoadSubmissions(user)
	if err != nil {
		existing = nil
	}

	var fromSecond int64
	if len(existing) > 0 {
		maxEpoch := existing[0].EpochSecond
		for _, sub := range existing[1:] {
			if sub.EpochSecond > maxEpoch {
				maxEpoch = sub.EpochSecond
			}
		}
		fromSecond = maxEpoch + 1
	}

	incoming, err := client.FetchSubmissionsIncremental(ctx, user, fromSecond, onProgress)
	if err != nil {
		// Save any partial progress fetched before error so next retry resumes.
		if len(incoming) > 0 {
			merged := MergeSubmissions(existing, incoming)
			_ = s.SaveSubmissions(user, merged)
			return merged, err
		}
		return existing, err
	}

	merged := MergeSubmissions(existing, incoming)
	if err := s.SaveSubmissions(user, merged); err != nil {
		return merged, err
	}
	return merged, nil
}

func (s *Store) ratingPath(user string) string {
	return filepath.Join(s.Dir, fmt.Sprintf("rating_%s.json", sanitizeUser(user)))
}

// LoadRatingHistory loads cached rating history for a user.
func (s *Store) LoadRatingHistory(user string) ([]api.RatingEntry, bool, error) {
	if strings.TrimSpace(user) == "" {
		return nil, false, nil
	}
	path := s.ratingPath(user)
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, true, nil
	}
	if err != nil {
		return nil, true, err
	}

	var history []api.RatingEntry
	if err := readJSON(path, &history); err != nil {
		return nil, true, err
	}
	stale := time.Since(info.ModTime()) > ratingTTL
	return history, stale, nil
}

// SyncRatingHistory fetches and caches a user's AtCoder rating history.
func (s *Store) SyncRatingHistory(ctx context.Context, client *api.Client, user string) ([]api.RatingEntry, error) {
	user = strings.TrimSpace(user)
	if user == "" {
		return nil, nil
	}
	history, err := client.FetchRatingHistory(ctx, user)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(history)
	if err != nil {
		return history, err
	}
	_ = atomicWriteFile(s.ratingPath(user), data)
	return history, nil
}

func (s *Store) acRankPath(user string) string {
	return filepath.Join(s.Dir, fmt.Sprintf("ac_rank_%s.json", sanitizeUser(user)))
}

// LoadACRank loads cached AC rank info for a user.
func (s *Store) LoadACRank(user string) (*api.RankInfo, bool, error) {
	if strings.TrimSpace(user) == "" {
		return nil, false, nil
	}
	path := s.acRankPath(user)
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, true, nil
	}
	if err != nil {
		return nil, true, err
	}
	var rank api.RankInfo
	if err := readJSON(path, &rank); err != nil {
		return nil, true, err
	}
	return &rank, time.Since(info.ModTime()) > ratingTTL, nil
}

// SyncACRank fetches and caches a user's AC rank from kenkoooo.
func (s *Store) SyncACRank(ctx context.Context, client *api.Client, user string) (*api.RankInfo, error) {
	user = strings.TrimSpace(user)
	if user == "" {
		return nil, nil
	}
	rank, err := client.FetchACRank(ctx, user)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(rank)
	if err != nil {
		return rank, err
	}
	_ = atomicWriteFile(s.acRankPath(user), data)
	return rank, nil
}

func (s *Store) profilePath(user string) string {
	return filepath.Join(s.Dir, fmt.Sprintf("profile_%s.json", sanitizeUser(user)))
}

// LoadUserProfile loads cached AtCoder profile rank/percentile for a user.
func (s *Store) LoadUserProfile(user string) (*api.UserProfile, bool, error) {
	if strings.TrimSpace(user) == "" {
		return nil, false, nil
	}
	path := s.profilePath(user)
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, true, nil
	}
	if err != nil {
		return nil, true, err
	}
	var prof api.UserProfile
	if err := readJSON(path, &prof); err != nil {
		return nil, true, err
	}
	return &prof, time.Since(info.ModTime()) > ratingTTL, nil
}

// SyncUserProfile scrapes and caches a user's official AtCoder rank and percentile.
func (s *Store) SyncUserProfile(ctx context.Context, client *api.Client, user string) (*api.UserProfile, error) {
	user = strings.TrimSpace(user)
	if user == "" {
		return nil, nil
	}
	prof, err := client.FetchUserProfile(ctx, user)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(prof)
	if err != nil {
		return prof, err
	}
	_ = atomicWriteFile(s.profilePath(user), data)
	return prof, nil
}

func readJSON(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dst)
}

func atomicWriteFile(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
