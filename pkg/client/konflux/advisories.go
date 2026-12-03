package konflux

import (
	"fmt"

	"github.com/stackrox/relacs/pkg/client/gitlab"
	"github.com/stackrox/relacs/pkg/utils"
	"gopkg.in/yaml.v3"
)

func GetAdvisoryFromRelease(gitlabClient *gitlab.Client, release Release) (Advisory, error) {
	advisory := Advisory{}
	url := release.GetAdvisoryInternalURL()
	responseBytes, err := gitlabClient.GetRawFile(url)
	if err != nil {
		return advisory, fmt.Errorf("failed to download advisory content: %w", err)
	}
	err = yaml.Unmarshal(responseBytes, &advisory)
	if err != nil {
		return advisory, fmt.Errorf("failed to unmarshal advisory content: %w", err)
	}
	return advisory, nil
}

func (a Advisory) GetOperatorBundleImage(application string) (string, error) {
	operatorBundleComponentName, err := utils.Application{Name: application}.GetResourceWithVersion("operator-bundle")
	if err != nil {
		return "", fmt.Errorf("failed to get operator bundle component name: %w", err)
	}
	for _, image := range a.Spec.Content.Images {
		if image.Component == operatorBundleComponentName {
			return image.ContainerImage, nil
		}
	}
	return "", fmt.Errorf("operator bundle image not found in advisory")
}
