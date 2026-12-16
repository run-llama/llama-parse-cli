// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/run-llama/llama-parse-cli/internal/mocktest"
	"github.com/run-llama/llama-parse-cli/internal/requestflag"
)

func TestOrganizationsUsersSetAccess(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"organizations:users", "set-access",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--user-id", "user_id",
			"--organization-role", "viewer_v2",
			"--project-role", "{project_id: 9b1f2c3d-4e5f-4a6b-8c7d-0e1f2a3b4c5d, role: admin}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(organizationsUsersSetAccess)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"organizations:users", "set-access",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--user-id", "user_id",
			"--organization-role", "viewer_v2",
			"--project-role.project-id", "9b1f2c3d-4e5f-4a6b-8c7d-0e1f2a3b4c5d",
			"--project-role.role", "admin",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"organization_role: viewer_v2\n" +
			"project_roles:\n" +
			"  - project_id: 9b1f2c3d-4e5f-4a6b-8c7d-0e1f2a3b4c5d\n" +
			"    role: admin\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"organizations:users", "set-access",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--user-id", "user_id",
		)
	})
}
