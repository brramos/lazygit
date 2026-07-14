package models

import "time"

// GithubOpenPullRequest is an open pull request against the repository, as
// reported by the GitHub API.
type GithubOpenPullRequest struct {
	Number int
	Title  string
	Url    string
	// Author is the login of the user who opened the pull request. It's empty
	// when that account no longer exists.
	Author      string
	HeadRefName string
	IsDraft     bool
	UpdatedAt   time.Time
}
