package langs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"text/template"
)

var Go = Lang{
	Name:     "go",
	Scaffold: ScaffoldGo,
	Solve:    SolveGo,
}

func scaffoldError(originalError error) error {
	return fmt.Errorf("ScaffoldError: %w", originalError)
}

func scaffoldPaths(vars ScaffoldVars) (string, string, error) {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		return "", "", scaffoldError(errors.New("unable to get current file path"))
	}

	currentDir := filepath.Dir(currentFile)
	templatePath := filepath.Join(currentDir, "/templates/go/solution.go.tmpl")
	targetPath := filepath.Join(currentDir, fmt.Sprintf("../solutions/go/%d-%02d.go", vars.Year, vars.Day))
	return templatePath, targetPath, nil
}

func ScaffoldGo(vars ScaffoldVars) error {
	templatePath, targetPath, err := scaffoldPaths(vars)
	if err != nil {
		return err
	}

	t, err := template.ParseFiles(templatePath)
	if err != nil {
		return scaffoldError(err)
	}

	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return scaffoldError(err)
	}

	f, err := os.Create(targetPath)
	if err != nil {
		return scaffoldError(err)
	}
	defer f.Close()

	if err = t.Execute(f, &vars); err != nil {
		return scaffoldError(err)
	}
	return nil
}

type Solution func()

var solutions = map[int]map[int]Solution{}

func RegisterSolution(year, day int, solution Solution) {
	if solutions[year] == nil {
		solutions[year] = map[int]Solution{}
	}
	solutions[year][day] = solution
}

func SolveError(originalError error) error {
	return fmt.Errorf("RunError: %w", originalError)
}

func SolveGo(vars SolveVars) error {
	for year, days := range solutions {
		if year == vars.Year {
			for day, solution := range days {
				if day == vars.Day {
					solution()
					return nil
				}
			}
		}
	}
	err := fmt.Sprintf("No registered solution for %d day %02d", vars.Year, vars.Day)
	return SolveError(errors.New(err))
}
