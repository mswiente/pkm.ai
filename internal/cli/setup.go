package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mswiente/pkm.ai/internal/skill"
	"github.com/spf13/cobra"
)

// newSetupCommand installs the PKM skills. It does not touch ~/.claude/CLAUDE.md:
// the global Claude instructions are maintained elsewhere, and that file may be a symlink.
func newSetupCommand() *cobra.Command {
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Install the PKM skills for Claude Code",
		Long: `Installs the PKM skills as Claude Code commands.

  pkm setup              # install skills
  pkm setup --dry-run    # show what would be installed without making changes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSkillsInstall(dryRun)
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be installed without making changes")

	return cmd
}

func runSkillsInstall(dryRun bool) error {
	if dryRun {
		skills, err := skill.List()
		if err != nil {
			return err
		}
		home, _ := os.UserHomeDir()
		dir := filepath.Join(home, ".claude", "commands")
		for _, s := range skills {
			fmt.Printf("[dry-run] Would install /%s → %s/%s.md\n", s.Name, dir, s.Name)
		}
		return nil
	}
	return skill.Install("")
}
