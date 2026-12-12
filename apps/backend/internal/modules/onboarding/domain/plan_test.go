package domain

import (
	"contractors-platform/backend/internal/modules/onboarding/definitions"
	"testing"
)

func TestPlanForDefaultsToFreeAndHonorsTheAdminList(t *testing.T) {
	free := PlanFor(User{ID: "v1"}, nil)
	if free.Name != definitions.PlanFree || free.ActiveClientLimit != definitions.FreePlanActiveClients {
		t.Fatalf("free: %+v", free)
	}
	if pro := PlanFor(User{ID: "v1", Plan: definitions.PlanFree}, map[string]bool{"v1": true}); pro.Name != definitions.PlanPro || pro.ActiveClientLimit != 0 {
		t.Fatalf("admin list: %+v", pro)
	}
	if stored := PlanFor(User{ID: "v2", Plan: definitions.PlanPro}, nil); stored.Name != definitions.PlanPro {
		t.Fatalf("stored pro: %+v", stored)
	}
}
