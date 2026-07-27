package main

import (
	"slices"
)

func (d *Diffs) GetUnfollows(old, latest []string) *Diffs {
	for i := range old {
		found := false
		if slices.Contains(latest, old[i]) {
			found = true
		}
		if !found {
			d.UserID = append(d.UserID, old[i])
			d.Action = append(d.Action, "unfollowed")
		}
	}
	return d

}

func (d *Diffs) GetFollows(latest, old []string) *Diffs {
	for i := range latest {
		found := false
		if slices.Contains(old, latest[i]) {
			found = true
		}
		if !found {
			d.UserID = append(d.UserID, latest[i])
			d.Action = append(d.Action, "followed")
		}
	}
	return d
}
