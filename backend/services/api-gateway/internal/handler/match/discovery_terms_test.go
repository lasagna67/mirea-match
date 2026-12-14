package match

import (
	profilev1 "github.com/lasagna67/mirea-match/backend/api/gen/profile/v1"
	"testing"
)

func TestDiscoveryTermsKeepTagTypes(t *testing.T) {
	terms := discoveryTerms([]*profilev1.CatalogTerm{
		{Id: "interest", Title: "Interest", Scope: "GLOBAL", TagType: "INTEREST"},
		{Id: "skill", Title: "Skill", Scope: "GLOBAL", TagType: "SKILL"},
		{Id: "goal", Title: "Goal", Scope: "GLOBAL"},
	})
	if len(terms) != 3 || terms[0].Type != "INTEREST" || terms[1].Type != "SKILL" || terms[2].Type != "" {
		t.Fatalf("lost tag type: %+v", terms)
	}
}
