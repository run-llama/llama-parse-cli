// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/run-llama/llama-parse-cli/internal/autocomplete"
	"github.com/run-llama/llama-parse-cli/internal/requestflag"
	docs "github.com/urfave/cli-docs/v3"
	"github.com/urfave/cli/v3"
)

var (
	Command            *cli.Command
	CommandErrorBuffer bytes.Buffer
)

func init() {
	Command = &cli.Command{
		Name:      "llp",
		Usage:     "CLI for the llama-cloud API",
		Suggest:   true,
		Version:   Version,
		ErrWriter: &CommandErrorBuffer,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "debug",
				Usage: "Enable debug logging",
			},
			&cli.StringFlag{
				Name:        "base-url",
				DefaultText: "url",
				Usage:       "Override the base URL for API requests",
				Validator: func(baseURL string) error {
					return ValidateBaseURL(baseURL, "--base-url")
				},
			},
			&cli.StringFlag{
				Name:  "format",
				Usage: "The format for displaying response data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "format-error",
				Usage: "The format for displaying error data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "transform",
				Usage: "The GJSON transformation for data output.",
			},
			&cli.StringFlag{
				Name:  "transform-error",
				Usage: "The GJSON transformation for errors.",
			},
			&cli.BoolFlag{
				Name:    "raw-output",
				Aliases: []string{"r"},
				Usage:   "If the result is a string, print it without JSON quotes. This can be useful for making output transforms talk to non-JSON-based systems.",
			},
			&requestflag.Flag[string]{
				Name:    "api-key",
				Sources: cli.EnvVars("LLAMA_CLOUD_API_KEY"),
			},
		},
		Commands: []*cli.Command{
			{
				Name:     "files",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&filesCreate,
					&filesRetrieve,
					&filesList,
					&filesDelete,
					&filesContent,
					&filesQuery,
				},
			},
			{
				Name:     "split",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&splitCreate,
					&splitList,
					&splitDelete,
					&splitCancel,
					&splitGet,
					&splitGetCompletion,
				},
			},
			{
				Name:     "parsing",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&parsingCreate,
					&parsingList,
					&parsingDelete,
					&parsingCancel,
					&parsingGet,
					&parsingGetCompletion,
					&parsingListVersions,
				},
			},
			{
				Name:     "extract",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&extractCreate,
					&extractList,
					&extractDelete,
					&extractCancel,
					&extractGenerateSchema,
					&extractGet,
					&extractGetCompletion,
					&extractValidateSchema,
				},
			},
			{
				Name:     "extract:review",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&extractReviewCreate,
					&extractReviewApprove,
					&extractReviewChangeFields,
					&extractReviewGet,
					&extractReviewListEvents,
					&extractReviewReject,
					&extractReviewReopen,
				},
			},
			{
				Name:     "batches",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&batchesCreate,
					&batchesList,
					&batchesCancel,
					&batchesGet,
				},
			},
			{
				Name:     "classify",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&classifyCreate,
					&classifyList,
					&classifyDelete,
					&classifyCancel,
					&classifyGet,
					&classifyGetCompletion,
				},
			},
			{
				Name:     "configurations",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&configurationsCreate,
					&configurationsRetrieve,
					&configurationsUpdate,
					&configurationsList,
					&configurationsDelete,
				},
			},
			{
				Name:     "webhook-configs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&webhookConfigsCreate,
					&webhookConfigsRetrieve,
					&webhookConfigsUpdate,
					&webhookConfigsList,
					&webhookConfigsDelete,
					&webhookConfigsListPaginated,
				},
			},
			{
				Name:     "projects",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&projectsList,
					&projectsGet,
				},
			},
			{
				Name:     "v2-projects",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&v2ProjectsList,
					&v2ProjectsGet,
				},
			},
			{
				Name:     "organizations:users",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationsUsersSetAccess,
				},
			},
			{
				Name:     "organizations:grants",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationsGrantsCreate,
					&organizationsGrantsUpdate,
					&organizationsGrantsList,
					&organizationsGrantsDelete,
				},
			},
			{
				Name:     "roles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&rolesList,
				},
			},
			{
				Name:     "data-sinks",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&dataSinksCreate,
					&dataSinksUpdate,
					&dataSinksList,
					&dataSinksDelete,
					&dataSinksGet,
				},
			},
			{
				Name:     "data-sources",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&dataSourcesCreate,
					&dataSourcesUpdate,
					&dataSourcesList,
					&dataSourcesDelete,
					&dataSourcesGet,
				},
			},
			{
				Name:     "pipelines",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&pipelinesCreate,
					&pipelinesUpdate,
					&pipelinesList,
					&pipelinesDelete,
					&pipelinesGet,
					&pipelinesGetStatus,
					&pipelinesListPaginated,
					&pipelinesRunSearch,
					&pipelinesUpsert,
				},
			},
			{
				Name:     "pipelines:sync",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&pipelinesSyncCreate,
					&pipelinesSyncCancel,
				},
			},
			{
				Name:     "pipelines:data-sources",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&pipelinesDataSourcesUpdate,
					&pipelinesDataSourcesGetDataSources,
					&pipelinesDataSourcesGetStatus,
					&pipelinesDataSourcesSync,
					&pipelinesDataSourcesUpdateDataSources,
				},
			},
			{
				Name:     "pipelines:images",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&pipelinesImagesGetPageFigure,
					&pipelinesImagesGetPageScreenshot,
					&pipelinesImagesListPageFigures,
					&pipelinesImagesListPageScreenshots,
				},
			},
			{
				Name:     "pipelines:files",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&pipelinesFilesCreate,
					&pipelinesFilesUpdate,
					&pipelinesFilesList,
					&pipelinesFilesDelete,
					&pipelinesFilesGetStatus,
					&pipelinesFilesGetStatusCounts,
				},
			},
			{
				Name:     "pipelines:metadata",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&pipelinesMetadataCreate,
					&pipelinesMetadataDeleteAll,
				},
			},
			{
				Name:     "pipelines:documents",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&pipelinesDocumentsCreate,
					&pipelinesDocumentsList,
					&pipelinesDocumentsDelete,
					&pipelinesDocumentsGet,
					&pipelinesDocumentsGetChunks,
					&pipelinesDocumentsGetStatus,
					&pipelinesDocumentsGetStatusCounts,
					&pipelinesDocumentsSync,
					&pipelinesDocumentsUpsert,
				},
			},
			{
				Name:     "retrievers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&retrieversCreate,
					&retrieversUpdate,
					&retrieversList,
					&retrieversDelete,
					&retrieversGet,
					&retrieversListPaginated,
					&retrieversSearch,
					&retrieversUpsert,
				},
			},
			{
				Name:     "retrievers:retriever",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&retrieversRetrieverSearch,
				},
			},
			{
				Name:     "indexes",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&indexesCreate,
					&indexesList,
					&indexesDelete,
					&indexesCancelSync,
					&indexesGet,
					&indexesSync,
				},
			},
			{
				Name:     "retrieval",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&retrievalRetrieve,
					&retrievalFind,
					&retrievalGrep,
					&retrievalRead,
				},
			},
			{
				Name:     "chat",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&chatCreate,
					&chatRetrieve,
					&chatList,
					&chatDelete,
					&chatGetSummary,
					&chatStream,
				},
			},
			{
				Name:     "beta:indexes",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaIndexesCreate,
					&betaIndexesList,
					&betaIndexesDelete,
					&betaIndexesGet,
					&betaIndexesSync,
				},
			},
			{
				Name:     "beta:retrieval",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaRetrievalRetrieve,
					&betaRetrievalFind,
					&betaRetrievalGrep,
					&betaRetrievalRead,
				},
			},
			{
				Name:     "beta:chat",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaChatCreate,
					&betaChatRetrieve,
					&betaChatList,
					&betaChatDelete,
					&betaChatGetSummary,
					&betaChatStream,
				},
			},
			{
				Name:     "beta:attachments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaAttachmentsList,
					&betaAttachmentsGet,
				},
			},
			{
				Name:     "beta:agent-data",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaAgentDataCreate,
					&betaAgentDataUpdate,
					&betaAgentDataDelete,
					&betaAgentDataAggregate,
					&betaAgentDataDeleteByQuery,
					&betaAgentDataGet,
					&betaAgentDataSearch,
				},
			},
			{
				Name:     "beta:directories",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaDirectoriesCreate,
					&betaDirectoriesUpdate,
					&betaDirectoriesList,
					&betaDirectoriesDelete,
					&betaDirectoriesGet,
				},
			},
			{
				Name:     "beta:directories:files",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaDirectoriesFilesUpdate,
					&betaDirectoriesFilesList,
					&betaDirectoriesFilesDelete,
					&betaDirectoriesFilesAdd,
					&betaDirectoriesFilesGet,
					&betaDirectoriesFilesUpload,
				},
			},
			{
				Name:     "beta:split",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&betaSplitCreate,
					&betaSplitList,
					&betaSplitGet,
				},
			},
			{
				Name:     "alpha:verify",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&alphaVerifyCreate,
					&alphaVerifyList,
					&alphaVerifyCancel,
					&alphaVerifyGet,
					&alphaVerifyGetDetails,
				},
			},
			{
				Name:            "@manpages",
				Usage:           "Generate documentation for 'man'",
				UsageText:       "llp @manpages [-o llp.1] [--gzip]",
				Hidden:          true,
				Action:          generateManpages,
				HideHelpCommand: true,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "write manpages to the given folder",
						Value:   "man",
					},
					&cli.BoolFlag{
						Name:    "gzip",
						Aliases: []string{"z"},
						Usage:   "output gzipped manpage files to .gz",
						Value:   true,
					},
					&cli.BoolFlag{
						Name:    "text",
						Aliases: []string{"z"},
						Usage:   "output uncompressed text files",
						Value:   false,
					},
				},
			},
			{
				Name:            "__complete",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.ExecuteShellCompletion,
			},
			{
				Name:            "@completion",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.OutputCompletionScript,
			},
		},
		HideHelpCommand: true,
	}
}

func generateManpages(ctx context.Context, c *cli.Command) error {
	manpage, err := docs.ToManWithSection(Command, 1)
	if err != nil {
		return err
	}
	dir := c.String("output")
	err = os.MkdirAll(filepath.Join(dir, "man1"), 0755)
	if err != nil {
		// handle error
	}
	if c.Bool("text") {
		file, err := os.Create(filepath.Join(dir, "man1", "llp.1"))
		if err != nil {
			return err
		}
		defer file.Close()
		if _, err := file.WriteString(manpage); err != nil {
			return err
		}
	}
	if c.Bool("gzip") {
		file, err := os.Create(filepath.Join(dir, "man1", "llp.1.gz"))
		if err != nil {
			return err
		}
		defer file.Close()
		gzWriter := gzip.NewWriter(file)
		defer gzWriter.Close()
		_, err = gzWriter.Write([]byte(manpage))
		if err != nil {
			return err
		}
	}
	fmt.Printf("Wrote manpages to %s\n", dir)
	return nil
}
