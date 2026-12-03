package tool

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"

	codacy "github.com/codacy/codacy-engine-golang-seed/v6"
	"github.com/codacy/codacy-opengrep/internal/docgen"
	"github.com/samber/lo"
)

type SemgrepOutput struct {
	Results []SemgrepResult `json:"results"`
	Errors  []SemgrepError  `json:"errors"`
}

type SemgrepResult struct {
	CheckID       string          `json:"check_id"`
	Path          string          `json:"path"`
	StartLocation SemgrepLocation `json:"start"`
	EndLocation   SemgrepLocation `json:"end"`
	Extra         SemgrepExtra    `json:"extra"`
}

type SemgrepLocation struct {
	Line int `json:"line"`
}

type SemgrepExtra struct {
	IsIgnored   bool   `json:"is_ignored"`
	Message     string `json:"message"`
	RenderedFix string `json:"rendered_fix,omitempty"`
}

type SemgrepError struct {
	Level   string `json:"level"`
	RuleID  string `json:"rule_id"`
	Message string `json:"message"`
	// Opengrep reports the file of an error in the top-level "path" field
	Path     string               `json:"path"`
	Location SemgrepErrorLocation `json:"location"`
}

// file returns the file an error is about, or "" for errors that are not
// about a file, such as a rule that fails to parse.
func (e SemgrepError) file() string {
	if e.Path != "" {
		return e.Path
	}
	return e.Location.Path
}

type SemgrepErrorLocation struct {
	Path string `json:"path"`
}

// maxFilesPerBatch caps how many files get passed as CLI args per opengrep
// invocation, to avoid hitting the OS argument list size limit (ARG_MAX)
// on repos with a very large number of files.
const maxFilesPerBatch = 1000

func executeCommandForFiles(configurationFile *os.File, toolExecution codacy.ToolExecution, patternDescriptions *[]codacy.PatternDescription, files []string) ([]codacy.Result, error) {
	var results []codacy.Result

	for _, batch := range chunkFiles(files, maxFilesPerBatch) {
		semgrepCmd := createCommand(configurationFile, toolExecution.SourceDir, batch)

		semgrepOutput, semgrepError, err := runCommand(semgrepCmd)
		if err != nil {
			return nil, errors.New("Error running semgrep: " + *semgrepError + "\n" + err.Error())
		}

		output, err := parseCommandOutput(patternDescriptions, *semgrepOutput)
		if err != nil {
			return nil, err
		}
		results = append(results, output...)
	}

	return results, nil
}

func chunkFiles(files []string, size int) [][]string {
	if len(files) == 0 {
		return nil
	}

	var chunks [][]string
	for start := 0; start < len(files); start += size {
		end := min(start+size, len(files))
		chunks = append(chunks, files[start:end])
	}
	return chunks
}

func createCommand(configurationFile *os.File, sourceDir string, files []string) *exec.Cmd {
	params := createCommandParameters(configurationFile, files)
	cmd := exec.Command("/usr/local/bin/opengrep", params...)
	cmd.Dir = sourceDir

	return cmd
}

func createCommandParameters(configurationFile *os.File, filesToAnalyse []string) []string {

	// Reset file pointer to the beginning for later use
	if _, err := configurationFile.Seek(0, io.SeekStart); err != nil {
		fmt.Printf("Error resetting config file pointer: %v\n", err)
	}
	cmdParams := []string{
		"scan",
		"--json", //"-json_nodots",
		"--config", configurationFile.Name(),
		"--timeout", "20",
		"--timeout-threshold", "5",
		"--max-target-bytes", "150000",
		"--taint-intrafile",
		//"--error-recovery",
		"--max-memory", strconv.Itoa(opengrepMaxMemory()),
		"-j", strconv.Itoa(opengrepJobs()),
		//"-fast",
		// adding pro features
		//"--historical-secrets",
		//"-deep_inter_file",
		//"--deep-intra-file",
		//"--secrets",
		//"--pro",
	}
	// adding files to analyse
	cmdParams = append(
		cmdParams,
		filesToAnalyse...,
	)
	return cmdParams
}

func runCommand(cmd *exec.Cmd) (*string, *string, error) {
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmdOutput, err := cmd.Output()
	// Opengrep exits 2 when an error-level problem occurred (e.g. a rule that fails
	// to parse, which it then skips) but still prints the full JSON report. Its
	// errors are handled by appendErrorToResult, so the results are kept
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 2 && json.Valid(cmdOutput) {
		err = nil
	}
	if err != nil {
		stderrString := stderr.String()
		return nil, &stderrString, err
	}
	cmdOutputString := string(cmdOutput)
	return &cmdOutputString, nil, nil
}

func parseCommandOutput(patternDescriptions *[]codacy.PatternDescription, commandOutput string) ([]codacy.Result, error) {
	var result []codacy.Result

	// Convert the JSON string to a []byte slice
	jsonData := []byte(commandOutput)
	// Create a bytes.Reader from the []byte slice
	reader := bytes.NewReader(jsonData)
	// Create a JSON decoder
	decoder := json.NewDecoder(reader)
	// Read and process the JSON stream
	for {
		var semgrepOutput SemgrepOutput // or a struct that matches your JSON structure
		if err := decoder.Decode(&semgrepOutput); err != nil {
			if err == io.EOF {
				break // End of input
			}
			return nil, err
		}

		// Process the data
		result = appendIssueToResult(result, patternDescriptions, semgrepOutput)
		result = appendErrorToResult(result, semgrepOutput)
	}

	return result, nil
}

func appendIssueToResult(result []codacy.Result, patternDescriptions *[]codacy.PatternDescription, semgrepOutput SemgrepOutput) []codacy.Result {
	for _, semgrepRes := range semgrepOutput.Results {
		if semgrepRes.Extra.IsIgnored {
			continue
		}

		checkID := semgrepRes.CheckID
		if after, ok := strings.CutPrefix(checkID, "tmp."); ok {
			checkID = after
		}
		result = append(result, codacy.Issue{
			PatternID:  checkID,
			Message:    getMessage(patternDescriptions, checkID, strings.TrimSpace(semgrepRes.Extra.Message)),
			Line:       semgrepRes.StartLocation.Line,
			File:       semgrepRes.Path,
			Suggestion: semgrepRes.Extra.RenderedFix,
		})
	}

	return result
}

func getMessage(patternDescriptions *[]codacy.PatternDescription, id string, extraMessage string) string {
	// If message is empty, get the pattern title
	if extraMessage == "" {
		description, ok := lo.Find(*patternDescriptions, func(d codacy.PatternDescription) bool {
			return d.PatternID == id
		})
		if ok {
			return description.Description
		}
	}
	return docgen.GetFirstSentence(strings.ReplaceAll(extraMessage, "\n", " "))
}

func appendErrorToResult(result []codacy.Result, semgrepOutput SemgrepOutput) []codacy.Result {
	for _, semgrepError := range semgrepOutput.Errors {
		// Determine the size of the error message we're logging
		sizeMessage := 250

		//to avoid errors truncating messages with less than sizeMessage length
		if sizeMessage > len(semgrepError.Message) {
			sizeMessage = len(semgrepError.Message)
		}

		// The error message already with sizeMessage length
		truncatedMessage := semgrepError.Message[:sizeMessage]

		file := semgrepError.file()
		if file == "" {
			// Not about a user file (e.g. a rule that fails to parse, which Opengrep
			// then skips): log it for us instead of reporting it as a file error
			ruleID := strings.TrimPrefix(semgrepError.RuleID, "tmp.")
			fmt.Fprintf(os.Stderr, "opengrep %s (rule %q): %s\n", semgrepError.Level, ruleID, truncatedMessage)
			continue
		}

		// Append the error to the result but only if it doesn't contain
		// "Syntax error at line" to avoid logging syntax errors that are not relevant for the user
		if !strings.Contains(truncatedMessage, "Syntax error at line") {
			result = append(result, codacy.FileError{
				Message: truncatedMessage,
				File:    file,
			})
		}
	}
	return result
}