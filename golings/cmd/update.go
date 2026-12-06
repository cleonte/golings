package cmd

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/cleonte/golings"
	"github.com/cleonte/golings/golings/doctor"
	"github.com/cleonte/golings/golings/workspace"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

// UpdateCmd brings an existing exercises folder up to date with the exercises of
// this version of golings.
func UpdateCmd(src fs.FS, root string) *cobra.Command {
	var dryRun bool
	updateCmd := &cobra.Command{
		Use:   "update",
		Short: "Add the exercises of this version that your folder does not have yet",
		Long: `A new version of golings can bring new exercises, and your exercises folder, made
by an older version, does not know about them. update adds them to the folder and to
info.toml, each one where it belongs in the order of the course.

It never writes over a file you have changed, because that may be your work. A
single-file exercise you have not touched is replaced by its newer version. A
go.mod from golings 1.4 or older says "golings-exercises": update changes the
module line to the one the exercises with several packages need. It
keeps a copy of info.toml as info.toml.bak. The README of a topic is replaced by
its newer text. To get the newer version of an exercise you changed, use
'golings reset <name>', which loses your changes to it.

Use --dry-run to see what it would do.`,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(_ *cobra.Command, _ []string) error {
			res, err := workspace.Update(src, root, dryRun)
			if err != nil {
				color.Red("Cannot update: %v (run it from the folder with info.toml)", err)
				return err
			}
			printUpdate(res, dryRun)
			return nil
		},
	}
	updateCmd.Flags().BoolVar(&dryRun, "dry-run", false, "only say what would be added or replaced")
	return updateCmd
}

func printUpdate(res workspace.UpdateResult, dryRun bool) {
	if len(res.Added) == 0 && res.Readmes == 0 && len(res.Refreshed) == 0 && len(res.Newer) == 0 && res.Module == "" {
		color.Green("Your exercises are up to date with this version of golings.")
		return
	}
	if res.Module != "" {
		verb := "Changed"
		if dryRun {
			verb = "Would change"
		}
		_, _ = fmt.Fprintf(color.Output, "%s the module line of go.mod from %q to %q, which the exercises with several packages need.\n", verb, res.Module, doctor.ExercisesModule)
		if !dryRun {
			color.White("Your earlier go.mod is go.mod.bak.")
		}
	}
	if len(res.Added) > 0 {
		verb := "Added"
		if dryRun {
			verb = "Would add"
		}
		topic := ""
		color.Green("%s %d new exercises:", verb, len(res.Added))
		for _, ex := range res.Added {
			if ex.Topic() != topic {
				topic = ex.Topic()
				color.Cyan("\n  %s", topic)
			}
			_, _ = fmt.Fprintf(color.Output, "    %-24s %s\n", ex.Name, ex.Mode)
		}
		_, _ = fmt.Fprintln(color.Output)
		if !dryRun {
			color.White("They are in the order of the course. Your earlier info.toml is info.toml.bak.")
		}
	}
	if res.Readmes > 0 {
		verb := "Replaced"
		if dryRun {
			verb = "Would replace"
		}
		_, _ = fmt.Fprintf(color.Output, "%s %d README files with their newer text.\n", verb, res.Readmes)
	}
	if len(res.Refreshed) > 0 {
		verb := "Replaced"
		if dryRun {
			verb = "Would replace"
		}
		_, _ = fmt.Fprintf(color.Output, "%s the file of %d exercises you had not started: %s\n", verb, len(res.Refreshed), workspace.Describe(res.Refreshed))
	}
	if len(res.Newer) > 0 {
		color.Yellow("%d exercises have a newer file that was not applied, because you changed the old one: %s", len(res.Newer), strings.Join(res.Newer, ", "))
		color.White("`golings reset <name>` brings the newer file, and loses your changes to it.")
	}
}

// newExercises is how many exercises this version of golings has that the
// folder of the info file does not list yet.
func newExercises(infoFile string) int {
	return len(workspace.Missing(golings.FS, filepath.Dir(infoFile)))
}

// noticeNewExercises prints one line, in yellow, when the folder is behind this
// version of golings. It is shown by run, list and watch.
func noticeNewExercises(infoFile string) {
	if n := newExercises(infoFile); n > 0 {
		color.Yellow("This version of golings has %d exercises that your folder does not have yet: run `golings update`.", n)
	}
}
