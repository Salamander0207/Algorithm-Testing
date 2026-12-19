// Package main provides the Advent of Code problem selector and runner.
// Run it as a package with `go run ./cmd/aoc` so registry.go is compiled too.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"aoc"

	"github.com/AlecAivazis/survey/v2"
	"github.com/AlecAivazis/survey/v2/terminal"
	"github.com/spf13/cobra"
)

const registryNotice = "If a solver is not listed, add its package to cmd/aoc/registry.go."

// problemChoice binds a registered solver to its two input files.
type problemChoice struct {
	name       string
	solver     aoc.ProblemSolver
	inputFiles []string
}

func main() {
	if err := newRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCommand() *cobra.Command {
	var problemName string

	cmd := &cobra.Command{
		Use:           "aoc",
		Short:         "Select and run an Advent of Code problem",
		Long:          "Select and run a registered Advent of Code problem.\n\nRun the package with `go run ./cmd/aoc` so registry.go is included.\n\n" + registryNotice,
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, err := filepath.Abs(".")
			if err != nil {
				return fmt.Errorf("resolve Advent of Code directory: %w", err)
			}

			choices, err := discoverProblems(root)
			if err != nil {
				return err
			}

			selected := -1
			if problemName != "" {
				for i := range choices {
					if choices[i].name == problemName {
						selected = i
						break
					}
				}
				if selected == -1 {
					return fmt.Errorf("unknown problem %q. %s Available problems: %s", problemName, registryNotice, problemLabels(choices))
				}
			} else {
				options := make([]string, len(choices))
				for i := range choices {
					options[i] = choices[i].name
				}
				prompt := &survey.Select{
					Message: "Choose an Advent of Code problem:",
					Options: options,
				}
				if _, err := fmt.Fprintln(cmd.ErrOrStderr(), registryNotice); err != nil {
					return fmt.Errorf("print registry notice: %w", err)
				}
				if err := survey.AskOne(prompt, &selected); err != nil {
					if errors.Is(err, terminal.InterruptErr) {
						return nil
					}
					return fmt.Errorf("select a problem: %w", err)
				}
			}

			choice := choices[selected]
			return aoc.Run(
				choice.name,
				choice.inputFiles[0],
				choice.inputFiles[1],
				choice.solver,
				cmd.OutOrStdout(),
			)
		},
	}
	cmd.Flags().StringVar(&problemName, "problem", "", "run a problem directly (format: y_YEAR/PROBLEM)")
	return cmd
}

// discoverProblems builds the selector options from the compile-time registry
// and verifies that each solver has exactly two input files.
func discoverProblems(root string) ([]problemChoice, error) {
	choices := make([]problemChoice, 0, len(registeredProblems))
	for _, registered := range registeredProblems {
		if registered.solver == nil {
			return nil, fmt.Errorf("problem %q has no solver", registered.name)
		}

		inputDir := filepath.Join(root, "files", filepath.Base(registered.name))
		info, err := os.Stat(inputDir)
		if err != nil {
			return nil, fmt.Errorf("inspect input directory for %s: %w", registered.name, err)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("input path %q is not a directory", inputDir)
		}

		inputFiles, err := textFiles(inputDir)
		if err != nil {
			return nil, err
		}
		if len(inputFiles) != 2 {
			return nil, fmt.Errorf("%q must contain exactly two .txt input files; found %d", inputDir, len(inputFiles))
		}

		choices = append(choices, problemChoice{
			name:       filepath.ToSlash(registered.name),
			solver:     registered.solver,
			inputFiles: inputFiles,
		})
	}
	if len(choices) == 0 {
		return nil, fmt.Errorf("no problems registered; add a solver to cmd/aoc/registry.go")
	}
	sort.Slice(choices, func(i, j int) bool {
		return choices[i].name < choices[j].name
	})
	return choices, nil
}

// textFiles returns .txt files in lexical order, assigning the first file to
// Part 1 and the second to Part 2.
func textFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read input folder %q: %w", dir, err)
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".txt") {
			continue
		}
		files = append(files, filepath.Join(dir, entry.Name()))
	}
	sort.Strings(files)
	return files, nil
}

func problemLabels(choices []problemChoice) string {
	labels := make([]string, len(choices))
	for i := range choices {
		labels[i] = choices[i].name
	}
	return strings.Join(labels, ", ")
}
