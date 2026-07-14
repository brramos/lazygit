package helpers

import (
	"fmt"
	"sync"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// GithubStatusHelper owns the GitHub content shown in the status panel's main
// view: the environment deployment statuses and the repo's open pull requests.
// They're fetched lazily the first time the panel shows them for a repo and then
// cached for the session, so that the per-render path doesn't go near the network;
// a background routine refreshes the cache periodically while the panel is visible.
// What's cached is the fetched data rather than the text rendered from it, because
// that text is laid out to fit the width of the main view, which changes when the
// terminal is resized. All of the cache fields are only ever touched on the UI
// thread, so they need no lock.
type GithubStatusHelper struct {
	c    *HelperCommon
	host *HostHelper

	repoPath string             // the repo the result belongs to
	result   githubStatusResult // what the last fetch produced, valid once fetched
	fetched  bool               // a fetch has completed for repoPath
	fetching bool               // a fetch is currently in flight
}

// githubStatusResult is the outcome of a fetch: either we have no GitHub token to
// query with, or each of the two queries independently succeeded or failed.
type githubStatusResult struct {
	notAuthenticated bool

	deployments    []*models.GithubDeployment
	deploymentsErr error

	pullRequests    []*models.GithubOpenPullRequest
	pullRequestsErr error
}

func NewGithubStatusHelper(c *HelperCommon, host *HostHelper) *GithubStatusHelper {
	return &GithubStatusHelper{c: c, host: host}
}

// Show renders the cached content into the status main view, kicking off a fetch
// (behind a "fetching" placeholder) the first time it's called for a repo.
func (self *GithubStatusHelper) Show() {
	self.InvalidateIfRepoChanged()

	if self.fetched {
		self.render(self.content())
		return
	}

	self.render(self.c.Tr.FetchingGithubStatus)
	self.fetch()
}

// Refresh re-fetches the content for the current repo, swapping it in when it
// arrives without clearing the panel in the meantime. It's a no-op unless the
// status panel is currently showing that content, so the background routine that
// calls it never hits GitHub while the panel isn't visible.
//
// The cache stays marked as fetched for the duration: a render landing while the
// re-fetch is in flight then keeps showing the content we already have, rather
// than throwing the user back to the "fetching" placeholder every interval.
func (self *GithubStatusHelper) Refresh() {
	self.InvalidateIfRepoChanged()

	if !self.statusMainShowsGithubStatus() {
		return
	}

	self.fetch()
}

// InvalidateIfRepoChanged drops the cache when the current repo no longer
// matches the one the cache was populated for. It's exposed so the status
// controller can keep the cache keyed to the current repo even on the path where
// it shows the dashboard instead (non-GitHub repos).
func (self *GithubStatusHelper) InvalidateIfRepoChanged() {
	repoPath := self.c.Git().RepoPaths.RepoPath()
	if repoPath != self.repoPath {
		self.repoPath = repoPath
		self.result = githubStatusResult{}
		self.fetched = false
		self.fetching = false
	}
}

func (self *GithubStatusHelper) fetch() {
	if self.fetching {
		return
	}
	self.fetching = true

	fetchRepoPath := self.repoPath
	self.c.OnWorker(func(_ gocui.Task) error {
		result := self.fetchResult()

		self.c.OnUIThread(func() error {
			// Discard the result if the user switched repos while we were fetching.
			if self.repoPath != fetchRepoPath {
				return nil
			}
			self.fetching = false
			self.fetched = true
			self.result = result

			if result.deploymentsErr != nil {
				self.c.Log.Error("error fetching deployments from GitHub: " + result.deploymentsErr.Error())
			}
			if result.pullRequestsErr != nil {
				self.c.Log.Error("error fetching pull requests from GitHub: " + result.pullRequestsErr.Error())
			}

			// Only render if the status panel is still showing this content; the user
			// may have navigated away or switched to the all-branches log (which
			// renders into the same main view) while we were fetching.
			if self.statusMainShowsGithubStatus() {
				self.render(self.content())
			}
			return nil
		})
		return nil
	})
}

// fetchResult runs on a worker. It resolves the GitHub base remote and auth token
// (which shells out to git and reads gh's config) and performs the network requests.
// It deliberately stops at the data: the content is laid out to fit the width of the
// main view, which only the UI thread may read.
func (self *GithubStatusHelper) fetchResult() githubStatusResult {
	serviceInfo, token, ok := self.host.GithubBaseRemote()
	if !ok {
		return githubStatusResult{notAuthenticated: true}
	}

	var result githubStatusResult

	// The two queries are independent and the panel shows their results together,
	// so running them concurrently halves the time to first render. Each section
	// reports its own failure, so one going down doesn't take the other with it.
	var wg sync.WaitGroup
	wg.Add(2)
	go utils.Safe(func() {
		defer wg.Done()
		result.deployments, result.deploymentsErr = self.c.Git().GitHub.FetchDeployments(&serviceInfo, token)
	})
	go utils.Safe(func() {
		defer wg.Done()
		result.pullRequests, result.pullRequestsErr = self.c.Git().GitHub.FetchOpenPullRequests(&serviceInfo, token)
	})
	wg.Wait()

	return result
}

// content lays the last fetch out for display. It runs on the UI thread, where the
// width of the main view is safe to read.
func (self *GithubStatusHelper) content() string {
	if self.result.notAuthenticated {
		return self.c.Tr.GithubNotAuthenticated
	}

	return presentation.StatusSection(self.c.Tr.DeploymentsTitle, self.deploymentsBody()) +
		"\n\n" +
		presentation.StatusSection(self.c.Tr.OpenPullRequestsTitle, self.pullRequestsBody())
}

func (self *GithubStatusHelper) deploymentsBody() string {
	switch {
	case self.result.deploymentsErr != nil:
		return fmt.Sprintf(self.c.Tr.FetchingDeploymentsError, self.result.deploymentsErr.Error())
	case len(self.result.deployments) == 0:
		return self.c.Tr.NoDeploymentsFound
	default:
		return presentation.GetDeploymentsContent(self.result.deployments)
	}
}

func (self *GithubStatusHelper) pullRequestsBody() string {
	switch {
	case self.result.pullRequestsErr != nil:
		return fmt.Sprintf(self.c.Tr.FetchingOpenPullRequestsError, self.result.pullRequestsErr.Error())
	case len(self.result.pullRequests) == 0:
		return self.c.Tr.NoOpenPullRequestsFound
	default:
		return presentation.GetOpenPullRequestsContent(
			self.result.pullRequests, self.c.Tr, self.c.Views().Main.InnerWidth(),
		)
	}
}

// statusMainShowsGithubStatus reports whether the status panel is focused and its
// main view is currently showing the deployments/pull requests content (as opposed
// to the all-branches log, which the user can switch to with a keybinding and which
// renders into the same main view with a different title).
func (self *GithubStatusHelper) statusMainShowsGithubStatus() bool {
	return self.c.Context().IsCurrent(self.c.Contexts().Status) &&
		self.c.Views().Main.Title == self.c.Tr.StatusTitle
}

func (self *GithubStatusHelper) render(str string) {
	self.c.RenderToMainViews(types.RefreshMainOpts{
		Pair: self.c.MainViewPairs().Normal,
		Main: &types.ViewUpdateOpts{
			Title: self.c.Tr.StatusTitle,
			Task:  self.renderTask(str),
		},
	})
}

// renderTask keeps the user's scroll position when we're replacing content we
// already have on screen, which is what happens on every refresh and whenever the
// background routine swaps in a newer fetch underneath them; resetting the origin
// there would drag them back to the top mid-scroll. Content arriving in a main view
// that was showing something else — the all-branches log, or another repo's, which
// is what an unfetched cache means here — starts at the top instead, since the
// origin it would otherwise inherit belongs to content that's now gone.
func (self *GithubStatusHelper) renderTask(str string) types.UpdateTask {
	if self.fetched && self.c.Views().Main.Title == self.c.Tr.StatusTitle {
		return types.NewRenderStringWithoutScrollTask(str)
	}

	return types.NewRenderStringTask(str)
}
