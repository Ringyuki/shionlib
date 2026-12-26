package actor_test

import (
	"context"
	"testing"

	"github.com/Ringyuki/shionlib/apps/api/internal/actor"
)

func TestGuestsAreNeverAuthenticated(t *testing.T) {
	guest := actor.Guest()
	if guest.Authenticated() || guest.AtLeast(actor.RoleUser) || !guest.IncludesRated() || !guest.MasksRated() || guest.SeesRated() {
		t.Fatalf("guest %+v", guest)
	}
	if got := actor.From(context.Background()); got != guest {
		t.Fatalf("a context without an actor carries the guest: %+v", got)
	}
}

func TestRolesAreOrdered(t *testing.T) {
	admin := actor.Actor{UserID: 1, Role: actor.RoleAdmin}
	if !admin.AtLeast(actor.RoleUser) || !admin.AtLeast(actor.RoleAdmin) || admin.AtLeast(actor.RoleSuperAdmin) {
		t.Fatalf("admin %+v", admin)
	}
	if got := actor.From(actor.With(context.Background(), admin)); got != admin {
		t.Fatalf("round trip %+v", got)
	}
}

func TestContentLimits(t *testing.T) {
	cases := map[actor.ContentLimit][4]bool{
		actor.ContentLimitGuest:       {false, true, true, false},
		actor.ContentLimitNeverShow:   {true, false, false, false},
		actor.ContentLimitShowSpoiler: {true, true, false, true},
		actor.ContentLimitJustShow:    {true, true, false, true},
		actor.ContentLimit(4):         {false, false, false, false},
	}
	for limit, want := range cases {
		if got := [4]bool{limit.Valid(), limit.IncludesRated(), limit.MasksRated(), limit.SeesRated()}; got != want {
			t.Fatalf("limit %d: valid, listed, blurred, plain %v, want %v", limit, got, want)
		}
	}
}
