package v1

import "testing"

func TestPublishBodyState(t *testing.T) {
	cases := []struct {
		name        string
		title       bool
		contentJSON bool
		contentText bool
		hasContent  bool
		partial     bool
	}{
		{name: "no body publishes the existing draft"},
		{name: "complete body carries content", title: true, contentJSON: true, contentText: true, hasContent: true},
		{name: "title only is partial", title: true, partial: true, hasContent: true},
		{name: "content text only is partial", contentText: true, partial: true, hasContent: true},
		{name: "content json only is partial", contentJSON: true, partial: true, hasContent: true},
		{name: "title and json is partial", title: true, contentJSON: true, partial: true, hasContent: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			hasContent, partial := publishBodyState(testCase.title, testCase.contentJSON, testCase.contentText)
			if hasContent != testCase.hasContent || partial != testCase.partial {
				t.Fatalf("publishBodyState = (%v, %v), want (%v, %v)", hasContent, partial, testCase.hasContent, testCase.partial)
			}
		})
	}
}
