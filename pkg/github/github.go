package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/google/go-github/v79/github"
	"github.com/stackrox/relacs/pkg/client"
	"github.com/stackrox/relacs/pkg/client/konflux"
	"github.com/stackrox/relacs/pkg/config"
	"github.com/stackrox/relacs/pkg/utils"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// ReleaseBranchPattern matches release branch names of the form release-<major>.<minor>.
var ReleaseBranchPattern = regexp.MustCompile(`^release-(\d+)\.(\d+)$`)

type PullRequestInfo struct {
	Number       int    `json:"number" yaml:"number"`
	Title        string `json:"title" yaml:"title"`
	Author       string `json:"author" yaml:"author"`
	ReviewStatus string `json:"review-status" yaml:"review-status"`
	ChecksStatus string `json:"checks-status" yaml:"checks-status"`
	IsDraft      bool   `json:"is-draft" yaml:"is-draft"`
	URL          string `json:"url" yaml:"url"`
}

type CommitInfo struct {
	SHA string `json:"sha" yaml:"sha"`
}

type TeamMembershipInfo struct {
	Username string `json:"username" yaml:"username"`
	Team     string `json:"team" yaml:"team"`
	Org      string `json:"org" yaml:"org"`
	Role     string `json:"role" yaml:"role"`
	State    string `json:"state" yaml:"state"`
}

// GetCommitForTag retrieves the commit SHA for a given tag
func GetCommitForTag(ctx context.Context, c *client.Client, org, repo, tag string) (CommitInfo, error) {
	ghClient, err := c.GetGitHub()
	if err != nil {
		return CommitInfo{}, err
	}

	// TODO: allow using an ACS version to retrieve a commit SHA (ie tags + make tag).
	tagRef, _, err := ghClient.Git.GetRef(ctx, org, repo, "tags/"+tag)
	if err != nil {
		return CommitInfo{}, err
	}

	var commitSHA string
	switch *tagRef.Object.Type {
	case "commit":
		// Lightweight tag, points directly to the commit
		commitSHA = *tagRef.Object.SHA
	case "tag":
		// Annotated tag, points to a tag object
		tagDetails, _, err := ghClient.Git.GetTag(ctx, org, repo, *tagRef.Object.SHA)
		if err != nil {
			return CommitInfo{}, err
		}
		commitSHA = *tagDetails.Object.SHA
	default:
		return CommitInfo{}, fmt.Errorf("invalid tag type: %s", *tagRef.Object.Type)
	}

	commit, _, err := ghClient.Git.GetCommit(ctx, org, repo, commitSHA)
	if err != nil {
		return CommitInfo{}, err
	}
	return CommitInfo{
		SHA: *commit.SHA,
	}, nil
}

// fullSHAPattern matches a full-length SHA-1 commit SHA.
var fullSHAPattern = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)

// GetCommitBySHA verifies that a full-length commit SHA exists in the repository
// and returns its commit info.
func GetCommitBySHA(ctx context.Context, c *client.Client, org, repo, sha string) (CommitInfo, error) {
	if !fullSHAPattern.MatchString(sha) {
		return CommitInfo{}, fmt.Errorf("commit %q is not a full-length commit SHA: must be 40 hexadecimal characters", sha)
	}
	ghClient, err := c.GetGitHub()
	if err != nil {
		return CommitInfo{}, err
	}
	commit, _, err := ghClient.Repositories.GetCommit(ctx, org, repo, sha, nil)
	if err != nil {
		return CommitInfo{}, fmt.Errorf("failed to get commit %s in %s/%s: %w", sha, org, repo, err)
	}
	return CommitInfo{
		SHA: *commit.SHA,
	}, nil
}

// GetCommitForTagOrCommit resolves a Git tag or a full-length commit SHA to the
// commit it refers to. Exactly one of tag and commit must be set.
func GetCommitForTagOrCommit(ctx context.Context, c *client.Client, org, repo, tag, commit string) (CommitInfo, error) {
	if tag != "" && commit != "" {
		return CommitInfo{}, fmt.Errorf("only one of tag and commit can be provided")
	}
	if tag != "" {
		return GetCommitForTag(ctx, c, org, repo, tag)
	}
	if commit != "" {
		return GetCommitBySHA(ctx, c, org, repo, commit)
	}
	return CommitInfo{}, fmt.Errorf("either a tag or a commit must be provided")
}

// GetCommitFromACSVersion retrieves the commit SHA for a given ACS version
func GetCommitFromACSVersion(ctx context.Context, c *client.Client, org, repo, acsVersion string) (CommitInfo, error) {
	// Check if this is tagged (semVer) or a git describe tag
	if utils.IsACSVersionTagged(acsVersion) {
		return GetCommitForTag(ctx, c, org, repo, acsVersion)
	}

	ghClient, err := c.GetGitHub()
	if err != nil {
		return CommitInfo{}, err
	}

	shortSHA, err := utils.GetCommitSHAFromGitDescribeVersion(acsVersion)
	if err != nil {
		return CommitInfo{}, fmt.Errorf("failed to get commit SHA from git-describe version: %w", err)
	}
	commitObj, _, err := ghClient.Repositories.GetCommit(ctx, org, repo, shortSHA, nil)
	if err != nil {
		return CommitInfo{}, fmt.Errorf("failed to get commit: %w", err)
	}
	return CommitInfo{
		SHA: *commitObj.SHA,
	}, nil
}

func ListPullRequests(ctx context.Context, c *client.Client, org, repo, baseBranch string, includeDrafts bool) ([]PullRequestInfo, error) {
	prs, err := retrievePullRequests(ctx, c, org, repo, baseBranch)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve pull requests: %w", err)
	}

	pullRequestInfos := []PullRequestInfo{}
	for _, pr := range prs {
		if !includeDrafts && *pr.Draft {
			continue
		}
		combinedChecksStatus, err := GetCombinedChecksStatus(ctx, c, org, repo, *pr.Head.SHA)
		if err != nil {
			return nil, fmt.Errorf("failed to get combined checks status: %w", err)
		}

		latestReviewStatus, err := GetLatestReviewStatus(ctx, c, org, repo, *pr.Number)
		if err != nil {
			return nil, fmt.Errorf("failed to get latest review status: %w", err)
		}
		pullRequestInfos = append(pullRequestInfos, PullRequestInfo{
			Number:       *pr.Number,
			Title:        *pr.Title,
			Author:       *pr.User.Login,
			ReviewStatus: latestReviewStatus,
			ChecksStatus: combinedChecksStatus,
			IsDraft:      *pr.Draft,
			URL:          *pr.HTMLURL,
		})
	}
	return pullRequestInfos, nil
}

func ListOpenReleasePRs(ctx context.Context, c *client.Client, org, repo string) ([]int, error) {
	prs, err := retrievePullRequests(ctx, c, org, repo, "")
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve pull requests: %w", err)
	}

	pullRequestNumbers := []int{}
	for _, pr := range prs {
		baseBranch := pr.GetBase().GetRef()
		if !ReleaseBranchPattern.MatchString(baseBranch) {
			continue
		}
		pullRequestNumbers = append(pullRequestNumbers, *pr.Number)
	}
	return pullRequestNumbers, nil
}

func retrievePullRequests(ctx context.Context, c *client.Client, org, repo, baseBranch string) ([]*github.PullRequest, error) {
	ghClient, err := c.GetGitHub()
	if err != nil {
		return nil, err
	}

	options := &github.PullRequestListOptions{
		Base:      baseBranch,
		State:     "open",
		Direction: "asc",
		ListOptions: github.ListOptions{
			PerPage: 100,
		},
	}

	var allPRs []*github.PullRequest
	for {
		prs, resp, err := ghClient.PullRequests.List(ctx, org, repo, options)
		if err != nil {
			return nil, fmt.Errorf("failed to list pull requests: %w", err)
		}
		allPRs = append(allPRs, prs...)
		if resp.NextPage == 0 {
			break
		}
		options.Page = resp.NextPage
	}

	return allPRs, nil
}

// GetLatestReviewStatus returns the latest review status for a pull request
func GetLatestReviewStatus(ctx context.Context, c *client.Client, org, repo string, prNumber int) (string, error) {
	ghClient, err := c.GetGitHub()
	if err != nil {
		return "", err
	}

	opts := &github.ListOptions{
		PerPage: 100,
	}

	var allReviews []*github.PullRequestReview
	for {
		reviews, resp, err := ghClient.PullRequests.ListReviews(ctx, org, repo, prNumber, opts)
		if err != nil {
			return "", fmt.Errorf("failed to list reviews: %w", err)
		}
		allReviews = append(allReviews, reviews...)
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	if len(allReviews) == 0 {
		return "No Reviews", nil
	}

	// Find the most recent review (reviews are returned in chronological order)
	// We want the last one.
	latestReview := allReviews[len(allReviews)-1]
	state := latestReview.GetState()
	state = strings.ReplaceAll(state, "_", " ")
	return cases.Title(language.English).String(state), nil
}

// AddTeamMember adds or invites a user to a team in a GitHub organization.
func AddTeamMember(ctx context.Context, c *client.Client, org, team, user, role string) (TeamMembershipInfo, error) {
	ghClient, err := c.GetGitHub()
	if err != nil {
		return TeamMembershipInfo{}, err
	}

	opts := &github.TeamAddTeamMembershipOptions{
		Role: role,
	}
	membership, _, err := ghClient.Teams.AddTeamMembershipBySlug(ctx, org, team, user, opts)
	if err != nil {
		return TeamMembershipInfo{}, fmt.Errorf("failed to add user %q to team %q: %w", user, team, err)
	}
	return TeamMembershipInfo{
		Username: user,
		Team:     team,
		Org:      org,
		Role:     membership.GetRole(),
		State:    membership.GetState(),
	}, nil
}

// GetCombinedChecksStatus returns the combined status of checks for a commit
func GetCombinedChecksStatus(ctx context.Context, c *client.Client, org, repo, sha string) (string, error) {
	ghClient, err := c.GetGitHub()
	if err != nil {
		return "", err
	}

	// Get combined status (from status API)
	combinedStatus, _, err := ghClient.Repositories.GetCombinedStatus(ctx, org, repo, sha, nil)
	if err != nil {
		return "", fmt.Errorf("failed to get combined status: %w", err)
	}

	// Get check runs (from checks API)
	checkRuns, _, err := ghClient.Checks.ListCheckRunsForRef(ctx, org, repo, sha, nil)
	if err != nil {
		return "", fmt.Errorf("failed to get check runs: %w", err)
	}

	// Determine overall status
	// Priority: failure > pending > success
	hasFailure := false
	hasPending := false
	hasSuccess := false

	// Check combined status
	combinedStatusState := combinedStatus.GetState()
	switch combinedStatusState {
	case "failure":
		hasFailure = true
	case "pending":
		hasPending = true
	case "success":
		hasSuccess = true
	}

	// Check check runs
	for _, run := range checkRuns.CheckRuns {
		conclusion := run.GetConclusion()
		status := run.GetStatus()

		if conclusion == "failure" || conclusion == "timed_out" || conclusion == "action_required" {
			hasFailure = true
		} else if status == "in_progress" || status == "queued" || conclusion == "" {
			hasPending = true
		} else if conclusion == "success" {
			hasSuccess = true
		}
	}

	// No checks found
	if !hasFailure && !hasPending && !hasSuccess && len(checkRuns.CheckRuns) == 0 && combinedStatus.GetTotalCount() == 0 {
		return "No Checks", nil
	}

	// Return status based on priority
	if hasFailure {
		return "Failed", nil
	}
	if hasPending {
		return "Pending", nil
	}
	if hasSuccess {
		return "Passed", nil
	}

	return "Unknown", nil
}

func GetPullRequest(ctx context.Context, c *client.Client, org, repo string, prNumber int) (*github.PullRequest, error) {
	ghClient, err := c.GetGitHub()
	if err != nil {
		return nil, err
	}
	pr, _, err := ghClient.PullRequests.Get(ctx, org, repo, prNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to get pull request: %w", err)
	}
	return pr, nil
}

func GetPullRequestFromURL(ctx context.Context, c *client.Client, url string) (*github.PullRequest, error) {
	org, repo, prNumber, err := parsePullRequestURL(url)
	if err != nil {
		return nil, fmt.Errorf("failed to parse pull request URL: %w", err)
	}
	return GetPullRequest(ctx, c, org, repo, prNumber)
}

func parsePullRequestURL(url string) (string, string, int, error) {
	// Expected format: https://github.com/org/repo/pull/123
	parts := strings.Split(strings.TrimRight(url, "/"), "/")
	if len(parts) < 7 {
		return "", "", 0, fmt.Errorf("invalid pull request URL: %s (expected format: https://github.com/org/repo/pull/123)", url)
	}

	if parts[5] != "pull" {
		return "", "", 0, fmt.Errorf("invalid pull request URL: %s (expected 'pull' in URL)", url)
	}

	prNumber, err := strconv.Atoi(parts[6])
	if err != nil {
		return "", "", 0, fmt.Errorf("invalid PR number in URL %s: %w", url, err)
	}

	return parts[3], parts[4], prNumber, nil
}

func GetLastReviewForCurrentUser(ctx context.Context, c *client.Client, org, repo string, prNumber int, bodyMarker string) (*github.PullRequestReview, error) {
	ghClient, err := c.GetGitHub()
	if err != nil {
		return nil, err
	}
	currentUser, _, err := ghClient.Users.Get(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("failed to get current user: %w", err)
	}
	return GetLastReviewForLogin(ctx, c, org, repo, prNumber, currentUser.GetLogin(), bodyMarker)
}

func GetLastReviewForLogin(ctx context.Context, c *client.Client, org, repo string, prNumber int, login string, bodyMarker string) (*github.PullRequestReview, error) {
	reviews, err := listReviews(ctx, c, org, repo, prNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to list reviews: %w", err)
	}

	// Reviews are returned in chronological order, so the last match is the newest review by the user.
	var lastReviewByUser *github.PullRequestReview
	for _, review := range reviews {
		if !strings.EqualFold(review.GetUser().GetLogin(), login) {
			continue
		}
		if bodyMarker != "" && !strings.Contains(review.GetBody(), bodyMarker) {
			continue
		}
		lastReviewByUser = review
	}
	return lastReviewByUser, nil
}

func listReviews(ctx context.Context, c *client.Client, org, repo string, prNumber int) ([]*github.PullRequestReview, error) {
	options := &github.ListOptions{
		PerPage: 100,
	}

	ghClient, err := c.GetGitHub()
	if err != nil {
		return nil, err
	}

	var allReviews []*github.PullRequestReview
	for {
		reviews, resp, err := ghClient.PullRequests.ListReviews(ctx, org, repo, prNumber, options)
		if err != nil {
			return nil, fmt.Errorf("failed to list previous reviews: %w", err)
		}

		allReviews = append(allReviews, reviews...)
		if resp.NextPage == 0 {
			break
		}
		options.Page = resp.NextPage
	}
	return allReviews, nil
}

func PostCommentToPR(ctx context.Context, c *client.Client, org, repo string, prNumber int, event, comment string) error {
	ghClient, err := c.GetGitHub()
	if err != nil {
		return err
	}
	_, _, err = ghClient.PullRequests.CreateReview(ctx, org, repo, prNumber, &github.PullRequestReviewRequest{
		Event: &event,
		Body:  &comment,
	})
	if err != nil {
		return fmt.Errorf("failed to post comment to PR: %w", err)
	}
	return nil
}

func UpdateReview(ctx context.Context, c *client.Client, org, repo string, prNumber int, reviewID int64, comment string) error {
	ghClient, err := c.GetGitHub()
	if err != nil {
		return err
	}
	_, _, err = ghClient.PullRequests.UpdateReview(ctx, org, repo, prNumber, reviewID, comment)
	if err != nil {
		return fmt.Errorf("failed to update review: %w", err)
	}
	return nil
}

// ErrInvalidMergeWindowFile indicates that the MERGE_WINDOW file exists but
// has unusable content. It marks a repository problem rather than an
// environmental failure, so callers report it as a validation error.
var ErrInvalidMergeWindowFile = errors.New("invalid MERGE_WINDOW file")

// GetMergeWindowStatus reads the MERGE_WINDOW file from the release branch of
// the given product stream. A missing file or release branch yields UNKNOWN
// instead of an error, so that callers fail closed on an undeterminable merge
// window. All other failures to fetch the file are returned as errors.
func GetMergeWindowStatus(ctx context.Context, c *client.Client, org, repo string, productStream konflux.ProductStream) (string, error) {
	ghClient, err := c.GetGitHub()
	if err != nil {
		return "", err
	}
	content, _, _, err := ghClient.Repositories.GetContents(ctx, org, repo, config.MergeWindowFilePath, &github.RepositoryContentGetOptions{
		Ref: constructReleaseBranchName(productStream),
	})
	if err != nil {
		var ghErr *github.ErrorResponse
		if errors.As(err, &ghErr) && ghErr.Response != nil && ghErr.Response.StatusCode == http.StatusNotFound {
			return "UNKNOWN", nil
		}
		return "", fmt.Errorf("failed to get %s: %w", config.MergeWindowFilePath, err)
	}
	if content == nil {
		return "", fmt.Errorf("%w: %s is not a file", ErrInvalidMergeWindowFile, config.MergeWindowFilePath)
	}
	contentBytes, err := content.GetContent()
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidMergeWindowFile, err)
	}
	contentStr := strings.TrimSpace(string(contentBytes))
	if !slices.Contains(config.MergeWindowAllowedStatuses, contentStr) {
		return "", fmt.Errorf("%w: content of %s is not a valid status: %s", ErrInvalidMergeWindowFile, config.MergeWindowFilePath, contentStr)
	}
	return contentStr, nil
}

func constructReleaseBranchName(productStream konflux.ProductStream) string {
	return fmt.Sprintf("release-%d.%d", productStream.Major, productStream.Minor)
}
