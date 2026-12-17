// Package prop membaca module.prop, satu-satunya sumber identitas module.
package prop

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

const Path = "deploy/magisk/module.prop"

type Module struct{ ID, Name, Version string }

func (m Module) Zip() string { return "dist/" + m.ID + "-" + m.Version + ".zip" }

var (
	idRe  = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9._-]+$`)
	verRe = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
)

func Load(path string) (Module, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Module{}, err
	}
	kv := map[string]string{}
	for _, l := range strings.Split(string(b), "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(l), "="); ok {
			kv[k] = v
		}
	}
	m := Module{kv["id"], kv["name"], kv["version"]}
	if !idRe.MatchString(m.ID) || !verRe.MatchString(m.Version) || m.Name == "" || strings.ContainsAny(m.Name, `'"`) {
		return m, fmt.Errorf("module.prop: id/name/version tidak valid")
	}
	return m, nil
}
