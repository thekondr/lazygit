package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var OpenPullRequestTriangular = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Open up a pull request, triangular",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().OS.OpenLink = "echo {{link}} > /tmp/openlink"
	},
	SetupRepo: func(shell *Shell) {
		shell.SetConfig("push.default", "current")

		// Create an initial commit ('git branch set-upstream-to' bails out otherwise)
		shell.CreateFileAndAdd("file", "content1")
		shell.Commit("one")

		// Create a new branch and a remote that has that branch
		shell.NewBranch("main")
		shell.CloneIntoRemote("upstream")

		// Create another branch and a second remote. The first remote doesn't have this branch.
		shell.NewBranch("feature")
		shell.CloneIntoRemote("origin")

		// To allow a pull request to be created from a branch, it must have an upstream set.
		shell.SetBranchUpstream("feature", "upstream/main")

		shell.RunCommand([]string{"git", "remote", "set-url", "origin", "https://github.com/my-personal-fork/lazygit"})
		shell.RunCommand([]string{"git", "remote", "set-url", "upstream", "https://github.com/jesseduffield/lazygit"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// Open a PR for the current branch (i.e. 'feature')
		t.Views().
			Branches().
			Focus().
			Press(keys.Branches.CreatePullRequest)

		// Verify that the expected URL is used (by checking the openlink file)
		//
		// Please note that when targeting a different remote - like it's done here in this test -
		// the link is not yet correct. Thus, this test is expected to fail once this is fixed.
		t.FileSystem().FileContent(
			"/tmp/openlink",
			// EXPECTED:
			// Equals("https://github.com/jesseduffield/lazygit/compare/main...my-personal-fork:lazygit:feature?expand=1\n"))
			Equals("https://github.com/my-personal-fork/lazygit/compare/main...feature?expand=1\n"))
	},
})
