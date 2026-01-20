package fzf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const defaultExecutable = "fzf"

type Fzf struct {
	process *exec.Cmd
	stdin   *bytes.Buffer
	stdout  *bytes.Buffer
	opts    []string
}

func New(executable string, opts []string) (*Fzf, error) {
	path, err := exec.LookPath(executable)
	if err != nil {
		path = executable
	}

	cmd := exec.Command(path, opts...)
	stdin := &bytes.Buffer{}
	stdout := &bytes.Buffer{}

	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	return &Fzf{
		process: cmd,
		stdin:   stdin,
		stdout:  stdout,
		opts:    opts,
	}, nil
}

func LoadWithOptions(executable string, opts *Options) (*Fzf, error) {
	return New(executable, opts.Build())
}

func (f *Fzf) AddLines(lines []string, flushLast bool) {
	for i, line := range lines {
		shouldFlush := flushLast && i == len(lines)-1
		f.toStdin(line, shouldFlush)
	}
	if flushLast {
		f.stdin.Reset()
	}
}

func (f *Fzf) IsAlive() bool {
	return f.process.Process != nil
}

func (f *Fzf) Close() {
	f.stdin.Reset()
}

func (f *Fzf) toStdin(data string, flush bool) bool {
	_, err := f.stdin.WriteString(data + "\n")
	if err != nil {
		return false
	}
	if flush {
		f.stdin.Reset()
	}
	return true
}

func (f *Fzf) GetOutput() (string, []string, error) {
	if err := f.process.Wait(); err != nil {
		return "", nil, err
	}

	output := strings.TrimSuffix(f.stdout.String(), "\n")
	if output == "" {
		return "", nil, nil
	}

	isMulti := false
	for _, opt := range f.opts {
		if opt == "-m" || opt == "--multi" {
			isMulti = true
			break
		}
	}

	if isMulti {
		return "", strings.Split(output, "\n"), nil
	}

	return output, nil, nil
}

func (f *Fzf) PipeFromStream(stream []string, flushLast bool) {
	f.AddLines(stream, flushLast)
}

func (f *Fzf) String() string {
	return "Fzf{executable: " + f.process.Path + "}"
}

func (f *Fzf) Process() *exec.Cmd {
	return f.process
}

type FzfPromptResult struct {
	Query   string
	Results []string
}

func FzfPrompt(
	components []interface{},
	processor func(interface{}) string,
	executable string,
	opts *Options,
) (interface{}, []interface{}, error) {
	fzf, err := LoadWithOptions(executable, opts)
	if err != nil {
		return nil, nil, err
	}
	defer fzf.Close()

	processedToOriginal := make(map[string]interface{})
	processedValues := make([]string, len(components))

	if processor != nil {
		for i, comp := range components {
			processed := processor(comp)
			processedValues[i] = processed
			if _, exists := processedToOriginal[processed]; exists {
				processedValues[i] = processed + "*"
			}
			processedToOriginal[processedValues[i]] = comp
		}
	} else {
		for i, comp := range components {
			processedValues[i] = fmt.Sprintf("%v", comp)
			processedToOriginal[processedValues[i]] = comp
		}
	}

	fzf.AddLines(processedValues, true)

	query, results, err := fzf.GetOutput()
	if err != nil {
		return nil, nil, err
	}

	if query == "" && len(results) == 0 {
		return nil, nil, nil
	}

	if len(results) > 0 {
		originalResults := make([]interface{}, len(results))
		for i, res := range results {
			originalResults[i] = processedToOriginal[res]
		}
		return nil, originalResults, nil
	}

	return processedToOriginal[query], nil, nil
}

func GetFzfVersion(executable string) (string, error) {
	fzf, err := New(executable, []string{"--version"})
	if err != nil {
		return "", err
	}
	defer fzf.Close()

	version, _, err := fzf.GetOutput()
	return version, err
}

func (r *FzfPromptResult) MarshalJSON() ([]byte, error) {
	type Alias FzfPromptResult
	return json.Marshal(&struct {
		Query   string
		Results []string
	}{
		Query:   r.Query,
		Results: r.Results,
	})
}

func (r *FzfPromptResult) UnmarshalJSON(data []byte) error {
	type Alias FzfPromptResult
	aux := &struct {
		Query   string
		Results []string
	}{}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	r.Query = aux.Query
	r.Results = aux.Results
	return nil
}
