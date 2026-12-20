package config

const (
	GitHubOrganization        = "stackrox"
	MainGitHubRepository      = "stackrox"
	OperatorIndexRepository   = "operator-index"
	KonfluxTenant             = "rh-acs-tenant"
	KonfluxApplicationPrefix  = "acs"
	KonfluxHost               = "konflux-ui.apps.stone-prd-rh01.pg1f.p1.openshiftapps.com"
	KubearchiveAPIURL            = "https://kubearchive-api-server-product-kubearchive.apps.stone-prd-rh01.pg1f.p1.openshiftapps.com"
	ConformaDevScenarioPrefix    = "acs-conforma-dev"
	ConformaProdLikeScenarioName = "acs-conforma-prod-like"
	ImageTagSuffix               = "fast"
	IssueSource               = "redhat.atlassian.net"
	JiraBaseURL               = "https://redhat.atlassian.net"
	JiraProjectKey            = "ROX"
	JiraPageSize              = 1000
	KubearchivePageSize       = 500

	// Custom field IDs in Red Hat Jira
	// you can fetch all fields IDs from "https://redhat.atlassian.net/rest/api/3/field" API endpoint
	JiraCVEIDField         = "customfield_10667"
	JiraComponentNameField = "customfield_10669"
	JiraSeverityField      = "customfield_10840"

	// JQL query template for fetching release data from Jira
	// Use with fmt.Sprintf, passing the fixVersion (tag) as the argument
	// Preview the matching issues with: relacs konflux preview-release-issues --tag <tag>
	JiraReleaseDataQuery = "project = 'Red Hat Advanced Cluster Security' AND " +
		"('Team[Team]' IS EMPTY OR 'Team[Team]' != 'ec74d716-af36-4b3c-950f-f79213d08f71-1819') AND " +
		"(component IS EMPTY OR component NOT IN ('Documenation', 'Documentation', 'documentation', 'DOCUMENTATION', 'Documentation ', 'Documentation_')) AND " +
		"('Release Note Type[Dropdown]' IS EMPTY OR 'Release Note Type[Dropdown]' NOT IN ('Release Note Not Required', 'Do Not Include (note: this means to exclude from release notes and errata)')) AND " +
		"('Release Note Status[Dropdown]' IS EMPTY OR 'Release Note Status[Dropdown]' NOT IN ('Not Required', 'Rejected')) AND " +
		"(" +
		"issuetype IN ('Feature', 'Weakness') OR " +
		"(issuetype = 'Vulnerability' AND labels = 'SecurityTracking') OR " +
		"'Release Note Type[Dropdown]' IS NOT EMPTY OR " +
		"'Release Note Status[Dropdown]' IS NOT EMPTY OR " +
		"'Release Note Text' IS NOT EMPTY OR " +
		"'Product Documentation Required[Dropdown]' NOT IN ('EMPTY', 'No') OR " +
		"(SFDC_Cases_Counter IS NOT EMPTY AND SFDC_Cases_Counter != 0) OR " +
		"(issuetype = 'Bug' AND priority IN ('Blocker', 'Critical', 'Major'))" +
		") AND " +
		"(resolution IS EMPTY OR resolution IN (Done, Done-Errata, 'Test Pending')) AND " +
		"fixVersion = %s"

	RelacsBranch             = "main"
	RelacsMinimumVersionFile = "MINIMUM_REQUIRED_VERSION"
	RelacsRepository         = "relacs"
	MergeWindowFilePath      = "scripts/release-tools/MERGE_WINDOW"

	// Red Hat Customer Portal and documentation URLs
	RedHatDownloadsBaseURL   = "https://access.redhat.com/downloads/content/"
	RedHatDocsReleaseNotesURLTemplate = "https://docs.redhat.com/en/documentation/red_hat_advanced_cluster_security_for_kubernetes/%d.%d/html-single/release_notes/index"
)

var MergeWindowAllowedStatuses = []string{
	"CLOSED",
	"OPEN",
	"UNKNOWN",
}

// CDNArchProductIDs maps each CDN architecture to its Red Hat Customer Portal product ID
var CDNArchProductIDs = map[string]string{
	"x86-64":  "665",
	"s390x":   "837",
	"ppc64le": "838",
	"aarch64": "980",
}

// GetCDNArchitectures returns the list of supported CDN architectures
func GetCDNArchitectures() []string {
	arches := make([]string, 0, len(CDNArchProductIDs))
	for arch := range CDNArchProductIDs {
		arches = append(arches, arch)
	}
	return arches
}
