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

	lines := strings.Split(GetOpenPullRequestsContent(prs, i18n.EnglishTranslationSet()), "\n")

	assert.Len(t, lines, len(prs))

	for i, line := range lines {
		// The whole row must sit inside an OSC 8 hyperlink to its pull request, so
		// that clicking anywhere on it (including the padding between columns) opens
		// the pull request rather than nothing.
		assert.True(t, strings.HasPrefix(line, "\x1b]8;;"+prs[i].Url+"\x1b\\"),
			"row %d is not opened by a hyperlink to %s: %q", i, prs[i].Url, line)
		assert.True(t, strings.HasSuffix(line, "\x1b]8;;\x1b\\"),
			"row %d is not closed by a hyperlink terminator: %q", i, line)

		// The URL must not show up in the visible text: the main view auto-renders
		// bare URLs as hyperlinks, which would override the link we just set.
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

	content := utils.Decolorise(GetOpenPullRequestsContent(prs, i18n.EnglishTranslationSet()))

	assert.NotContains(t, content, "@")
	assert.Contains(t, content, "Orphaned")
}
