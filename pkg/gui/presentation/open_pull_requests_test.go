package presentation

import (
	"strings"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestGetOpenPullRequestsContent(t *testing.T) {
	prs := []*models.GithubOpenPullRequest{
		{
			Number:      42,
			Title:       "Add a thing",
			Url:         "https://github.com/o/r/pull/42",
			Author:      "brramos",
			HeadRefName: "feature/thing",
			IsDraft:     false,
			UpdatedAt:   time.Now().Add(-2 * time.Hour),
		},
		{
			Number:      7,
			Title:       "Another thing",
			Url:         "https://github.com/o/r/pull/7",
			Author:      "someone",
			HeadRefName: "feature/other",
			IsDraft:     true,
			UpdatedAt:   time.Now().Add(-3 * time.Hour),
		},
	}

	lines := strings.Split(GetOpenPullRequestsContent(prs, i18n.EnglishTranslationSet(), 120), "\n")

	assert.Len(t, lines, len(prs))

	for i, line := range lines {
		// The whole row must sit inside an OSC 8 hyperlink to its pull request, so
		// that clicking anywhere on it (including the padding between columns) opens
		// the pull request rather than nothing.
		assert.True(t, strings.HasPrefix(line, "\x1b]8;;"+prs[i].Url+"\x1b\\"),
			"row %d is not opened by a hyperlink to %s: %q", i, prs[i].Url, line)
		assert.True(t, strings.HasSuffix(line, "\x1b]8;;\x1b\\"),
			"row %d is not closed by a hyperlink terminator: %q", i, line)

		assert.NotContains(t, utils.Decolorise(line), prs[i].Url)
	}

	assert.Contains(t, utils.Decolorise(lines[0]), "● open")
	assert.Contains(t, utils.Decolorise(lines[0]), "#42")
	assert.Contains(t, utils.Decolorise(lines[0]), "Add a thing")
	assert.Contains(t, utils.Decolorise(lines[0]), "@brramos")
	assert.Contains(t, utils.Decolorise(lines[0]), "feature/thing")

	assert.Contains(t, utils.Decolorise(lines[1]), "○ draft")
	assert.Contains(t, utils.Decolorise(lines[1]), "#7")
}

func TestGetOpenPullRequestsContentWithoutAuthor(t *testing.T) {
	// A pull request whose author account has been deleted has no login to show.
	prs := []*models.GithubOpenPullRequest{
		{
			Number:      1,
			Title:       "Orphaned",
			Url:         "https://github.com/o/r/pull/1",
			Author:      "",
			HeadRefName: "orphan",
			UpdatedAt:   time.Now().Add(-time.Hour),
		},
	}

	content := utils.Decolorise(GetOpenPullRequestsContent(prs, i18n.EnglishTranslationSet(), 120))

	assert.NotContains(t, content, "@")
	assert.Contains(t, content, "Orphaned")
}

func TestGetOpenPullRequestsContentFitsTheWidth(t *testing.T) {
	// A pull request with a title and a branch name far longer than any panel, so
	// that the columns are bounded by the width rather than by their content.
	prs := []*models.GithubOpenPullRequest{
		{
			Number:      42,
			Title:       strings.Repeat("a very long title ", 20),
			Url:         "https://github.com/o/r/pull/42",
			Author:      "brramos",
			HeadRefName: strings.Repeat("very-long-branch-", 10),
			UpdatedAt:   time.Now().Add(-2 * time.Hour),
		},
		{
			Number:      7,
			Title:       "Short one",
			Url:         "https://github.com/o/r/pull/7",
			Author:      "someone",
			HeadRefName: "short",
			IsDraft:     true,
			UpdatedAt:   time.Now().Add(-3 * time.Hour),
		},
	}

	for _, width := range []int{50, 60, 70, 80, 100, 140, 200} {
		content := GetOpenPullRequestsContent(prs, i18n.EnglishTranslationSet(), width)

		for _, line := range strings.Split(content, "\n") {
			// Every column is padded to its widest cell, so it's not enough for the long
			// row to fit: the short one is padded out to the same width and must fit too.
			assert.LessOrEqual(t, utils.StringWidth(utils.Decolorise(line)), width,
				"at width %d, a row overflows the panel: %q", width, utils.Decolorise(line))
		}
	}
}
