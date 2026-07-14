package presentation

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// GetOpenPullRequestsContent renders the open pull request rows shown in the
// status panel's main view. Each row is wrapped in an OSC 8 hyperlink to its pull
// request: gocui records the link against every cell it covers and opens it in the
// browser when the cell is clicked, so the whole row is clickable. The row is
// hyperlinked after the columns are padded rather than cell by cell, so that the
// padding between columns is clickable too.
//
// The pull request's URL must not appear in the row's visible text: the main view
// has AutoRenderHyperLinks set, which would then link that run of text to itself
// and override the link to the pull request.
func GetOpenPullRequestsContent(prs []*models.GithubOpenPullRequest, tr *i18n.TranslationSet) string {
	rows := lo.Map(prs, func(pr *models.GithubOpenPullRequest, _ int) []string {
		return pullRequestRow(pr, tr)
	})

	lines, _ := utils.RenderDisplayStrings(rows, nil)

	return strings.Join(lo.Map(lines, func(line string, i int) string {
		return style.PrintHyperlink(line, prs[i].Url)
	}), "\n")
}

// Columns are padded to their widest cell, so a single long title or branch name
// would otherwise stretch every row far past the width of the panel and wrap.
const (
	pullRequestTitleLimit  = 60
	pullRequestBranchLimit = 30
)

func pullRequestRow(pr *models.GithubOpenPullRequest, tr *i18n.TranslationSet) []string {
	state := pullRequestStateStyle(pr).Sprint(pullRequestStateSymbol(pr) + " " + pullRequestStateLabel(pr, tr))

	author := ""
	if pr.Author != "" {
		author = "@" + pr.Author
	}

	updated := ""
	if !pr.UpdatedAt.IsZero() {
		updated = utils.UnixToTimeAgo(pr.UpdatedAt.Unix())
	}

	return []string{
		"  " + state,
		style.FgCyan.Sprintf("#%d", pr.Number),
		utils.TruncateWithEllipsis(pr.Title, pullRequestTitleLimit),
		author,
		utils.TruncateWithEllipsis(pr.HeadRefName, pullRequestBranchLimit),
		updated,
	}
}

func pullRequestStateLabel(pr *models.GithubOpenPullRequest, tr *i18n.TranslationSet) string {
	if pr.IsDraft {
		return tr.PullRequestDraft
	}
	return tr.PullRequestOpen
}

func pullRequestStateSymbol(pr *models.GithubOpenPullRequest) string {
	if pr.IsDraft {
		return "○"
	}
	return "●"
}

func pullRequestStateStyle(pr *models.GithubOpenPullRequest) style.TextStyle {
	if pr.IsDraft {
		return style.FgDefault
	}
	return style.FgGreen
}
