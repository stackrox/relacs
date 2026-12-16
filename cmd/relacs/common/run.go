package common

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/stackrox/relacs/pkg/client"
)

type RunCommandFunc func(cmd *cobra.Command, args []string, c *client.Client) (any, error)

// PartialResultError marks a command result as incomplete: the output
// returned alongside this error is still rendered, but the command exits
// non-zero.
type PartialResultError struct {
	Err error
}

func (e *PartialResultError) Error() string { return e.Err.Error() }
func (e *PartialResultError) Unwrap() error { return e.Err }

// FileOutput directs RunCommand to write the documents to the given file
// instead of printing them: when a command returns FileOutput, all other
// output methods are suppressed.
type FileOutput struct {
	Path string
	Docs MultiDocYAML
}

func RunCommand(run RunCommandFunc) func(cmd *cobra.Command, args []string) error {
	return func(cmd *cobra.Command, args []string) error {
		// Silence usage for errors that occur during command execution.
		// Flag validation errors (like missing required flags) happen before
		// RunE is called, so they will still show usage.
		cmd.SilenceUsage = true

		outputFormat, err := GetOutputFormat(cmd)
		if err != nil {
			return err
		}

		c := client.NewClient()

		output, err := run(cmd, args, c)
		_, isFileOutput := output.(FileOutput)
		var partial *PartialResultError
		if errors.As(err, &partial) && output != nil && !isFileOutput {
			// Render the partial output before returning the error so the
			// command exits non-zero without losing what was collected.
			if formatErr := FormatOutput(outputFormat, output); formatErr != nil {
				return formatErr
			}
		}
		if err != nil {
			return err
		}

		if fileOutput, ok := output.(FileOutput); ok {
			if err := WriteMultiDocYAML(fileOutput.Path, fileOutput.Docs); err != nil {
				return fmt.Errorf("failed to write output file: %w", err)
			}
			return nil
		}

		return FormatOutput(outputFormat, output)
	}
}
