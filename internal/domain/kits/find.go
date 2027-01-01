package kits

import (
	"slices"
	"strings"
)

// Find returns the kits that have every word in search and all the chosen tags,
// sorted by name. Without any of those it is every kit. The kits are without
// Thumbnail and Ingested, so saving one to kit.json would lose those.
func (s *Service) Find(search string, chosen []string) ([]Kit, error) {
	kits, err := s.repository.all()
	if err != nil {
		return nil, err
	}
	list, err := s.tags.List()
	if err != nil {
		return nil, err
	}
	words := strings.Fields(strings.ToLower(search))
	return slices.DeleteFunc(kits, func(kit Kit) bool {
		return !kit.hasWords(words) || !kit.fits(chosen, list.Setting)
	}), nil
}

// hasWords tells whether every word is somewhere in the kit's name, producer,
// collection or tags. The words must be in lowercase, as those are.
func (k Kit) hasWords(words []string) bool {
	text := strings.Join(append([]string{k.Name, k.Producer, k.Collection}, k.Tags...), " ")
	for _, word := range words {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}

// fits tells whether the kit has all the chosen tags. A kit without any setting
// tag fits every setting, such as branches that can be used in any world.
func (k Kit) fits(chosen, settings []string) bool {
	isSetting := func(tag string) bool { return slices.Contains(settings, tag) }
	hasSetting := slices.ContainsFunc(k.Tags, isSetting)
	for _, tag := range chosen {
		if isSetting(tag) && !hasSetting {
			continue
		}
		if !slices.Contains(k.Tags, tag) {
			return false
		}
	}
	return true
}
