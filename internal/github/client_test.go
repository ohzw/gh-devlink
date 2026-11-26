package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/repository"
)

type gqlRequest struct {
	Query     string
	Variables map[string]any
}

// fakeGraphQL is an http.RoundTripper answering GraphQL requests with handler.
type fakeGraphQL func(req gqlRequest) any

func (f fakeGraphQL) RoundTrip(r *http.Request) (*http.Response, error) {
	var req gqlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(f(req))
	if err != nil {
		return nil, err
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(raw)),
		Request:    r,
	}, nil
}

func newTestClient(t *testing.T, handler fakeGraphQL) *Client {
	t.Helper()
	gql, err := api.NewGraphQLClient(api.ClientOptions{Host: "github.com", AuthToken: "token", Transport: handler})
	if err != nil {
		t.Fatal(err)
	}
	return newClient(repository.Repository{Host: "github.com", Owner: "octo", Name: "repo"}, gql)
}

type obj = map[string]any

func TestIDsReportsEveryMissingPullRequest(t *testing.T) {
	c := newTestClient(t, func(gqlRequest) any {
		return obj{
			"data": obj{"repository": obj{"issue": obj{"__typename": "Issue", "id": "I_1"}, "p0": obj{"__typename": "PullRequest", "id": "PR_2"}, "p1": nil, "p2": nil}},
			"errors": []obj{
				{"type": "NOT_FOUND", "path": []any{"repository", "p1"}, "message": "Could not resolve"},
				{"type": "NOT_FOUND", "path": []any{"repository", "p2"}, "message": "Could not resolve"},
			},
		}
	})
	_, _, err := c.IDs(context.Background(), 1, []int{2, 98, 99})
	if err == nil {
		t.Fatal("want an error")
	}
	for _, want := range []string{"pull request #98 not found in octo/repo", "pull request #99 not found in octo/repo"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestIDsReportsSwappedNumbers(t *testing.T) {
	c := newTestClient(t, func(gqlRequest) any {
		return obj{"data": obj{"repository": obj{
			"issue": obj{"__typename": "PullRequest", "id": "PR_52"},
			"p0":    obj{"__typename": "Issue", "id": "I_49"},
		}}}
	})
	_, _, err := c.IDs(context.Background(), 52, []int{49})
	if err == nil {
		t.Fatal("want an error")
	}
	for _, want := range []string{"#52 is a pull request, not an issue", "#49 is an issue, not a pull request"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestIDsReturnsIDsInArgumentOrder(t *testing.T) {
	c := newTestClient(t, func(req gqlRequest) any {
		if req.Variables["p0"] != float64(7) || req.Variables["p1"] != float64(3) {
			t.Errorf("variables = %v", req.Variables)
		}
		return obj{"data": obj{"repository": obj{
			"issue": obj{"__typename": "Issue", "id": "I_1"},
			"p1":    obj{"__typename": "PullRequest", "id": "PR_3"},
			"p0":    obj{"__typename": "PullRequest", "id": "PR_7"},
		}}}
	})
	issueID, prIDs, err := c.IDs(context.Background(), 1, []int{7, 3})
	if err != nil {
		t.Fatal(err)
	}
	if issueID != "I_1" || !reflect.DeepEqual(prIDs, []string{"PR_7", "PR_3"}) {
		t.Errorf("got %q %q", issueID, prIDs)
	}
}

func TestLinkedPRsFollowsPagesAndMarksManualLinks(t *testing.T) {
	node := func(n int) obj {
		return obj{"number": n, "title": "t", "state": "OPEN", "url": fmt.Sprintf("https://github.com/octo/repo/pull/%d", n), "repository": obj{"nameWithOwner": "octo/repo"}}
	}
	page := func(next bool, nodes ...obj) any {
		return obj{"data": obj{"repository": obj{"issue": obj{"__typename": "Issue", "closedByPullRequestsReferences": obj{
			"pageInfo": obj{"hasNextPage": next, "endCursor": "c1"},
			"nodes":    nodes,
		}}}}}
	}
	c := newTestClient(t, func(req gqlRequest) any {
		if req.Variables["userLinkedOnly"] == true {
			return page(false, node(3))
		}
		if req.Variables["after"] == nil {
			return page(true, node(2))
		}
		return page(false, node(3))
	})
	prs, err := c.LinkedPRs(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	got := map[int]bool{}
	for _, p := range prs {
		got[p.Number] = p.Manual
	}
	if !reflect.DeepEqual(got, map[int]bool{2: false, 3: true}) {
		t.Errorf("number→manual = %v", got)
	}
}
