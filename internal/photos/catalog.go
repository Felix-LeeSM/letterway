package photos

import (
	"encoding/json"
	"errors"
	"regexp"
)

type Static struct {
	Full, Thumb   string
	Width, Height int
}

type CatalogSpec struct {
	PersonaID     string
	AvatarPhotoID string
	PhotoIDs      [2]string
}

type CatalogManifest struct {
	Avatars     map[string]string
	Attachments map[string]map[string]Static
}

var (
	ErrInvalidCatalog = errors.New("invalid photo catalog")
	catalogKeyPattern = regexp.MustCompile(`^[a-f0-9]{64}\.jpg$`)
)

func ValidateCatalog(raw []byte, specs []CatalogSpec) (CatalogManifest, error) {
	var entries map[string]Static
	if len(specs) != 16 || json.Unmarshal(raw, &entries) != nil || len(entries) != 48 {
		return CatalogManifest{}, ErrInvalidCatalog
	}
	avatars := make(map[string]string, len(specs))
	attachments := make(map[string]map[string]Static, len(specs))
	for _, spec := range specs {
		group := make(map[string]Static, 2)
		for i, id := range []string{spec.AvatarPhotoID, spec.PhotoIDs[0], spec.PhotoIDs[1]} {
			a, ok := entries[id]
			prefix := "personas/" + spec.PersonaID + "/" + id + "/"
			if !ok || !validCatalogPath(prefix, a.Full) || !validCatalogPath(prefix, a.Thumb) || min(a.Width, a.Height) < 1 || max(a.Width, a.Height) > 800 {
				return CatalogManifest{}, ErrInvalidCatalog
			}
			if i == 0 {
				if a.Width != 400 || a.Height != 400 {
					return CatalogManifest{}, ErrInvalidCatalog
				}
				avatars[spec.PersonaID] = a.Full
				continue
			}
			group[id] = a
		}
		attachments[spec.PersonaID] = group
	}
	return CatalogManifest{Avatars: avatars, Attachments: attachments}, nil
}

func validCatalogPath(prefix, key string) bool {
	return len(key) > len(prefix) && key[:len(prefix)] == prefix && catalogKeyPattern.MatchString(key[len(prefix):])
}
