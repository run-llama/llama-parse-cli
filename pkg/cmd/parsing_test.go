// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/run-llama/llama-parse-cli/internal/mocktest"
	"github.com/run-llama/llama-parse-cli/internal/requestflag"
)

func TestParsingCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"parsing", "create",
			"--tier", "fast",
			"--version", "latest",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--project-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--agentic-options", "{custom_prompt: custom_prompt}",
			"--client-name", "client_name",
			"--configuration-id", "configuration_id",
			"--crop-box", "{bottom: 0, left: 0, right: 0, top: 0}",
			"--disable-cache=true",
			"--fast-options", "{preserve_typographic_punctuation: true}",
			"--file-id", "file_id",
			"--http-proxy", "https:",
			"--input-options", "{html: {make_all_elements_visible: true, remove_fixed_elements: true, remove_navigation_elements: true}, image: {camera_photo_correction: true, page_dewarp: true}, pdf: {}, presentation: {include_hidden_slides: true, out_of_bounds_content: true, skip_embedded_data: true}, spreadsheet: {detect_sub_tables_in_sheets: true, extract_cell_styles: true, force_formula_computation_in_sheets: true, include_hidden_sheets: true}}",
			"--output-options", "{additional_outputs: [stripped_md, concatenated_stripped_txt, word_bbox], extract_printed_page_number: true, granular_bboxes: [word, line, cell], images_to_save: [embedded], markdown: {annotate_line_numbers: true, annotate_links: true, annotate_revisions: true, charts_as_images: true, diagrams_as_images: true, inline_images: true, tables: {compact_markdown_tables: true, markdown_table_multiline_separator: markdown_table_multiline_separator, merge_continued_tables: true, output_tables_as_markdown: true}}, max_rows_per_table: 50, save_output_pdf: true, spatial_text: {do_not_unroll_columns: true, preserve_layout_alignment_across_pages: true, preserve_very_small_text: true}, tables_as_spreadsheet: {enable: true, guess_sheet_name: true}, watermark_handling: remove}",
			"--page-ranges", "{max_pages: 1, target_pages: target_pages}",
			"--processing-control", "{job_failure_conditions: {allowed_page_failure_ratio: 1, fail_on_buggy_font: true, fail_on_image_extraction_error: true, fail_on_image_ocr_error: true, fail_on_markdown_reconstruction_error: true}, timeouts: {base_in_seconds: 1, extra_time_per_page_in_seconds: 1}}",
			"--processing-options", "{aggressive_table_extraction: true, auto_mode_configuration: [{parsing_conf: {adaptive_long_table: true, aggressive_table_extraction: true, crop_box: {bottom: 0, left: 0, right: 0, top: 0}, custom_prompt: custom_prompt, extract_layout: true, high_res_ocr: true, ignore: {ignore_diagonal_text: true, ignore_hidden_text: true}, language: language, outlined_table_extraction: true, presentation: {out_of_bounds_content: true, skip_embedded_data: true}, spatial_text: {do_not_unroll_columns: true, preserve_layout_alignment_across_pages: true, preserve_very_small_text: true}, specialized_chart_parsing: agentic, tier: agentic, version: latest}, document_longer_than_n_pages: 5, document_shorter_than_n_pages: 5, filename_match_glob: '*.txt', filename_match_glob_list: [string], filename_regexp: filename_regexp, filename_regexp_mode: filename_regexp_mode, full_page_image_in_page: true, full_page_image_in_page_threshold: 0, image_in_page: true, layout_element_in_page: layout_element_in_page, layout_element_in_page_confidence_threshold: 0, min_complexity: high, page_contains_at_least_n_charts: 0, page_contains_at_least_n_images: 0, page_contains_at_least_n_layout_elements: 0, page_contains_at_least_n_lines: 0, page_contains_at_least_n_links: 0, page_contains_at_least_n_numbers: 0, page_contains_at_least_n_percent_numbers: 0, page_contains_at_least_n_tables: 0, page_contains_at_least_n_words: 0, page_contains_at_most_n_charts: 0, page_contains_at_most_n_images: 0, page_contains_at_most_n_layout_elements: 0, page_contains_at_most_n_lines: 0, page_contains_at_most_n_links: 0, page_contains_at_most_n_numbers: 0, page_contains_at_most_n_percent_numbers: 0, page_contains_at_most_n_tables: 0, page_contains_at_most_n_words: 0, page_longer_than_n_chars: 0, page_md_error: true, page_shorter_than_n_chars: 0, regexp_in_page: regexp_in_page, regexp_in_page_mode: regexp_in_page_mode, table_in_page: true, text_in_page: text_in_page, trigger_mode: trigger_mode}], confidence_score_effort: high, cost_optimizer: {enable: true}, disable_heuristics: true, forms: enrich, ignore: {ignore_diagonal_text: true, ignore_hidden_text: true, ignore_text_in_image: true}, ocr_parameters: {languages: [abq]}, specialized_chart_parsing: agentic}",
			"--source-url", "https:",
			"--user-metadata", "{owner: jerry, team: research}",
			"--webhook-configuration-id", "[whc-..., whc-...]",
			"--webhook-configuration", "{webhook_events: [parse.success, parse.error], webhook_headers: {foo: bar}, webhook_output_format: json, webhook_signing_secret: webhook_signing_secret, webhook_url: 'https:'}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(parsingCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"parsing", "create",
			"--tier", "fast",
			"--version", "latest",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--project-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--agentic-options.custom-prompt", "custom_prompt",
			"--client-name", "client_name",
			"--configuration-id", "configuration_id",
			"--crop-box.bottom", "0",
			"--crop-box.left", "0",
			"--crop-box.right", "0",
			"--crop-box.top", "0",
			"--disable-cache=true",
			"--fast-options.preserve-typographic-punctuation=true",
			"--file-id", "file_id",
			"--http-proxy", "https:",
			"--input-options.html", "{make_all_elements_visible: true, remove_fixed_elements: true, remove_navigation_elements: true}",
			"--input-options.image", "{camera_photo_correction: true, page_dewarp: true}",
			"--input-options.pdf", "{}",
			"--input-options.presentation", "{include_hidden_slides: true, out_of_bounds_content: true, skip_embedded_data: true}",
			"--input-options.spreadsheet", "{detect_sub_tables_in_sheets: true, extract_cell_styles: true, force_formula_computation_in_sheets: true, include_hidden_sheets: true}",
			"--output-options.additional-outputs", "[stripped_md, concatenated_stripped_txt, word_bbox]",
			"--output-options.extract-printed-page-number=true",
			"--output-options.granular-bboxes", "[word, line, cell]",
			"--output-options.images-to-save", "[embedded]",
			"--output-options.markdown", "{annotate_line_numbers: true, annotate_links: true, annotate_revisions: true, charts_as_images: true, diagrams_as_images: true, inline_images: true, tables: {compact_markdown_tables: true, markdown_table_multiline_separator: markdown_table_multiline_separator, merge_continued_tables: true, output_tables_as_markdown: true}}",
			"--output-options.max-rows-per-table", "50",
			"--output-options.save-output-pdf=true",
			"--output-options.spatial-text", "{do_not_unroll_columns: true, preserve_layout_alignment_across_pages: true, preserve_very_small_text: true}",
			"--output-options.tables-as-spreadsheet", "{enable: true, guess_sheet_name: true}",
			"--output-options.watermark-handling", "remove",
			"--page-ranges.max-pages", "1",
			"--page-ranges.target-pages", "target_pages",
			"--processing-control.job-failure-conditions", "{allowed_page_failure_ratio: 1, fail_on_buggy_font: true, fail_on_image_extraction_error: true, fail_on_image_ocr_error: true, fail_on_markdown_reconstruction_error: true}",
			"--processing-control.timeouts", "{base_in_seconds: 1, extra_time_per_page_in_seconds: 1}",
			"--processing-options.aggressive-table-extraction=true",
			"--processing-options.auto-mode-configuration", "[{parsing_conf: {adaptive_long_table: true, aggressive_table_extraction: true, crop_box: {bottom: 0, left: 0, right: 0, top: 0}, custom_prompt: custom_prompt, extract_layout: true, high_res_ocr: true, ignore: {ignore_diagonal_text: true, ignore_hidden_text: true}, language: language, outlined_table_extraction: true, presentation: {out_of_bounds_content: true, skip_embedded_data: true}, spatial_text: {do_not_unroll_columns: true, preserve_layout_alignment_across_pages: true, preserve_very_small_text: true}, specialized_chart_parsing: agentic, tier: agentic, version: latest}, document_longer_than_n_pages: 5, document_shorter_than_n_pages: 5, filename_match_glob: '*.txt', filename_match_glob_list: [string], filename_regexp: filename_regexp, filename_regexp_mode: filename_regexp_mode, full_page_image_in_page: true, full_page_image_in_page_threshold: 0, image_in_page: true, layout_element_in_page: layout_element_in_page, layout_element_in_page_confidence_threshold: 0, min_complexity: high, page_contains_at_least_n_charts: 0, page_contains_at_least_n_images: 0, page_contains_at_least_n_layout_elements: 0, page_contains_at_least_n_lines: 0, page_contains_at_least_n_links: 0, page_contains_at_least_n_numbers: 0, page_contains_at_least_n_percent_numbers: 0, page_contains_at_least_n_tables: 0, page_contains_at_least_n_words: 0, page_contains_at_most_n_charts: 0, page_contains_at_most_n_images: 0, page_contains_at_most_n_layout_elements: 0, page_contains_at_most_n_lines: 0, page_contains_at_most_n_links: 0, page_contains_at_most_n_numbers: 0, page_contains_at_most_n_percent_numbers: 0, page_contains_at_most_n_tables: 0, page_contains_at_most_n_words: 0, page_longer_than_n_chars: 0, page_md_error: true, page_shorter_than_n_chars: 0, regexp_in_page: regexp_in_page, regexp_in_page_mode: regexp_in_page_mode, table_in_page: true, text_in_page: text_in_page, trigger_mode: trigger_mode}]",
			"--processing-options.confidence-score-effort", "high",
			"--processing-options.cost-optimizer", "{enable: true}",
			"--processing-options.disable-heuristics=true",
			"--processing-options.forms", "enrich",
			"--processing-options.ignore", "{ignore_diagonal_text: true, ignore_hidden_text: true, ignore_text_in_image: true}",
			"--processing-options.ocr-parameters", "{languages: [abq]}",
			"--processing-options.specialized-chart-parsing", "agentic",
			"--source-url", "https:",
			"--user-metadata", "{owner: jerry, team: research}",
			"--webhook-configuration-id", "[whc-..., whc-...]",
			"--webhook-configuration.webhook-events", "[parse.success, parse.error]",
			"--webhook-configuration.webhook-headers", "{foo: bar}",
			"--webhook-configuration.webhook-output-format", "json",
			"--webhook-configuration.webhook-signing-secret", "webhook_signing_secret",
			"--webhook-configuration.webhook-url", "https:",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"tier: fast\n" +
			"version: latest\n" +
			"agentic_options:\n" +
			"  custom_prompt: custom_prompt\n" +
			"client_name: client_name\n" +
			"configuration_id: configuration_id\n" +
			"crop_box:\n" +
			"  bottom: 0\n" +
			"  left: 0\n" +
			"  right: 0\n" +
			"  top: 0\n" +
			"disable_cache: true\n" +
			"fast_options:\n" +
			"  preserve_typographic_punctuation: true\n" +
			"file_id: file_id\n" +
			"http_proxy: 'https:'\n" +
			"input_options:\n" +
			"  html:\n" +
			"    make_all_elements_visible: true\n" +
			"    remove_fixed_elements: true\n" +
			"    remove_navigation_elements: true\n" +
			"  image:\n" +
			"    camera_photo_correction: true\n" +
			"    page_dewarp: true\n" +
			"  pdf: {}\n" +
			"  presentation:\n" +
			"    include_hidden_slides: true\n" +
			"    out_of_bounds_content: true\n" +
			"    skip_embedded_data: true\n" +
			"  spreadsheet:\n" +
			"    detect_sub_tables_in_sheets: true\n" +
			"    extract_cell_styles: true\n" +
			"    force_formula_computation_in_sheets: true\n" +
			"    include_hidden_sheets: true\n" +
			"output_options:\n" +
			"  additional_outputs:\n" +
			"    - stripped_md\n" +
			"    - concatenated_stripped_txt\n" +
			"    - word_bbox\n" +
			"  extract_printed_page_number: true\n" +
			"  granular_bboxes:\n" +
			"    - word\n" +
			"    - line\n" +
			"    - cell\n" +
			"  images_to_save:\n" +
			"    - embedded\n" +
			"  markdown:\n" +
			"    annotate_line_numbers: true\n" +
			"    annotate_links: true\n" +
			"    annotate_revisions: true\n" +
			"    charts_as_images: true\n" +
			"    diagrams_as_images: true\n" +
			"    inline_images: true\n" +
			"    tables:\n" +
			"      compact_markdown_tables: true\n" +
			"      markdown_table_multiline_separator: markdown_table_multiline_separator\n" +
			"      merge_continued_tables: true\n" +
			"      output_tables_as_markdown: true\n" +
			"  max_rows_per_table: 50\n" +
			"  save_output_pdf: true\n" +
			"  spatial_text:\n" +
			"    do_not_unroll_columns: true\n" +
			"    preserve_layout_alignment_across_pages: true\n" +
			"    preserve_very_small_text: true\n" +
			"  tables_as_spreadsheet:\n" +
			"    enable: true\n" +
			"    guess_sheet_name: true\n" +
			"  watermark_handling: remove\n" +
			"page_ranges:\n" +
			"  max_pages: 1\n" +
			"  target_pages: target_pages\n" +
			"processing_control:\n" +
			"  job_failure_conditions:\n" +
			"    allowed_page_failure_ratio: 1\n" +
			"    fail_on_buggy_font: true\n" +
			"    fail_on_image_extraction_error: true\n" +
			"    fail_on_image_ocr_error: true\n" +
			"    fail_on_markdown_reconstruction_error: true\n" +
			"  timeouts:\n" +
			"    base_in_seconds: 1\n" +
			"    extra_time_per_page_in_seconds: 1\n" +
			"processing_options:\n" +
			"  aggressive_table_extraction: true\n" +
			"  auto_mode_configuration:\n" +
			"    - parsing_conf:\n" +
			"        adaptive_long_table: true\n" +
			"        aggressive_table_extraction: true\n" +
			"        crop_box:\n" +
			"          bottom: 0\n" +
			"          left: 0\n" +
			"          right: 0\n" +
			"          top: 0\n" +
			"        custom_prompt: custom_prompt\n" +
			"        extract_layout: true\n" +
			"        high_res_ocr: true\n" +
			"        ignore:\n" +
			"          ignore_diagonal_text: true\n" +
			"          ignore_hidden_text: true\n" +
			"        language: language\n" +
			"        outlined_table_extraction: true\n" +
			"        presentation:\n" +
			"          out_of_bounds_content: true\n" +
			"          skip_embedded_data: true\n" +
			"        spatial_text:\n" +
			"          do_not_unroll_columns: true\n" +
			"          preserve_layout_alignment_across_pages: true\n" +
			"          preserve_very_small_text: true\n" +
			"        specialized_chart_parsing: agentic\n" +
			"        tier: agentic\n" +
			"        version: latest\n" +
			"      document_longer_than_n_pages: 5\n" +
			"      document_shorter_than_n_pages: 5\n" +
			"      filename_match_glob: '*.txt'\n" +
			"      filename_match_glob_list:\n" +
			"        - string\n" +
			"      filename_regexp: filename_regexp\n" +
			"      filename_regexp_mode: filename_regexp_mode\n" +
			"      full_page_image_in_page: true\n" +
			"      full_page_image_in_page_threshold: 0\n" +
			"      image_in_page: true\n" +
			"      layout_element_in_page: layout_element_in_page\n" +
			"      layout_element_in_page_confidence_threshold: 0\n" +
			"      min_complexity: high\n" +
			"      page_contains_at_least_n_charts: 0\n" +
			"      page_contains_at_least_n_images: 0\n" +
			"      page_contains_at_least_n_layout_elements: 0\n" +
			"      page_contains_at_least_n_lines: 0\n" +
			"      page_contains_at_least_n_links: 0\n" +
			"      page_contains_at_least_n_numbers: 0\n" +
			"      page_contains_at_least_n_percent_numbers: 0\n" +
			"      page_contains_at_least_n_tables: 0\n" +
			"      page_contains_at_least_n_words: 0\n" +
			"      page_contains_at_most_n_charts: 0\n" +
			"      page_contains_at_most_n_images: 0\n" +
			"      page_contains_at_most_n_layout_elements: 0\n" +
			"      page_contains_at_most_n_lines: 0\n" +
			"      page_contains_at_most_n_links: 0\n" +
			"      page_contains_at_most_n_numbers: 0\n" +
			"      page_contains_at_most_n_percent_numbers: 0\n" +
			"      page_contains_at_most_n_tables: 0\n" +
			"      page_contains_at_most_n_words: 0\n" +
			"      page_longer_than_n_chars: 0\n" +
			"      page_md_error: true\n" +
			"      page_shorter_than_n_chars: 0\n" +
			"      regexp_in_page: regexp_in_page\n" +
			"      regexp_in_page_mode: regexp_in_page_mode\n" +
			"      table_in_page: true\n" +
			"      text_in_page: text_in_page\n" +
			"      trigger_mode: trigger_mode\n" +
			"  confidence_score_effort: high\n" +
			"  cost_optimizer:\n" +
			"    enable: true\n" +
			"  disable_heuristics: true\n" +
			"  forms: enrich\n" +
			"  ignore:\n" +
			"    ignore_diagonal_text: true\n" +
			"    ignore_hidden_text: true\n" +
			"    ignore_text_in_image: true\n" +
			"  ocr_parameters:\n" +
			"    languages:\n" +
			"      - abq\n" +
			"  specialized_chart_parsing: agentic\n" +
			"source_url: 'https:'\n" +
			"user_metadata:\n" +
			"  owner: jerry\n" +
			"  team: research\n" +
			"webhook_configuration_ids:\n" +
			"  - whc-...\n" +
			"  - whc-...\n" +
			"webhook_configurations:\n" +
			"  - webhook_events:\n" +
			"      - parse.success\n" +
			"      - parse.error\n" +
			"    webhook_headers:\n" +
			"      foo: bar\n" +
			"    webhook_output_format: json\n" +
			"    webhook_signing_secret: webhook_signing_secret\n" +
			"    webhook_url: 'https:'\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"parsing", "create",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--project-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		)
	})
}

func TestParsingList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"parsing", "list",
			"--max-items", "10",
			"--created-at-on-or-after", "'2019-12-27T18:11:19.117Z'",
			"--created-at-on-or-before", "'2019-12-27T18:11:19.117Z'",
			"--job-id", "[string, string]",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--page-size", "1",
			"--page-token", "page_token",
			"--project-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--status", "CANCELLED",
		)
	})
}

func TestParsingDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"parsing", "delete",
			"--job-id", "job_id",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--project-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		)
	})
}

func TestParsingCancel(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"parsing", "cancel",
			"--job-id", "job_id",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--project-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		)
	})
}

func TestParsingGet(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"parsing", "get",
			"--job-id", "job_id",
			"--expand", "string",
			"--image-filenames", "image_filenames",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--project-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		)
	})
}

func TestParsingGetCompletion(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"parsing", "get-completion",
			"--job-id", "job_id",
			"--condition", "running",
			"--expand", "string",
			"--image-filenames", "image_filenames",
			"--organization-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--project-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--timeout-seconds", "0",
		)
	})
}

func TestParsingListVersions(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"parsing", "list-versions",
		)
	})
}
