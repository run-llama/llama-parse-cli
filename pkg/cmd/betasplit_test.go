// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/run-llama/llama-parse-cli/internal/mocktest"
	"github.com/run-llama/llama-parse-cli/internal/requestflag"
)

func TestBetaSplitCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"beta:split", "create",
			"--document-input", "{type: type, value: value}",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--project-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--configuration", "{categories: [{name: x, description: x}], disable_cache: true, splitting_strategy: {allow_uncategorized: forbid, custom_instructions: Start a new segment at every signature page., min_pages_per_split: 1, segment_boundary: category}, version: latest}",
			"--configuration-id", "configuration_id",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(betaSplitCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"beta:split", "create",
			"--document-input.type", "type",
			"--document-input.value", "value",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--project-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--configuration.categories", "[{name: x, description: x}]",
			"--configuration.disable-cache=true",
			"--configuration.splitting-strategy", "{allow_uncategorized: forbid, custom_instructions: Start a new segment at every signature page., min_pages_per_split: 1, segment_boundary: category}",
			"--configuration.version", "latest",
			"--configuration-id", "configuration_id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"document_input:\n" +
			"  type: type\n" +
			"  value: value\n" +
			"configuration:\n" +
			"  categories:\n" +
			"    - name: x\n" +
			"      description: x\n" +
			"  disable_cache: true\n" +
			"  splitting_strategy:\n" +
			"    allow_uncategorized: forbid\n" +
			"    custom_instructions: Start a new segment at every signature page.\n" +
			"    min_pages_per_split: 1\n" +
			"    segment_boundary: category\n" +
			"  version: latest\n" +
			"configuration_id: configuration_id\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"beta:split", "create",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--project-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		)
	})
}

func TestBetaSplitList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"beta:split", "list",
			"--max-items", "10",
			"--created-at-on-or-after", "'2019-12-27T18:11:19.117Z'",
			"--created-at-on-or-before", "'2019-12-27T18:11:19.117Z'",
			"--job-id", "[string, string]",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--page-size", "1",
			"--page-token", "page_token",
			"--project-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--status", "cancelled",
		)
	})
}

func TestBetaSplitGet(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"beta:split", "get",
			"--split-job-id", "split_job_id",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--project-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		)
	})
}
