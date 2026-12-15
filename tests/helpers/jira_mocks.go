package helpers

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/h2non/gock"
	"github.com/stackrox/relacs/pkg/config"
)

// MockJiraTokenValid mocks a successful Jira token validation (/myself)
func MockJiraTokenValid() {
	gock.New(config.JiraBaseURL).
		Get("/rest/api/3/myself").
		Reply(200).
		JSON(map[string]interface{}{
			"accountId":    "test-account",
			"emailAddress": "test@example.com",
		})
}

// MockJiraTokenInvalid mocks an expired/invalid Jira token
func MockJiraTokenInvalid() {
	gock.New(config.JiraBaseURL).
		Get("/rest/api/3/myself").
		Reply(401).
		JSON(map[string]interface{}{
			"message": "Unauthorized",
		})
}

// MockUnreleasedProjectVersions mocks the paginated unreleased project versions endpoint
func MockUnreleasedProjectVersions(versionNames ...string) {
	values := make([]map[string]interface{}, len(versionNames))
	for i, name := range versionNames {
		values[i] = map[string]interface{}{
			"name":     name,
			"released": false,
			"archived": false,
		}
	}

	gock.New(config.JiraBaseURL).
		Get("/rest/api/3/project/"+config.JiraProjectKey+"/version").
		MatchParam("status", "unreleased").
		MatchParam("maxResults", strconv.Itoa(config.JiraPageSize)).
		MatchParam("startAt", "0").
		Reply(200).
		JSON(map[string]interface{}{
			"startAt":    0,
			"maxResults": config.JiraPageSize,
			"total":      len(values),
			"isLast":     true,
			"values":     values,
		})
}

// MockJiraSearchIssues mocks a JQL search response with the given pages of
// issue keys. Non-final pages return a nextPageToken that the follow-up
// request must repeat together with the original query parameters, mirroring
// the enhanced search API.
func MockJiraSearchIssues(jql string, pages ...[]string) {
	// gock matches mocks in registration order and cannot express an absent
	// query parameter, so pages are registered in reverse: every page after
	// the first carries a nextPageToken constraint, and only the first page
	// matches requests without a token.
	for i := len(pages) - 1; i >= 0; i-- {
		isLast := i == len(pages)-1
		keys := pages[i]
		issues := make([]map[string]interface{}, len(keys))
		for j, key := range keys {
			issues[j] = map[string]interface{}{
				"key":    key,
				"fields": map[string]interface{}{"summary": "Summary of " + key},
			}
		}
		body := map[string]interface{}{
			"issues": issues,
			"isLast": isLast,
		}
		mock := gock.New(config.JiraBaseURL).
			Get("/rest/api/3/search/jql").
			// gock matches param values as regexes, so the JQL must be quoted.
			MatchParam("jql", regexp.QuoteMeta(jql))
		if i > 0 {
			mock.MatchParam("nextPageToken", fmt.Sprintf("page-%d", i))
		}
		if !isLast {
			body["nextPageToken"] = fmt.Sprintf("page-%d", i+1)
		}
		mock.Reply(200).JSON(body)
	}
}

// MockJiraIssue mocks a successful GetIssueFromKey response
func MockJiraIssue(key, status, resolution string, fixVersions ...string) {
	versions := make([]map[string]interface{}, len(fixVersions))
	for i, name := range fixVersions {
		versions[i] = map[string]interface{}{
			"name": name,
		}
	}

	gock.New(config.JiraBaseURL).
		Get("/rest/api/3/issue/" + key).
		Reply(200).
		JSON(map[string]interface{}{
			"key": key,
			"fields": map[string]interface{}{
				"status": map[string]interface{}{
					"name": status,
				},
				"resolution": map[string]interface{}{
					"name": resolution,
				},
				"fixVersions": versions,
			},
		})
}

// MockJiraIssueNotFound mocks a 404 for an unknown Jira issue
func MockJiraIssueNotFound(key string) {
	gock.New(config.JiraBaseURL).
		Get("/rest/api/3/issue/" + key).
		Reply(404).
		JSON(map[string]interface{}{
			"errorMessages": []string{"Issue does not exist or you do not have permission to see it."},
		})
}

// MockJiraIssueServerError mocks a 503 Jira server error
func MockJiraIssueServerError(key string) {
	gock.New(config.JiraBaseURL).
		Get("/rest/api/3/issue/" + key).
		Reply(503).
		JSON(map[string]interface{}{
			"message": "Service Unavailable",
		})
}
