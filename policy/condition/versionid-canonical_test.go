// Copyright (c) 2015-2021 MinIO, Inc.
//
// This file is part of MinIO Object Storage stack
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package condition

import "testing"

// A version ID in a condition matches the same version written in another
// form, on either side (fork note 05).
func TestStringFuncVersionIDCanonical(t *testing.T) {
	const id = "3b241101-e2bb-4255-8caf-4136c566a962"
	key := NewKey(S3VersionID, "")
	for _, c := range []struct {
		name, policy, request string
		match                 bool
	}{
		{"same form", id, id, true},
		{"upper case in the policy", "3B241101-E2BB-4255-8CAF-4136C566A962", id, true},
		{"braces in the policy", "{" + id + "}", id, true},
		{"urn in the policy", "urn:uuid:" + id, id, true},
		{"upper case in the request", id, "3B241101-E2BB-4255-8CAF-4136C566A962", true},
		{"another version", id, "3b241101-e2bb-4255-8caf-4136c566a963", false},
		{"null", "null", "null", true},
		{"null against a UUID", "null", id, false},
	} {
		eq, err := NewStringEqualsFunc("", key, c.policy)
		if err != nil {
			t.Fatal(err)
		}
		values := map[string][]string{"versionid": {c.request}}
		if got := eq.evaluate(values); got != c.match {
			t.Errorf("%s: StringEquals %v, want %v", c.name, got, c.match)
		}
		ne, err := NewStringNotEqualsFunc("", key, c.policy)
		if err != nil {
			t.Fatal(err)
		}
		if got := ne.evaluate(values); got == c.match {
			t.Errorf("%s: StringNotEquals %v, want %v", c.name, got, !c.match)
		}
	}
}
