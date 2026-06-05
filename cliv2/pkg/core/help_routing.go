package core

import (
	"bytes"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/snyk/cli/cliv2/pkg/helpdocs"
	"github.com/snyk/go-application-framework/pkg/utils"
)

var defaultCobraHelpFunc func(*cobra.Command, []string)

var globalRootCommand *cobra.Command

func init() {
	defaultCobraHelpFunc = (&cobra.Command{}).HelpFunc()
}

var runLegacyHelp = func() error {
	args := utils.RemoveSimilar(os.Args[1:], "--")
	args = append(args, "--help")
	return defaultCmd(args)
}

func help(c *cobra.Command, _ []string) error {
	helpProvided = true

	root := globalRootCommand
	if root == nil && c != nil {
		root = c.Root()
	}

	segments := helpCommandSegments(c, root)
	if helpdocs.HasUserDoc(segments) {
		return runLegacyHelp()
	}

	target := resolveHelpTargetForCobra(c, root)
	if target == nil {
		return runLegacyHelp()
	}

	if helpdocs.HasUserDoc(commandSegmentsFromCobra(target)) {
		return runLegacyHelp()
	}

	return renderCobraHelp(target)
}

// helpCommandSegments resolves the command path used for user-doc lookup from argv first,
// then from the Cobra command context.
func helpCommandSegments(c *cobra.Command, root *cobra.Command) []string {
	if root == nil {
		return commandSegmentsFromCobra(c)
	}

	args := helpTargetArgs(os.Args[1:])
	if len(args) > 0 && args[0] == "help" {
		args = args[1:]
	}
	if len(args) > 0 {
		if cmd, _, err := root.Find(args); err == nil && cmd != nil && cmd != root {
			return commandSegmentsFromCobra(cmd)
		}
		return args
	}

	return commandSegmentsFromCobra(c)
}

// resolveHelpTargetForCobra returns the Cobra command to render when no user-doc exists.
// Unknown command names (e.g. snyk help hello) return nil so legacy README help is used.
func resolveHelpTargetForCobra(c *cobra.Command, root *cobra.Command) *cobra.Command {
	if root == nil {
		return nil
	}

	args := helpTargetArgs(os.Args[1:])
	if len(args) > 0 && args[0] == "help" {
		args = args[1:]
	}

	if len(args) > 0 {
		cmd, _, err := root.Find(args)
		if err == nil && cmd != nil && cmd != root && cmd.Name() != "help" {
			return cmd
		}
		return nil
	}

	if c != nil && c != root && c.Name() != "help" {
		return c
	}

	return nil
}

func renderCobraHelp(cmd *cobra.Command) error {
	cmd.SetHelpFunc(defaultCobraHelpFunc)
	return cmd.Help()
}

func resolveHelpCommand(root *cobra.Command) *cobra.Command {
	if root == nil {
		return nil
	}
	args := helpTargetArgs(os.Args[1:])
	if len(args) == 0 {
		return nil
	}
	cmd, _, err := root.Find(args)
	if err != nil {
		return nil
	}
	return cmd
}

func commandSegmentsFromCobra(cmd *cobra.Command) []string {
	if cmd == nil {
		return nil
	}
	root := cmd.Root()
	if cmd == root || cmd.Name() == "help" {
		return nil
	}
	var segments []string
	for cur := cmd; cur != nil && cur != root; cur = cur.Parent() {
		if cur.Name() == "help" {
			continue
		}
		segments = append([]string{cur.Name()}, segments...)
	}
	return segments
}

func helpTargetArgs(argv []string) []string {
	var out []string
	for _, arg := range argv {
		if isHelpFlag(arg) {
			continue
		}
		if strings.HasPrefix(arg, "--help=") {
			out = append(out, strings.TrimPrefix(arg, "--help="))
			continue
		}
		if strings.HasPrefix(arg, "-") {
			continue
		}
		out = append(out, arg)
	}
	return out
}

func isHelpFlag(arg string) bool {
	// -help is a legacy cliv1 flag
	return arg == "--help" || arg == "-h" || arg == "-help"
}

func renderCobraHelpToBuffer(cmd *cobra.Command) (string, error) {
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	err := renderCobraHelp(cmd)
	return buf.String(), err
}
