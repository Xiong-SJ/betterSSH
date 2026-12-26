package config

import (
	"errors"
	"strings"
)

// SaveIdentity switches the first IdentityFile in one Host block after setup.
// Leave all other directives (including additional identities) byte-for-byte intact.
func (f *File) SaveIdentity(index int, identity string) error {
	h, err := f.hostAt(index)
	if err != nil {
		return err
	}
	if strings.TrimSpace(identity) == "" || strings.ContainsAny(identity, "\x00\r\n") {
		return errors.New("invalid IdentityFile path")
	}
	value := formatValue(identity)
	var replace map[int]string
	var insert []string
	for _, field := range h.Fields {
		if strings.EqualFold(field.Key, "IdentityFile") {
			line := field.Indent + field.Key + " " + value
			if field.Comment != "" {
				line += " " + field.Comment
			}
			replace = map[int]string{field.Line: line}
			break
		}
	}
	if replace == nil {
		insert = []string{"    IdentityFile " + value}
	}
	old := f.Lines
	f.Lines = applyChanges(old, replace, nil, h.End, insert)
	if err := f.Save(); err != nil {
		f.Lines = old
		return err
	}
	f.reindex()
	return nil
}
