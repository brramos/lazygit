package presentation

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// GetOpenPullRequestsContent renders the open pull request rows shown in the
// status panel's main view, laid out to fit a panel of the given width.
//
// Each row is wrapped in an OSC 8 hyperlink to its pull request: gocui records the
// link against every cell it covers and opens it in the browser when the cell is
// clicked, so the whole row is clickable. The row is hyperlinked after the columns
// are padded rather than cell by cell, so that the padding between columns is
// clickable too.
func GetOpenPullRequestsContent(prs []*models.GithubOpenPullRequest, tr *i18n.TranslationSet, width int) string {
	titleWidth, branchWidth := pullRequestColumnWidths(prs, tr, width)

	rows := lo.Map(prs, func(pr *models.GithubOpenPullRequest, _ int) []string {
		return pullRequestRow(pr, tr, titleWidth, branchWidth)
	})

	lines, _ := utils.RenderDisplayStrings(rows, nil)

	return strings.Join(lo.Map(lines, func(line string, i int) string {
		return style.PrintHyperlink(line, prs[i].Url)
	}), "\n")
}

// Below these the columns aren't worth showing at all, so a panel too narrow to
// give them this much gets rows that overflow it rather than rows of ellipses.
const (
	minPullRequestTitleWidth  = 20
	minPullRequestBranchWidth = 10
)

// pullRequestColumnWidths divides the panel between the title and the branch name,
// the two columns that can be arbitrarily long. RenderDisplayStrings pads every
// column to its widest cell, so left alone a single long title pushes every row
// past the edge of the panel, not just its own. The rest of the row is short and
// bounded by its content, so we measure it and share out what's left, giving the
// title the larger part of it as the thing that actually identifies the pull
// request.
// A branch width of 0 means the panel is too narrow to carry the column at all, and
// the row leaves it out.
func pullRequestColumnWidths(prs []*models.GithubOpenPullRequest, tr *i18n.TranslationSet, width int) (int, int) {
	measure := func(cell func(*models.GithubOpenPullRequest) string) int {
		return lo.Max(lo.Map(prs, func(pr *models.GithubOpenPullRequest, _ int) int {
			return utils.StringWidth(cell(pr))
		}))
	}

	fixed := pullRequestIndentWidth +
		measure(func(pr *models.GithubOpenPullRequest) string { return pullRequestStateText(pr, tr) }) +
		measure(pullRequestNumberText) +
		measure(pullRequestAuthorText) +
		measure(pullRequestUpdatedText)

	available := width - fixed - pullRequestColumnGaps
	naturalTitle := measure(func(pr *models.GithubOpenPullRequest) string { return pr.Title })
	naturalBranch := measure(func(pr *models.GithubOpenPullRequest) string { return pr.HeadRefName })

	if naturalTitle+naturalBranch <= available {
		return naturalTitle, naturalBranch
	}

	// If there isn't room to say anything worthwhile in both columns, drop the branch
	// name rather than overflow the panel: it's the more expendable of the two, and
	// the title inherits its column along with the gap that went with it.
	if available < minPullRequestTitleWidth+minPullRequestBranchWidth {
		return max(width-fixed-(pullRequestColumnGaps-1), minPullRequestTitleWidth), 0
	}

	// Otherwise one of them merely has to give. Offer the branch name a third, which
	// is enough for most of them, and the title the rest, as the thing that actually
	// identifies the pull request. Then hand back whatever the title didn't need, so
	// that a panel with room to spare doesn't truncate a branch name for nothing.
	branchWidth := min(naturalBranch, max(available/3, minPullRequestBranchWidth))
	titleWidth := min(naturalTitle, max(available-branchWidth, minPullRequestTitleWidth))
	branchWidth = min(naturalBranch, max(available-titleWidth, branchWidth))

	return titleWidth, branchWidth
}

const (
	pullRequestIndentWidth = 2
	// RenderDisplayStrings puts a single space after every column but the last
	pullRequestColumnGaps = 5
)

func pullRequestRow(pr *models.GithubOpenPullRequest, tr *i18n.TranslationSet, titleWidth int, branchWidth int) []string {
	// Leaving the cell empty in every row is how a column is dropped: RenderDisplayStrings
	// excludes the ones that are blank throughout, and reclaims the gap that followed.
	branch := ""
	if branchWidth > 0 {
		branch = utils.TruncateWithEllipsis(pr.HeadRefName, branchWidth)
	}

	return []string{
		strings.Repeat(" ", pullRequestIndentWidth) + pullRequestStateStyle(pr).Sprint(pullRequestStateText(pr, tr)),
		style.FgCyan.Sprint(pullRequestNumberText(pr)),
		utils.TruncateWithEllipsis(pr.Title, titleWidth),
		pullRequestAuthorText(pr),
		branch,
		pullRequestUpdatedText(pr),
	}
}

func pullRequestStateText(pr *models.GithubOpenPullRequest, tr *i18n.TranslationSet) string {
	if pr.IsDraft {
		return "○ " + tr.PullRequestDraft
	}
	return "● " + tr.PullRequestOpen
}

func pullRequestNumberText(pr *models.GithubOpenPullRequest) string {
	return fmt.Sprintf("#%d", pr.Number)
}

func pullRequestAuthorText(pr *models.GithubOpenPullRequest) string {
	if pr.Author == "" {
		return ""
	}
	return "@" + pr.Author
}

func pullRequestUpdatedText(pr *models.GithubOpenPullRequest) string {
	if pr.UpdatedAt.IsZero() {
		return ""
	}
	return utils.UnixToTimeAgo(pr.UpdatedAt.Unix())
}

func pullRequestStateStyle(pr *models.GithubOpenPullRequest) style.TextStyle {
	if pr.IsDraft {
		return style.FgDefault
	}
	return style.FgGreen
}
