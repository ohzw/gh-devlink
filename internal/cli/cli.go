// Package cli defines the gh-devlink commands.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"strings"

	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/cli/go-gh/v2/pkg/tableprinter"
	"github.com/cli/go-gh/v2/pkg/term"
	"github.com/spf13/cobra"

	"github.com/ohzw/gh-devlink/internal/github"
)

type options struct {
	repo string
	json bool
	prs  []string
}

// Execute runs the command line and returns the process exit code.
func Execute() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := newRootCmd().ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "gh-devlink:", err)
		return 1
	}
	return 0
}

func newRootCmd() *cobra.Command {
	o := &options{}
	root := &cobra.Command{
		Use:         "devlink",
		Annotations: map[string]string{cobra.CommandDisplayNameAnnotation: "gh devlink"},
		Short:       "Link pull requests to an issue's Development section",
		Long: `Link pull requests to an issue's Development section, unlink them, or list them.

A linked pull request closes the issue when it is merged into the default
branch, the same as "Closes #N" in its body, but the body is left unchanged.`,
		Example: `  gh devlink add 49 --pr 52
  gh devlink add 49 --pr 52 --pr 53
  gh devlink add 49 --pr 52,53
  gh devlink remove 49 --pr 52
  gh devlink list 49
  gh devlink list 49 -R owner/repo --json`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			return fmt.Errorf("unknown command %q; run 'gh devlink --help' for usage", args[0])
		},
		SilenceUsage:  true,
		SilenceErrors: true,
		CompletionOptions: cobra.CompletionOptions{
			HiddenDefaultCmd: true,
		},
	}
	root.PersistentFlags().StringVarP(&o.repo, "repo", "R", "", "Select another repository using the [HOST/]OWNER/REPO format")
	root.AddCommand(newLinkCmd(o, false), newLinkCmd(o, true), newListCmd(o))
	return root
}

func newLinkCmd(o *options, remove bool) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add <issue> --pr <number>...",
		Short: fmt.Sprintf("Link pull requests to an issue (up to %d at a time)", github.MaxPRs),
		Args:  linkArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLink(cmd, o, args[0], remove)
		},
	}
	if remove {
		cmd.Use = "remove <issue> --pr <number>..."
		cmd.Aliases = []string{"rm"}
		cmd.Short = fmt.Sprintf("Unlink pull requests from an issue (up to %d at a time)", github.MaxPRs)
		cmd.Long = `Unlink pull requests from an issue.

A pull request linked by a closing keyword in its body, such as "Closes #N",
stays linked until the keyword is removed from the body.`
	}
	cmd.Flags().StringSliceVar(&o.prs, "pr", nil, "Pull request `number`; repeat the flag or separate numbers with commas")
	_ = cmd.MarkFlagRequired("pr")
	return cmd
}

// linkArgs accepts exactly the issue number. Extra arguments are most likely
// pull requests given without --pr, so the error shows the intended command.
func linkArgs(cmd *cobra.Command, args []string) error {
	switch len(args) {
	case 0:
		return fmt.Errorf("missing the issue number; usage: gh devlink %s", cmd.Use)
	case 1:
		return nil
	default:
		return fmt.Errorf("unexpected argument %q: pass pull requests with --pr, as in 'gh devlink %s %s --pr %s'",
			args[1], cmd.Name(), args[0], strings.Join(args[1:], ","))
	}
}

func newListCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list <issue>",
		Aliases: []string{"ls"},
		Short:   "List the pull requests in an issue's Development section",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runList(cmd, o, args[0])
		},
	}
	cmd.Flags().BoolVar(&o.json, "json", false, "Output JSON")
	return cmd
}

var numberRe = regexp.MustCompile(`^#?0*([1-9][0-9]*)$`)

// parseNumber accepts "52", "#52", and "052".
func parseNumber(s string) (int, error) {
	m := numberRe.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("invalid number %q", s)
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, fmt.Errorf("invalid number %q", s)
	}
	return n, nil
}

// parsePRs parses the pull request numbers, dropping repeats.
func parsePRs(args []string) ([]int, error) {
	var prs []int
	seen := make(map[int]bool, len(args))
	for _, a := range args {
		n, err := parseNumber(a)
		if err != nil {
			return nil, err
		}
		if !seen[n] {
			seen[n] = true
			prs = append(prs, n)
		}
	}
	if len(prs) > github.MaxPRs {
		return nil, fmt.Errorf("too many pull requests (%d): GitHub accepts up to %d at a time", len(prs), github.MaxPRs)
	}
	return prs, nil
}

func newClient(o *options) (*github.Client, error) {
	var r repository.Repository
	var err error
	if o.repo != "" {
		if r, err = repository.Parse(o.repo); err != nil {
			return nil, fmt.Errorf("invalid --repo %q: %w", o.repo, err)
		}
	} else if r, err = repository.Current(); err != nil {
		return nil, fmt.Errorf("could not determine the repository (run inside a GitHub repository, pass -R owner/repo, or set GH_REPO): %w", err)
	}
	return github.NewClient(r)
}

func runLink(cmd *cobra.Command, o *options, issueArg string, remove bool) error {
	issue, err := parseNumber(issueArg)
	if err != nil {
		return err
	}
	prs, err := parsePRs(o.prs)
	if err != nil {
		return err
	}
	c, err := newClient(o)
	if err != nil {
		return err
	}
	ctx := cmd.Context()
	issueID, prIDs, err := c.IDs(ctx, issue, prs)
	if err != nil {
		return err
	}
	if remove {
		// GitHub rejects the whole request when one of the pull requests is
		// linked by a closing keyword, so leave those out; verify reports them.
		linked, err := c.LinkedPRs(ctx, issue)
		if err != nil {
			return err
		}
		prIDs = withoutKeywordLinked(c.Repo(), prs, prIDs, linked)
	}
	if len(prIDs) > 0 {
		if err := c.Link(ctx, issueID, prIDs, remove); err != nil {
			return err
		}
	}
	// Read the links back to confirm the request took effect.
	linked, err := c.LinkedPRs(ctx, issue)
	if err != nil {
		return err
	}
	done, failed := verify(c.Repo(), issue, prs, linked, remove)
	out := cmd.OutOrStdout()
	for _, n := range done {
		if remove {
			fmt.Fprintf(out, "Unlinked pull request #%d from issue #%d in %s\n", n, issue, c.Repo())
		} else {
			fmt.Fprintf(out, "Linked pull request #%d to issue #%d in %s\n", n, issue, c.Repo())
		}
	}
	return errors.Join(failed...)
}

// withoutKeywordLinked returns prIDs minus the pull requests that linked
// shows as linked by a closing keyword. prIDs[i] is the ID of prs[i].
func withoutKeywordLinked(repo string, prs []int, prIDs []string, linked []github.PR) []string {
	keyword := make(map[int]bool)
	for _, p := range linked {
		if !p.Manual && strings.EqualFold(p.Repo, repo) {
			keyword[p.Number] = true
		}
	}
	var ids []string
	for i, n := range prs {
		if !keyword[n] {
			ids = append(ids, prIDs[i])
		}
	}
	return ids
}

// verify splits prs into those whose link now matches the request and errors
// for the rest, based on linked, the issue's links read back after the change.
func verify(repo string, issue int, prs []int, linked []github.PR, remove bool) ([]int, []error) {
	byNumber := make(map[int]github.PR, len(linked))
	for _, p := range linked {
		if strings.EqualFold(p.Repo, repo) {
			byNumber[p.Number] = p
		}
	}
	var done []int
	var failed []error
	for _, n := range prs {
		p, present := byNumber[n]
		switch {
		case !remove && !present:
			failed = append(failed, fmt.Errorf("pull request #%d is not linked to issue #%d after the request", n, issue))
		case remove && present && !p.Manual:
			failed = append(failed, fmt.Errorf("pull request #%d is still linked to issue #%d by a closing keyword in its body (such as \"Closes #%d\"); remove the keyword from the pull request to unlink it", n, issue, issue))
		case remove && present:
			failed = append(failed, fmt.Errorf("pull request #%d is still linked to issue #%d after the request", n, issue))
		default:
			done = append(done, n)
		}
	}
	return done, failed
}

func runList(cmd *cobra.Command, o *options, arg string) error {
	issue, err := parseNumber(arg)
	if err != nil {
		return err
	}
	c, err := newClient(o)
	if err != nil {
		return err
	}
	linked, err := c.LinkedPRs(cmd.Context(), issue)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if o.json {
		return writeJSON(out, c.Repo(), issue, linked)
	}
	if len(linked) == 0 {
		fmt.Fprintf(cmd.ErrOrStderr(), "No pull requests are linked to issue #%d in %s\n", issue, c.Repo())
		return nil
	}
	t := term.FromEnv()
	width := 0
	if t.IsTerminalOutput() {
		if cols, _, err := t.Size(); err == nil {
			width = cols
		}
	}
	tp := tableprinter.New(out, t.IsTerminalOutput(), width)
	for _, p := range linked {
		ref := fmt.Sprintf("#%d", p.Number)
		if !strings.EqualFold(p.Repo, c.Repo()) {
			ref = fmt.Sprintf("%s#%d", p.Repo, p.Number)
		}
		source := "keyword"
		if p.Manual {
			source = "manual"
		}
		tp.AddField(ref)
		tp.AddField(strings.ToLower(p.State))
		tp.AddField(source)
		tp.AddField(p.Title)
		tp.EndRow()
	}
	return tp.Render()
}

func writeJSON(w io.Writer, repo string, issue int, linked []github.PR) error {
	if linked == nil {
		linked = []github.PR{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(struct {
		Repository   string      `json:"repository"`
		Issue        int         `json:"issue"`
		PullRequests []github.PR `json:"pullRequests"`
	}{repo, issue, linked})
}
