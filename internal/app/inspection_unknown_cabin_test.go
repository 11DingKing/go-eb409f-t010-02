package app

import (
	"context"
	"errors"
	"testing"

	"github.com/ejina/esd/internal/store"
)

// TestStartInspectionForUnregisteredCabinReportsNotFound checks the result of
// starting an inspection task whose cabin was never registered: the call must
// report a not-found error instead of crashing, and a registered cabin must
// still start normally.
func TestStartInspectionForUnregisteredCabinReportsNotFound(t *testing.T) {
	svc, _, _, _ := newTestService(t)
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("starting an inspection for an unregistered cabin panicked: %v", r)
		}
	}()

	task, err := svc.AssignInspection("cabin-missing", "zone-X", "inspector-1")
	if err != nil {
		t.Fatalf("assign inspection: %v", err)
	}
	err = svc.StartInspection(task.ID, "inspector-1")
	if err == nil {
		t.Fatal("expected an error when the cabin does not exist")
	}
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("errors.Is(err, store.ErrNotFound) = false, err = %v", err)
	}

	if _, err := svc.RegisterCabin("cabin-ok", "zone-X"); err != nil {
		t.Fatalf("register cabin: %v", err)
	}
	if err := svc.AcquirePermission(context.Background(), "cabin-ok", "inspector-1"); err != nil {
		t.Fatalf("acquire permission: %v", err)
	}
	good, err := svc.AssignInspection("cabin-ok", "zone-X", "inspector-1")
	if err != nil {
		t.Fatalf("assign inspection on a registered cabin: %v", err)
	}
	if err := svc.StartInspection(good.ID, "inspector-1"); err != nil {
		t.Fatalf("start inspection on a registered cabin: %v", err)
	}
}
