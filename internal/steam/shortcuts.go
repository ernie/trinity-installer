package steam

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

type Shortcut struct {
	AppID         uint32
	AppName       string
	Exe           string
	LaunchOptions string
	OpenVR        bool   // "Include in VR Library"
	Fields        string // each field's name and kind, sorted
}

// Steam reads shortcut fields case-insensitively.
func field(e map[string]any, name string) (string, any) {
	if v, ok := e[name]; ok {
		return name, v
	}
	for k, v := range e {
		if strings.EqualFold(k, name) {
			return k, v
		}
	}
	return name, nil
}

func text(e map[string]any, name string) string {
	_, v := field(e, name)
	s, _ := v.(string)
	return s
}

func number(e map[string]any, name string) (int32, bool) {
	_, v := field(e, name)
	n, ok := v.(int32)
	return n, ok
}

// set writes under the entry's own spelling, so a field never appears twice.
func set(e map[string]any, name string, v any) {
	k, _ := field(e, name)
	e[k] = v
}

func ParseShortcuts(b []byte) ([]Shortcut, error) {
	root, err := ParseBinaryVDF(b)
	if err != nil {
		return nil, err
	}
	var list map[string]any
	for k, v := range root {
		if strings.EqualFold(k, "shortcuts") {
			list, _ = v.(map[string]any)
		}
	}
	if list == nil {
		return nil, fmt.Errorf("no shortcuts map in file")
	}
	var out []Shortcut
	for _, v := range list {
		e, ok := v.(map[string]any)
		if !ok {
			continue
		}
		var s Shortcut
		if id, ok := number(e, "appid"); ok {
			s.AppID = uint32(id)
		}
		s.AppName = text(e, "AppName")
		s.Exe = text(e, "Exe")
		s.LaunchOptions = text(e, "LaunchOptions")
		vr, _ := number(e, "OpenVR")
		s.OpenVR = vr != 0
		var fields []string
		for k, v := range e {
			kind := "text"
			switch v.(type) {
			case int32:
				kind = "number"
			case map[string]any:
				kind = "group"
			}
			fields = append(fields, fmt.Sprintf("%s (%s)", k, kind))
		}
		sort.Strings(fields)
		s.Fields = strings.Join(fields, ", ")
		out = append(out, s)
	}
	return out, nil
}

// normalizeExe makes the quoted, backslash-separated paths Steam stores comparable with a plain exe path.
func normalizeExe(exe string) string {
	return path.Clean(strings.ReplaceAll(strings.Trim(exe, `"`), `\`, "/"))
}

// FindAppID matches the shortcut whose Exe is exe; Steam stores the exe quoted.
func FindAppID(shortcuts []Shortcut, exe string) (uint32, bool) {
	want := normalizeExe(exe)
	for _, s := range shortcuts {
		if normalizeExe(s.Exe) == want {
			return s.AppID, true
		}
	}
	return 0, false
}
