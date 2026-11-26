// Package github links pull requests to an issue's Development section through
// the GitHub GraphQL API (the issue's closing references).
package github

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/repository"
)

// MaxPRs is the most pull requests one addCloseIssueReferences or
// removeCloseIssueReferences call accepts.
const MaxPRs = 10

// PR is a pull request in an issue's Development section.
type PR struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	URL    string `json:"url"`
	Repo   string `json:"repository"`
	// Manual is true when the pull request was linked by hand (the Development
	// section or this tool), false when a closing keyword such as "Closes #N"
	// in the pull request links it.
	Manual bool `json:"manual"`
}

// Client works on one repository.
type Client struct {
	gql  *api.GraphQLClient
	repo repository.Repository
}

// NewClient returns a client for repo authenticated with gh's token for its host.
func NewClient(repo repository.Repository) (*Client, error) {
	gql, err := api.NewGraphQLClient(api.ClientOptions{Host: repo.Host})
	if err != nil {
		return nil, err
	}
	return newClient(repo, gql), nil
}

func newClient(repo repository.Repository, gql *api.GraphQLClient) *Client {
	return &Client{gql: gql, repo: repo}
}

// Repo returns the repository as "owner/name".
func (c *Client) Repo() string { return c.repo.Owner + "/" + c.repo.Name }

const authHint = "run `gh auth refresh -s repo` to grant gh-devlink the repo scope"

// do runs query and translates API errors. subjects maps the alias under
// repository (e.g. "issue", "p0") to what it looks up, for not-found messages.
func (c *Client) do(ctx context.Context, query string, vars map[string]any, resp any, subjects map[string]string) error {
	vars["owner"] = c.repo.Owner
	vars["name"] = c.repo.Name
	err := c.gql.DoWithContext(ctx, query, vars, resp)
	if err == nil {
		return nil
	}
	var httpErr *api.HTTPError
	if errors.As(err, &httpErr) && httpErr.StatusCode == 401 {
		return fmt.Errorf("GitHub authentication failed (HTTP 401): %s", authHint)
	}
	var gqlErr *api.GraphQLError
	if !errors.As(err, &gqlErr) {
		return err
	}
	var notFound []error
	for _, item := range gqlErr.Errors {
		switch {
		case item.Type == "INSUFFICIENT_SCOPES":
			return fmt.Errorf("GitHub token is missing a required scope: %s", authHint)
		case item.Type != "NOT_FOUND":
			continue
		case len(item.Path) == 1 && item.Path[0] == "repository":
			return fmt.Errorf("repository %s not found", c.Repo())
		case len(item.Path) == 2 && item.Path[0] == "repository":
			if alias, ok := item.Path[1].(string); ok && subjects[alias] != "" {
				notFound = append(notFound, fmt.Errorf("%s not found in %s", subjects[alias], c.Repo()))
			}
		}
	}
	if len(notFound) > 0 {
		return errors.Join(notFound...)
	}
	return err
}

// IDs returns the node IDs of issue and of each pull request in prs, in order.
func (c *Client) IDs(ctx context.Context, issue int, prs []int) (string, []string, error) {
	// issueOrPullRequest instead of issue/pullRequest tells a swapped number
	// (an issue passed as a pull request, or the reverse) from a missing one.
	const node = `:issueOrPullRequest(number:$%s){__typename ...on Issue{id} ...on PullRequest{id}}`
	var params, fields strings.Builder
	vars := map[string]any{"issue": issue}
	subjects := map[string]string{"issue": fmt.Sprintf("issue #%d", issue)}
	fmt.Fprintf(&fields, "issue"+node, "issue")
	for i, n := range prs {
		alias := fmt.Sprintf("p%d", i)
		fmt.Fprintf(&params, ",$%s:Int!", alias)
		fmt.Fprintf(&fields, " %s"+node, alias, alias)
		vars[alias] = n
		subjects[alias] = fmt.Sprintf("pull request #%d", n)
	}
	query := "query($owner:String!,$name:String!,$issue:Int!" + params.String() +
		"){repository(owner:$owner,name:$name){" + fields.String() + "}}"

	var resp struct {
		Repository map[string]*struct {
			Typename string `json:"__typename"`
			ID       string
		}
	}
	if err := c.do(ctx, query, vars, &resp, subjects); err != nil {
		return "", nil, err
	}
	if resp.Repository == nil {
		return "", nil, fmt.Errorf("repository %s not found", c.Repo())
	}
	var errs []error
	check := func(alias string, n int, want string) string {
		got := resp.Repository[alias]
		switch {
		case got == nil:
			errs = append(errs, fmt.Errorf("%s not found in %s", subjects[alias], c.Repo()))
		case got.Typename != want:
			errs = append(errs, swapped(n, got.Typename))
		}
		if got == nil {
			return ""
		}
		return got.ID
	}
	issueID := check("issue", issue, "Issue")
	ids := make([]string, len(prs))
	for i, n := range prs {
		ids[i] = check(fmt.Sprintf("p%d", i), n, "PullRequest")
	}
	if err := errors.Join(errs...); err != nil {
		return "", nil, err
	}
	return issueID, ids, nil
}

// swapped reports that #n is a got ("Issue" or "PullRequest") where the other
// kind was expected.
func swapped(n int, got string) error {
	const hint = "pass the issue first and pull requests with --pr"
	if got == "PullRequest" {
		return fmt.Errorf("#%d is a pull request, not an issue; %s", n, hint)
	}
	return fmt.Errorf("#%d is an issue, not a pull request; %s", n, hint)
}

// Link adds the pull requests to the issue's closing references, or removes
// them when remove is true. Adding one already linked is not an error.
func (c *Client) Link(ctx context.Context, issueID string, prIDs []string, remove bool) error {
	mutation := "addCloseIssueReferences"
	if remove {
		mutation = "removeCloseIssueReferences"
	}
	query := "mutation($issueId:ID!,$prIds:[ID!]!){" + mutation +
		"(input:{issueId:$issueId,pullRequestIds:$prIds}){clientMutationId}}"
	var resp struct{}
	return c.do(ctx, query, map[string]any{"issueId": issueID, "prIds": prIDs}, &resp, nil)
}

// LinkedPRs returns every pull request in the issue's Development section,
// open or closed, with Manual telling hand-made links from closing keywords.
func (c *Client) LinkedPRs(ctx context.Context, issue int) ([]PR, error) {
	all, err := c.closingRefs(ctx, issue, false)
	if err != nil {
		return nil, err
	}
	manual, err := c.closingRefs(ctx, issue, true)
	if err != nil {
		return nil, err
	}
	byHand := make(map[string]bool, len(manual))
	for _, p := range manual {
		byHand[p.URL] = true
	}
	for i := range all {
		all[i].Manual = byHand[all[i].URL]
	}
	return all, nil
}

func (c *Client) closingRefs(ctx context.Context, issue int, userLinkedOnly bool) ([]PR, error) {
	const query = `query($owner:String!,$name:String!,$issue:Int!,$userLinkedOnly:Boolean!,$after:String){
  repository(owner:$owner,name:$name){issue:issueOrPullRequest(number:$issue){__typename ...on Issue{
    closedByPullRequestsReferences(first:100,after:$after,includeClosedPrs:true,userLinkedOnly:$userLinkedOnly){
      pageInfo{hasNextPage endCursor}
      nodes{number title state url repository{nameWithOwner}}
    }
  }}}
}`
	subjects := map[string]string{"issue": fmt.Sprintf("issue #%d", issue)}
	var prs []PR
	var after *string
	for {
		var resp struct {
			Repository *struct {
				Issue *struct {
					Typename                       string `json:"__typename"`
					ClosedByPullRequestsReferences struct {
						PageInfo struct {
							HasNextPage bool
							EndCursor   string
						}
						Nodes []struct {
							Number     int
							Title      string
							State      string
							URL        string
							Repository struct{ NameWithOwner string }
						}
					}
				}
			}
		}
		vars := map[string]any{"issue": issue, "userLinkedOnly": userLinkedOnly, "after": after}
		if err := c.do(ctx, query, vars, &resp, subjects); err != nil {
			return nil, err
		}
		if resp.Repository == nil {
			return nil, fmt.Errorf("repository %s not found", c.Repo())
		}
		if resp.Repository.Issue == nil {
			return nil, fmt.Errorf("%s not found in %s", subjects["issue"], c.Repo())
		}
		if resp.Repository.Issue.Typename != "Issue" {
			return nil, fmt.Errorf("#%d is a pull request, not an issue", issue)
		}
		refs := resp.Repository.Issue.ClosedByPullRequestsReferences
		for _, n := range refs.Nodes {
			prs = append(prs, PR{Number: n.Number, Title: n.Title, State: n.State, URL: n.URL, Repo: n.Repository.NameWithOwner})
		}
		if !refs.PageInfo.HasNextPage {
			return prs, nil
		}
		cursor := refs.PageInfo.EndCursor
		after = &cursor
	}
}
