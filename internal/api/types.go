package api

// Contest represents an entry in kenkoooo's contests.json.
type Contest struct {
	ID               string `json:"id"`
	StartEpochSecond int64  `json:"start_epoch_second"`
	DurationSecond   int64  `json:"duration_second"`
	Title            string `json:"title"`
	RateChange       string `json:"rate_change"`
}

// MergedProblem represents an entry in kenkoooo's merged-problems.json.
type MergedProblem struct {
	ID                   string   `json:"id"`
	ContestID            string   `json:"contest_id"`
	ProblemIndex         string   `json:"problem_index"`
	Name                 string   `json:"name"`
	Title                string   `json:"title"`
	Point                *float64 `json:"point"`
	SolverCount          int      `json:"solver_count"`
	ShortestSubmissionID *int64   `json:"shortest_submission_id"`
	ShortestUserID       *string  `json:"shortest_user_id"`
	SourceCodeLength     *int     `json:"source_code_length"`
	FastestSubmissionID  *int64   `json:"fastest_submission_id"`
	FastestUserID        *string  `json:"fastest_user_id"`
	ExecutionTime        *int     `json:"execution_time"`
	FirstSubmissionID    *int64   `json:"first_submission_id"`
	FirstUserID          *string  `json:"first_user_id"`
}

// ContestProblem represents an entry in kenkoooo's contest-problem.json.
type ContestProblem struct {
	ContestID    string `json:"contest_id"`
	ProblemID    string `json:"problem_id"`
	ProblemIndex string `json:"problem_index"`
}

// ProblemModel represents an entry in kenkoooo's problem-models.json.
type ProblemModel struct {
	Slope            *float64 `json:"slope"`
	Intercept        *float64 `json:"intercept"`
	Variance         *float64 `json:"variance"`
	Difficulty       *float64 `json:"difficulty"`
	Discrimination   *float64 `json:"discrimination"`
	IRTLogLikelihood *float64 `json:"irt_loglikelihood"`
	IRTUsers         *int     `json:"irt_users"`
	IsExperimental   bool     `json:"is_experimental"`
}

// Submission represents an entry returned by kenkoooo's v3/user/submissions endpoint.
type Submission struct {
	ID            int64   `json:"id"`
	EpochSecond   int64   `json:"epoch_second"`
	ProblemID     string  `json:"problem_id"`
	ContestID     string  `json:"contest_id"`
	UserID        string  `json:"user_id"`
	Language      string  `json:"language"`
	Point         float64 `json:"point"`
	Length        int     `json:"length"`
	Result        string  `json:"result"`
	ExecutionTime *int    `json:"execution_time"`
}

// RatingEntry represents an entry from https://atcoder.jp/users/<user>/history/json.
type RatingEntry struct {
	IsRated           bool   `json:"IsRated"`
	Place             int    `json:"Place"`
	OldRating         int    `json:"OldRating"`
	NewRating         int    `json:"NewRating"`
	Performance       int    `json:"Performance"`
	ContestScreenName string `json:"ContestScreenName"`
	ContestName       string `json:"ContestName"`
	EndTime           string `json:"EndTime"`
}

// RankInfo represents kenkoooo's v3/user/ac_rank response.
type RankInfo struct {
	Count int `json:"count"`
	Rank  int `json:"rank"` // 0-indexed rank
}

// UserProfile holds official rank & percentile scraped from https://atcoder.jp/users/<user>?lang=en.
type UserProfile struct {
	RankText      string   `json:"rank_text,omitempty"`       // e.g. "24498th"
	TopPercent    *float64 `json:"top_percent,omitempty"`     // e.g. 19.59
	TopPercentRaw string   `json:"top_percent_raw,omitempty"` // e.g. "Top 19.59%"
}

// Resources bundles all static datasets loaded from kenkoooo.
type Resources struct {
	Contests        []Contest
	Problems        []MergedProblem
	ContestProblems []ContestProblem
	ProblemModels   map[string]ProblemModel
}
