package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DeleteRemoteBranchTriangular = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Delete a remote branch triangular",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
	},
	SetupRepo: func(shell *Shell) {
		shell.SetConfig("push.default", "current")
		// shell.SetConfig("remote.pushDefault", "downstream")

		// Create an initial commit ('git branch set-upstream-to' bails out otherwise)
		shell.CreateFileAndAdd("file", "content1")
		shell.Commit("one")

		// Create a new branch and a remote that has that branch
		shell.CloneIntoRemote("upstream")

		// Create another branch and a second remote. The first remote doesn't have this branch.
		shell.NewBranch("old-feature")
		shell.Checkout("master")
		shell.CloneIntoRemote("downstream")

		shell.SetConfig("branch.old-feature.pushRemote", "downstream")
		shell.SetBranchUpstream("old-feature", "upstream/master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("master").IsSelected(),
				Contains("old-feature"),
			).
			SelectNextItem().
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().
					Menu().
					Title(Equals("Delete branch 'old-feature'?")).
					Select(Contains("Delete remote branch")).
					Confirm()
			}).
			Tap(func() {
				t.ExpectPopup().
					Confirmation().
					Title(Equals("Delete branch 'old-feature'?")).
					Content(Equals("Are you sure you want to delete the remote branch 'old-feature' from 'downstream'?")).
					Confirm()
			}).
			Lines(
				Contains("master"),
				Contains("old-feature").IsSelected(),
			)
	},
})
