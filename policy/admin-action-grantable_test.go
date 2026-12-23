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

package policy

import (
	"strings"
	"testing"
)

// admin:ForceUnlock and admin:InspectData are actions the server checks; a
// policy must be able to grant them (fork note 04, upstream #158 and #222).
func TestAdminActionsGrantable(t *testing.T) {
	for _, action := range []string{"admin:ForceUnlock", "admin:InspectData"} {
		doc := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":["` + action + `"]}]}`
		p, err := ParseConfig(strings.NewReader(doc))
		if err != nil {
			t.Errorf("%s: a policy granting it does not parse: %v", action, err)
			continue
		}
		if !p.IsAllowed(Args{AccountName: "user", Action: Action(action), ConditionValues: map[string][]string{}}) {
			t.Errorf("%s: not allowed by a policy that grants it", action)
		}
	}
}
