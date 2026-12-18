package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	DefaultKenkooooBaseURL = "https://kenkoooo.com/atcoder"
	DefaultAtCoderBaseURL  = "https://atcoder.jp"
	defaultUserAgent       = "tui-atcoder-problems/0.1 (+https://github.com/young/tui-atcoder-problems)"
	submissionsPageSize    = 500
)

// Client handles HTTP requests to kenkoooo's AtCoder Problems API and AtCoder.jp.
type Client struct {
	HTTPClient      *http.Client
	KenkooooBaseURL string
	AtCoderBaseURL  string
	PageDelay       time.Duration
}

// NewClient creates a new API client with sensible defaults.
func NewClient() *Client {
	return &Client{
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		KenkooooBaseURL: DefaultKenkooooBaseURL,
		AtCoderBaseURL:  DefaultAtCoderBaseURL,
		PageDelay:       1100 * time.Millisecond,
	}
}

// ResourceResult holds the result of a conditional GET against kenkoooo/resources.
type ResourceResult struct {
	Body         []byte
	ETag         string
	LastModified string
	NotModified  bool
}

// FetchResource downloads a static resource (e.g. "contests.json") with optional ETag/Last-Modified.
func (c *Client) FetchResource(ctx context.Context, filename, etag, lastModified string) (ResourceResult, error) {
	endpoint := fmt.Sprintf("%s/resources/%s", c.KenkooooBaseURL, filename)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return ResourceResult{}, err
	}
	req.Header.Set("User-Agent", defaultUserAgent)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	if lastModified != "" {
		req.Header.Set("If-Modified-Since", lastModified)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return ResourceResult{}, fmt.Errorf("fetch %s: %w", filename, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified {
		return ResourceResult{
			ETag:         etag,
			LastModified: lastModified,
			NotModified:  true,
		}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return ResourceResult{}, fmt.Errorf("fetch %s: unexpected HTTP %d", filename, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return ResourceResult{}, fmt.Errorf("read %s: %w", filename, err)
	}

	return ResourceResult{
		Body:         body,
		ETag:         resp.Header.Get("ETag"),
		LastModified: resp.Header.Get("Last-Modified"),
		NotModified:  false,
	}, nil
}

// FetchSubmissionsPage fetches up to 500 submissions for a user starting at fromSecond.
func (c *Client) FetchSubmissionsPage(ctx context.Context, user string, fromSecond int64) ([]Submission, error) {
	endpoint := fmt.Sprintf(
		"%s/atcoder-api/v3/user/submissions?user=%s&from_second=%d",
		c.KenkooooBaseURL,
		url.QueryEscape(user),
		fromSecond,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", defaultUserAgent)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch submissions for %s: %w", user, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch submissions for %s: unexpected HTTP %d", user, resp.StatusCode)
	}

	var subs []Submission
	if err := json.NewDecoder(resp.Body).Decode(&subs); err != nil {
		return nil, fmt.Errorf("decode submissions for %s: %w", user, err)
	}
	return subs, nil
}

// FetchSubmissionsIncremental paginates through all submissions starting from fromSecond.
// It sleeps PageDelay between pages to respect kenkoooo's rate limit.
func (c *Client) FetchSubmissionsIncremental(ctx context.Context, user string, fromSecond int64, onProgress func(fetched int)) ([]Submission, error) {
	var all []Submission
	cursor := fromSecond

	for {
		page, err := c.FetchSubmissionsPage(ctx, user, cursor)
		if err != nil {
			return all, err
		}
		if len(page) == 0 {
			break
		}
		all = append(all, page...)
		if onProgress != nil {
			onProgress(len(all))
		}
		if len(page) < submissionsPageSize {
			break
		}

		nextCursor := page[len(page)-1].EpochSecond + 1
		if nextCursor <= cursor {
			nextCursor = cursor + 1
		}
		cursor = nextCursor

		if c.PageDelay > 0 {
			select {
			case <-ctx.Done():
				return all, ctx.Err()
			case <-time.After(c.PageDelay):
			}
		}
	}
	return all, nil
}

// FetchRatingHistory fetches a user's official AtCoder rating history JSON.
func (c *Client) FetchRatingHistory(ctx context.Context, user string) ([]RatingEntry, error) {
	endpoint := fmt.Sprintf("%s/users/%s/history/json", c.AtCoderBaseURL, url.PathEscape(user))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", defaultUserAgent)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch rating history for %s: %w", user, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch rating history for %s: unexpected HTTP %d", user, resp.StatusCode)
	}

	var history []RatingEntry
	if err := json.NewDecoder(resp.Body).Decode(&history); err != nil {
		return nil, fmt.Errorf("decode rating history for %s: %w", user, err)
	}
	return history, nil
}

// FetchACRank fetches a user's global unique AC rank from kenkoooo's v3 API.
func (c *Client) FetchACRank(ctx context.Context, user string) (*RankInfo, error) {
	endpoint := fmt.Sprintf("%s/atcoder-api/v3/user/ac_rank?user=%s", c.KenkooooBaseURL, url.QueryEscape(user))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", defaultUserAgent)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch ac_rank for %s: %w", user, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch ac_rank for %s: unexpected HTTP %d", user, resp.StatusCode)
	}

	var info RankInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("decode ac_rank for %s: %w", user, err)
	}
	return &info, nil
}
