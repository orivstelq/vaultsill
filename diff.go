package main

import (
	"maps"
	"reflect"
	"slices"
)

type snapshotChange struct {
	Before *Entry `json:"before,omitempty"`
	After  *Entry `json:"after,omitempty"`
}

// diffSnapshots compares validated entries by path, independently of manifest order.
func diffSnapshots(before, after Snapshot) []snapshotChange {
	paths := make(map[string]snapshotChange)
	for _, e := range before.Entries {
		paths[e.Path] = snapshotChange{Before: &e}
	}
	for _, e := range after.Entries {
		c := paths[e.Path]
		c.After = &e
		paths[e.Path] = c
	}
	changes := []snapshotChange{}
	for _, name := range slices.Sorted(maps.Keys(paths)) {
		c := paths[name]
		if !reflect.DeepEqual(c.Before, c.After) {
			changes = append(changes, c)
		}
	}
	return changes
}
