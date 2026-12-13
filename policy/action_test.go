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

func TestActionIsObjectAction(t *testing.T) {
	testCases := []struct {
		action         Action
		expectedResult bool
	}{
		{AbortMultipartUploadAction, true},
		{DeleteObjectAction, true},
		{ForceDeleteObjectAction, true},
		{ForceDeleteBucketAction, false},
		{GetObjectAction, true},
		{ListMultipartUploadPartsAction, true},
		{PutObjectAction, true},
		{CreateBucketAction, false},
	}

	for i, testCase := range testCases {
		result := testCase.action.IsObjectAction()

		if testCase.expectedResult != result {
			t.Fatalf("case %v: expected: %v, got: %v", i+1, testCase.expectedResult, result)
		}
	}
}

func TestActionIsValid(t *testing.T) {
	testCases := []struct {
		action         Action
		expectedResult bool
	}{
		{PutObjectAction, true},
		{AbortMultipartUploadAction, true},
		{ForceDeleteObjectAction, true},
		{Action("foo"), false},
	}

	for i, testCase := range testCases {
		result := testCase.action.IsValid()

		if testCase.expectedResult != result {
			t.Fatalf("case %v: expected: %v, got: %v", i+1, testCase.expectedResult, result)
		}
	}
}

// TestForceDeleteObjectPolicy checks that a policy may name the object
// force-delete action on object resources, that s3:* covers it, and that a
// deny on a prefix applies to it like to any object action.
func TestForceDeleteObjectPolicy(t *testing.T) {
	const doc = `{"Version":"2012-10-17","Statement":[
 {"Effect":"Allow","Action":["s3:ForceDeleteObject"],"Resource":["arn:aws:s3:::bkt/*"]},
 {"Effect":"Deny","Action":["s3:ForceDeleteObject"],"Resource":["arn:aws:s3:::bkt/protected*"]}
]}`
	p, err := ParseConfig(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("policy with s3:ForceDeleteObject rejected: %v", err)
	}
	for _, tc := range []struct {
		object string
		want   bool
	}{
		{"doc", true},
		{"protected", false},
		{"protected/a", false},
	} {
		got := p.IsAllowed(Args{Action: ForceDeleteObjectAction, BucketName: "bkt", ObjectName: tc.object})
		if got != tc.want {
			t.Errorf("force-delete of %q: allowed %v, want %v", tc.object, got, tc.want)
		}
	}
	if !Action(AllActions).Match(ForceDeleteObjectAction) {
		t.Error("s3:* does not cover s3:ForceDeleteObject")
	}
}
