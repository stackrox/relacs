# Commands

This list is maintained by hand: each row's command name and description mirror the `Use` and `Short` fields of the corresponding cobra command in `cmd/relacs/`, grouped by parent command and sorted alphabetically.

## GitHub group: `relacs github [subcommand]`

Commands for interacting with GitHub repositories, teams, and organizations.

| Command | Description |
|---------|-------------|
| add-team-member | Add a user to a GitHub team |
| check-release-pr | Check if a release branch PR satisfies the criteria |
| get-commit-for-tag | Get the commit SHA for a given Git tag |
| get-commit-from-acs-version | Get the commit SHA for a given ACS version (from make tag) |
| list-prs | List the pull requests for a given repository and base branch |
| list-vulns-by-cve | List CVEs from image vulnerability scans for a given Git tag or commit |
| list-vulns-by-image | List image vulnerability scan results for a given Git tag or commit |

## Konflux group: `relacs konflux [subcommand]`

Commands for interacting with Konflux build system

| Command | Description |
|---------|-------------|
| generate-fbc-releases | Generate Release CRs for publishing the FBC images of an operator-index commit |
| get-custom-snapshot | Get the custom snapshot for a given Git tag or commit |
| get-operator-bundle-image | Get the operator bundle image for a given Git tag or commit |
| get-operator-index-image | Get the operator index image for a given Git tag or commit |
| get-release | Get information about a given Konflux release |
| get-released-operator-bundle-image | Get the operator bundle image for a given release |
| list-conforma-runs | List the Conforma pipeline runs for a given Git tag or commit, supports all Conforma scenarios |
| list-conforma-violations | List the Conforma violations for a given Git tag or commit, supports all Conforma scenarios |
| list-fbc-images | List the FBC images built for an operator-index commit |
| list-pipelineruns | List the pipeline runs for a given Git tag or commit |
| list-pipelineruns-for-tag | List the pipeline runs for a given Git tag (deprecated: use list-pipelineruns) |
| list-releases | List Konflux releases by commit SHA or tag |
| prepare-stage-cdn-release | Prepare a Release CR for CDN binary publishing to stage |
| prepare-stage-release | Prepare a given Konflux stage release |
| preview-release-issues | Preview the Jira issues included in a release |
| promote-cdn-release-to-prod | Promote Konflux stage CDN releases to production |
| promote-release-to-prod | Promote a given Konflux stage release to production |

## Miscellaneous commands: `relacs [command]`

Miscellaneous commands directly under the command root.

| Command | Description |
|---------|-------------|
| version | Print the version number of relacs |
