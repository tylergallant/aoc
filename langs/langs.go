package langs

import (
	"errors"
)

var ErrUnrecognizedLang = errors.New("Unrecognized Language")

type ScaffoldVars struct {
	Year, Day int
}

type SolveVars struct {
	Year, Day int
}

type Lang struct {
	Name     string
	Scaffold func(vars ScaffoldVars) error
	Solve    func(vars SolveVars) error
}

var Langs = []Lang{
	Go,
}

func LangNames() []string {
	langNames := []string{}
	for i := range Langs {
		langNames = append(langNames, Langs[i].Name)
	}
	return langNames
}

func GetLangByName(name string) (*Lang, error) {
	for i := range Langs {
		if name == Langs[i].Name {
			return &Langs[i], nil
		}
	}
	return nil, ErrUnrecognizedLang
}
