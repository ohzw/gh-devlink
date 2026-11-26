package cli

import (
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/ohzw/gh-devlink/internal/github"
)

func TestParseNumber(t *testing.T) {
	for in, want := range map[string]int{"52": 52, "#52": 52, "052": 52} {
		if got, err := parseNumber(in); err != nil || got != want {
			t.Errorf("parseNumber(%q) = %d, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "0", "#", "-1", "abc", "5x", "##5"} {
		if _, err := parseNumber(in); err == nil {
			t.Errorf("parseNumber(%q) succeeded", in)
		}
	}
}

func TestParsePRsDropsRepeatsBeforeCheckingTheLimit(t *testing.T) {
	args := []string{"1", "#1", "01", "2", "3", "4", "5", "6", "7", "8", "9", "10"}
	got, err := parsePRs(args)
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
	if _, err := parsePRs(append(args, "11")); err == nil {
		t.Error("11 pull requests accepted")
	}
}

func TestVerifyAdd(t *testing.T) {
	linked := []github.PR{
		{Number: 2, Repo: "Octo/Repo", Manual: true},
		{Number: 3, Repo: "other/repo", Manual: true},
	}
	done, failed := verify("octo/repo", 1, []int{2, 3}, linked, false)
	if !reflect.DeepEqual(done, []int{2}) || len(failed) != 1 || !strings.Contains(failed[0].Error(), "#3 is not linked") {
		t.Errorf("done = %v, failed = %v", done, failed)
	}
}

func TestVerifyRemoveExplainsKeywordLinks(t *testing.T) {
	linked := []github.PR{
		{Number: 4, Repo: "octo/repo", Manual: false},
		{Number: 5, Repo: "octo/repo", Manual: true},
	}
	done, failed := verify("octo/repo", 1, []int{2, 4, 5}, linked, true)
	if !reflect.DeepEqual(done, []int{2}) || len(failed) != 2 {
		t.Fatalf("done = %v, failed = %v", done, failed)
	}
	if !strings.Contains(failed[0].Error(), "closing keyword") {
		t.Errorf("keyword-linked #4: %v", failed[0])
	}
	if strings.Contains(failed[1].Error(), "closing keyword") {
		t.Errorf("manually linked #5: %v", failed[1])
	}
}

func TestWithoutKeywordLinked(t *testing.T) {
	linked := []github.PR{
		{Number: 4, Repo: "octo/repo", Manual: false},
		{Number: 5, Repo: "other/repo", Manual: false},
	}
	got := withoutKeywordLinked("octo/repo", []int{4, 5, 6}, []string{"PR_4", "PR_5", "PR_6"}, linked)
	if want := []string{"PR_5", "PR_6"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestLinkRejectsPullRequestsWithoutFlag(t *testing.T) {
	cmd := newRootCmd()
	cmd.SetArgs([]string{"add", "49", "52", "53"})
	cmd.SetOut(io.Discard)
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "'gh devlink add 49 --pr 52,53'") {
		t.Errorf("err = %v", err)
	}
}
